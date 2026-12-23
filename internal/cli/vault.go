package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

// syncMode says what a command does when sync fails.
type syncMode int

const (
	// syncRequired stops the command: without a sync the existing keys are unknown.
	syncRequired syncMode = iota
	// syncBestEffort warns and continues with the local copy (read-only commands).
	syncBestEffort
	// syncNone does not sync.
	syncNone
)

const maxPasswordAttempts = 3

func (a *app) now() time.Time {
	if a.clock != nil {
		return a.clock()
	}
	return time.Now()
}

func (a *app) askPrompter() ui.Prompter {
	if a.prompter != nil {
		return a.prompter()
	}
	in, _ := a.stdin.(*os.File)
	out, _ := a.stderr.(*os.File)
	return ui.NewPrompter(in, out, a.opts.NoInput, a.opts.Yes)
}

// newVault builds the vault the commands use: the bw CLI with the session
// cache of the platform. Tests replace it with a fake.
func (a *app) newBW(cfg config.Config, plat platform.Platform, prompt ui.Prompter) vault.Vault {
	if a.vaultFactory != nil {
		return a.vaultFactory()
	}
	bw := &vault.BW{}
	profile := otherProfile(cfg)
	if profile != "" {
		bw.AppData = profileBWDir(plat, profile)
	}
	if prompt.Interactive() {
		bw.Password = func() ([]byte, error) {
			secret, err := prompt.Password(ui.Question{Title: msg.T("vault.bitwarden_master_password")})
			if err != nil {
				return nil, fmt.Errorf("master password: %w", err)
			}
			return secret, nil
		}
	}
	if cfg.Session.Cache {
		if dir, err := plat.CacheDir(); err == nil {
			if profile != "" {
				dir = profileCacheDir(dir, profile)
			}
			bw.Store = vault.FileStore{Dir: dir}
		}
	}
	return bw
}

// openVault unlocks the vault (asking for the password up to three times)
// and syncs it according to mode.
func (a *app) openVault(ctx context.Context, cfg config.Config, mode syncMode) (vault.Vault, error) {
	plat, err := a.platform()
	if err != nil {
		return nil, fmt.Errorf("detect platform: %w", err)
	}
	prompt := a.askPrompter()
	v := a.newBW(cfg, plat, prompt)

	for attempt := 1; ; attempt++ {
		err = v.Unlock(ctx)
		if errors.Is(err, vault.ErrInvalidPassword) && prompt.Interactive() && attempt < maxPasswordAttempts {
			_, _ = fmt.Fprintln(a.stderr, msg.T("vault.wrong_password_try_again"))
			continue
		}
		break
	}
	if err != nil {
		return nil, vaultUserError(err)
	}
	if mode == syncNone {
		return v, nil
	}
	if a.opts.Verbose {
		_, _ = fmt.Fprintln(a.stderr, msg.T("vault.syncing_with_bitwarden"))
	}
	if err := v.Sync(ctx); err != nil {
		if mode == syncBestEffort && errors.Is(err, vault.ErrSyncFailed) {
			_, _ = fmt.Fprintln(a.stderr, msg.T("vault.warning_could_not_sync_with"))
			return v, nil
		}
		return nil, vaultUserError(err)
	}
	return v, nil
}

// vaultUserError turns vault errors into messages and exit codes.
func vaultUserError(err error) error {
	switch {
	case errors.Is(err, vault.ErrNotInstalled):
		return &ui.UserError{
			Msg:  msg.T("vault.the_bitwarden_cli_bw_was"),
			Hint: msg.T("vault.install_it_from_https_bitwarden"),
			Code: ui.ExitError, Err: err,
		}
	case errors.Is(err, vault.ErrNotLoggedIn):
		return &ui.UserError{
			Msg:  msg.T("vault.bitwarden_has_no_account_logged"),
			Hint: msg.T("vault.run_bw_login_and_bw"),
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrInvalidPassword):
		return &ui.UserError{
			Msg:  msg.T("vault.the_bitwarden_master_password_is"),
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrLocked):
		return &ui.UserError{
			Msg:  msg.T("vault.bitwarden_is_locked_and_the"),
			Hint: msg.T("vault.run_the_command_in_a"),
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrSyncFailed):
		return &ui.UserError{
			Msg:  msg.T("vault.could_not_sync_with_bitwarden"),
			Hint: msg.T("vault.check_the_connection_and_try"),
			Code: ui.ExitError, Err: err,
		}
	}
	var ue *ui.UserError
	if errors.As(err, &ue) {
		return err
	}
	return fmt.Errorf("bitwarden: %w", err)
}

// scopeFor builds the vault scope from the configuration, resolving the
// organization name to its ID when one is set.
func scopeFor(ctx context.Context, v vault.Vault, cfg config.Config) (vault.Scope, error) {
	scope := vault.Scope{Kind: cfg.Bitwarden.Scope}
	if cfg.Bitwarden.Organization != "" && scope.Kind != vault.ScopePersonal {
		id, err := v.ResolveOrganization(ctx, cfg.Bitwarden.Organization)
		if err != nil {
			return scope, vaultNotFound(err, msg.T("keys_import.organization"))
		}
		scope.OrganizationID = id
	}
	return scope, nil
}

func vaultNotFound(err error, what string) error {
	if errors.Is(err, vault.ErrNotFound) {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("vault.the_s_given_was_not"), what, err), Code: ui.ExitError, Err: err}
	}
	return vaultUserError(err)
}

// expandHome replaces a leading ~ with the home folder.
func expandHome(path, home string) string {
	switch {
	case path == "~":
		return home
	case strings.HasPrefix(path, "~/"), strings.HasPrefix(path, `~\`):
		return filepath.Join(home, path[2:])
	}
	return path
}

// validKeyName reports whether a vault item name can be used as a file name.
func validKeyName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\\\x00:")
}
