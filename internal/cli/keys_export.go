package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/fileutil"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

type exportOptions struct {
	outDir         string
	noPassphrase   bool
	passphraseFile string
	force          bool
}

func newKeysExportCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts exportOptions
	cmd := &cobra.Command{
		Use:     msg.T("keys_export.export_name"),
		Short:   msg.T("keys_export.exports_a_private_key_to"),
		Long:    msg.T("keys_export.the_only_command_that_writes"),
		Example: fmt.Sprintf(msg.T("keys_export.s_keys_export_my_server"), name, name, name),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.noPassphrase && opts.passphraseFile != "" {
				return ui.UsageError(helpHint(cmd), "%s", msg.T("keys_export.no_passphrase_and_passphrase_file"))
			}
			overrides := overridesFrom(cmd, map[string]string{"format": "export.format", "ppk-version": "export.ppk_version"})
			l, err := a.loadConfig(overrides)
			if err != nil {
				return err
			}
			asked := ""
			if len(args) > 0 {
				asked = args[0]
			}
			return a.runExport(cmd.Context(), l.Config, asked, cmd.Flags().Changed("format"), opts)
		},
	}
	cmd.Flags().StringP("format", "f", "", msg.T("keys_export.openssh_pem_or_ppk_default"))
	cmd.Flags().StringVarP(&opts.outDir, "output", "o", ".", msg.T("keys_export.destination_folder"))
	cmd.Flags().BoolVar(&opts.noPassphrase, "no-passphrase", false, msg.T("keys_export.does_not_encrypt_the_exported"))
	cmd.Flags().Int("ppk-version", 3, msg.T("keys_export.ppk_version_2_or_3"))
	cmd.Flags().StringVar(&opts.passphraseFile, "passphrase-file", "", msg.T("keys_export.file_with_the_passphrase_used"))
	cmd.Flags().BoolVar(&opts.force, "force", false, msg.T("keys_export.overwrites_the_file_if_it"))
	return cmd
}

func (a *app) runExport(ctx context.Context, cfg config.Config, asked string, formatGiven bool, opts exportOptions) error {
	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	prompt := a.askPrompter()

	// Ask what is missing before touching the vault, so a non-interactive
	// run without the data fails at once and names the flag.
	if asked == "" && !prompt.Interactive() {
		return ui.MissingError(ui.Question{Title: msg.T("keys_export.name_of_the_key_to"), Flag: msg.T("keys_export.the_name_argument")})
	}
	format := cfg.Export.Format
	if !formatGiven && prompt.Interactive() {
		format, err = prompt.Select(ui.Question{Title: msg.T("keys_export.export_format"), Flag: "-f", Default: format}, []ui.Option{
			{Label: msg.T("keys_export.openssh_openssh_ssh_ssh_add"), Value: "openssh"},
			{Label: "pem — PEM (RSA→PKCS#1, ECDSA→SEC1, Ed25519→PKCS#8)", Value: "pem"},
			{Label: "ppk — PuTTY, WinSCP, FileZilla", Value: "ppk"},
		})
		if err != nil {
			return err
		}
	}
	pass, err := a.exportPassphrase(prompt, opts)
	if err != nil {
		return err
	}
	defer clear(pass)

	v, err := a.openVault(ctx, cfg, syncBestEffort)
	if err != nil {
		return err
	}
	scope, err := scopeFor(ctx, v, cfg)
	if err != nil {
		return err
	}
	items, err := v.ListSSHKeys(ctx, scope)
	if err != nil {
		return vaultUserError(err)
	}
	prefix := cfg.Bitwarden.ItemPrefix
	var item vault.Item
	if asked != "" {
		found, err := findItems(items, prefix, []string{asked})
		if err != nil {
			return err
		}
		item = found[0]
	} else {
		options := make([]ui.Option, len(items))
		for i, it := range items {
			options[i] = ui.Option{Label: vault.DisplayName(it.Name, prefix), Value: it.ID}
		}
		id, err := prompt.Select(ui.Question{Title: msg.T("keys_export.key_to_export"), Flag: msg.T("keys_export.the_name_argument")}, options)
		if err != nil {
			return err
		}
		for _, it := range items {
			if it.ID == id {
				item = it
			}
		}
	}
	keyName := vault.DisplayName(item.Name, prefix)
	if !validKeyName(keyName) {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_export.the_name_q_cannot_be"), keyName), Code: ui.ExitError}
	}

	outDir, err := filepath.Abs(expandHome(opts.outDir, plat.HomeDir()))
	if err != nil {
		return fmt.Errorf("resolve output folder: %w", err)
	}
	target := filepath.Join(outDir, exportFileName(keyName, format))
	if err := a.confirmOverwrite(prompt, target, opts.force); err != nil {
		return err
	}
	if plat.Kind() == platform.WSL && strings.HasPrefix(outDir, "/mnt/") {
		_, _ = fmt.Fprintf(a.stderr, msg.T("keys_export.warning_s_is_on_the"), outDir)
	}

	full, err := v.GetSSHKey(ctx, item.ID)
	if err != nil {
		return vaultUserError(err)
	}
	defer clear(full.PrivateKey)
	signer, _, err := keys.Parse(full.PrivateKey, nil)
	if err != nil {
		return fmt.Errorf("read the key %q from Bitwarden: %w", keyName, err)
	}
	data, err := keys.Marshal(signer, keys.Format(format), keys.Options{Passphrase: pass, PPKVersion: cfg.Export.PPKVersion, Comment: keyName})
	if err != nil {
		return fmt.Errorf("convert the key to %s: %w", format, err)
	}
	defer clear(data)

	if err := os.MkdirAll(outDir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", outDir, err)
	}
	if err := fileutil.WriteAtomic(target, data, 0o600); err != nil {
		return err
	}
	enc := msg.T("keys_export.without_a_passphrase")
	if len(pass) > 0 {
		enc = msg.T("keys_export.encrypted_with_a_passphrase")
	}
	_, _ = fmt.Fprintf(a.stdout, msg.T("keys_export.exported_s_s_s"), target, format, enc)
	_, _ = fmt.Fprintf(a.stdout, "%s", msg.T("keys_export.remember_to_delete_this_copy"))
	return nil
}

