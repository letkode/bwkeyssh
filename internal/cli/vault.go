package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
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
			secret, err := prompt.Password(ui.Question{Title: "Contraseña maestra de Bitwarden"})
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
			_, _ = fmt.Fprintln(a.stderr, "Contraseña incorrecta, inténtalo de nuevo.")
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
		_, _ = fmt.Fprintln(a.stderr, "Sincronizando con Bitwarden…")
	}
	if err := v.Sync(ctx); err != nil {
		if mode == syncBestEffort && errors.Is(err, vault.ErrSyncFailed) {
			_, _ = fmt.Fprintln(a.stderr, "AVISO: no se pudo sincronizar con Bitwarden; se usan los datos locales, que pueden estar desactualizados.")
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
			Msg:  "no se encontró el CLI de Bitwarden (bw)",
			Hint: "instálalo desde https://bitwarden.com/help/cli/ y comprueba que esté en el PATH",
			Code: ui.ExitError, Err: err,
		}
	case errors.Is(err, vault.ErrNotLoggedIn):
		return &ui.UserError{
			Msg:  "Bitwarden no tiene una cuenta iniciada",
			Hint: "ejecuta bw login (y bw config server si usas un servidor propio)",
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrInvalidPassword):
		return &ui.UserError{
			Msg:  "la contraseña maestra de Bitwarden no es correcta",
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrLocked):
		return &ui.UserError{
			Msg:  "Bitwarden está bloqueado y no se puede pedir la contraseña",
			Hint: "ejecuta el comando en una terminal (sin --no-input) o exporta BW_SESSION con bw unlock",
			Code: ui.ExitVaultLocked, Err: err,
		}
	case errors.Is(err, vault.ErrSyncFailed):
		return &ui.UserError{
			Msg:  "no se pudo sincronizar con Bitwarden; no se modificó nada",
			Hint: "revisa la conexión y vuelve a intentarlo",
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
			return scope, vaultNotFound(err, "organización")
		}
		scope.OrganizationID = id
	}
	return scope, nil
}

func vaultNotFound(err error, what string) error {
	if errors.Is(err, vault.ErrNotFound) {
		return &ui.UserError{Msg: fmt.Sprintf("no se encontró la %s indicada en Bitwarden: %v", what, err), Code: ui.ExitError, Err: err}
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