func exportFileName(name, format string) string {
	switch format {
	case "pem":
		return name + ".pem"
	case "ppk":
		return name + ".ppk"
	}
	return name
}

// exportPassphrase decides how the exported file is protected: --no-passphrase,
// --passphrase-file or, with a terminal, a confirmed prompt (empty = none).
func (a *app) exportPassphrase(prompt ui.Prompter, opts exportOptions) ([]byte, error) {
	switch {
	case opts.noPassphrase:
		return nil, nil
	case opts.passphraseFile != "":
		data, err := os.ReadFile(opts.passphraseFile) //nolint:gosec // the file the user pointed to
		if err != nil {
			return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_export.cannot_read_s_v"), opts.passphraseFile, err), Code: ui.ExitError}
		}
		defer clear(data)
		pass := bytes.TrimRight(data, "\r\n")
		if len(pass) == 0 {
			return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_export.s_is_empty"), opts.passphraseFile), Code: ui.ExitError}
		}
		return bytes.Clone(pass), nil
	case !prompt.Interactive():
		return nil, ui.MissingError(ui.Question{Title: msg.T("keys_export.passphrase_of_the_exported_file"), Flag: msg.T("keys_export.passphrase_file_or_no_passphrase")})
	}
	first, err := prompt.Password(ui.Question{Title: msg.T("keys_export.passphrase_to_encrypt_the_exported")})
	if err != nil {
		return nil, err
	}
	if len(first) == 0 {
		return nil, nil
	}
	second, err := prompt.Password(ui.Question{Title: msg.T("keys_export.repeat_the_passphrase")})
	if err != nil {
		clear(first)
		return nil, err
	}
	defer clear(second)
	if !bytes.Equal(first, second) {
		clear(first)
		return nil, &ui.UserError{Msg: msg.T("keys_export.the_passphrases_do_not_match"), Code: ui.ExitError}
	}
	return first, nil
}

// confirmOverwrite asks before replacing an existing file; --force skips it.
func (a *app) confirmOverwrite(prompt ui.Prompter, path string, force bool) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return fmt.Errorf("check %s: %w", path, err)
	}
	if force {
		return nil
	}
	ok, err := prompt.Confirm(ui.ConfirmQuestion{
		Question:    ui.Question{Title: fmt.Sprintf(msg.T("keys_export.s_already_exists_overwrite_it"), path), Flag: "--force"},
		Destructive: true,
	})
	if err != nil {
		return err
	}
	if !ok {
		return &ui.UserError{Msg: msg.T("keys_export.export_cancelled_the_file_already"), Code: ui.ExitError}
	}
	return nil
}
