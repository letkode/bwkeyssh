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

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/fileutil"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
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
		Use:   "export [nombre]",
		Short: "Exporta una llave privada a un archivo (para herramientas que lo exigen)",
		Long: "ÚNICO comando que escribe una llave privada en el disco, y solo por petición explícita.\n" +
			"Formatos: openssh, pem (RSA→PKCS#1, ECDSA→SEC1, Ed25519→PKCS#8) y ppk (PuTTY, versión 2 o 3).\n" +
			"El archivo queda con permisos 0600. Por defecto pide una passphrase para cifrarlo; usa\n" +
			"--no-passphrase para dejarlo sin cifrar, o --passphrase-file sin terminal.\n" +
			"Sin nombre o sin -f pregunta si hay terminal; sin terminal usa keys.export.format.",
		Example: "  " + name + " keys export mi-servidor -f ppk -o ~/Descargas\n" +
			"  " + name + " keys export mi-servidor -f pem --no-passphrase\n" +
			"  " + name + " keys export mi-servidor -f ppk --ppk-version 2 --passphrase-file ./pass.txt",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if opts.noPassphrase && opts.passphraseFile != "" {
				return ui.UsageError(helpHint(cmd), "--no-passphrase y --passphrase-file no se pueden usar juntos")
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
	cmd.Flags().StringP("format", "f", "", "openssh, pem o ppk (por defecto: export.format)")
	cmd.Flags().StringVarP(&opts.outDir, "output", "o", ".", "carpeta de destino")
	cmd.Flags().BoolVar(&opts.noPassphrase, "no-passphrase", false, "no cifra el archivo exportado")
	cmd.Flags().Int("ppk-version", 3, "versión de PPK: 2 o 3 (por defecto: export.ppk_version)")
	cmd.Flags().StringVar(&opts.passphraseFile, "passphrase-file", "", "archivo con la passphrase con la que se cifra")
	cmd.Flags().BoolVar(&opts.force, "force", false, "sobrescribe el archivo si ya existe")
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
		return ui.MissingError(ui.Question{Title: "nombre de la llave a exportar", Flag: "el argumento <nombre>"})
	}
	format := cfg.Export.Format
	if !formatGiven && prompt.Interactive() {
		format, err = prompt.Select(ui.Question{Title: "Formato de exportación", Flag: "-f", Default: format}, []ui.Option{
			{Label: "openssh — OpenSSH (ssh, ssh-add, la mayoría de herramientas)", Value: "openssh"},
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
		id, err := prompt.Select(ui.Question{Title: "Llave a exportar", Flag: "el argumento <nombre>"}, options)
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
		return &ui.UserError{Msg: fmt.Sprintf("el nombre %q no sirve como nombre de archivo", keyName), Code: ui.ExitError}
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
		_, _ = fmt.Fprintf(a.stderr, "AVISO: %s está en el disco de Windows; ahí los permisos 0600 no protegen el archivo como en Linux.\n", outDir)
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
	enc := "sin passphrase"
	if len(pass) > 0 {
		enc = "cifrada con passphrase"
	}
	_, _ = fmt.Fprintf(a.stdout, "Exportada %s (%s, %s)\n", target, format, enc)
	_, _ = fmt.Fprintf(a.stdout, "Recuerda borrar esta copia cuando la herramienta ya no la necesite: la llave privada no debe quedar en el disco.\n")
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
			return nil, &ui.UserError{Msg: fmt.Sprintf("no se puede leer %s: %v", opts.passphraseFile, err), Code: ui.ExitError}
		}
		defer clear(data)
		pass := bytes.TrimRight(data, "\r\n")
		if len(pass) == 0 {
			return nil, &ui.UserError{Msg: fmt.Sprintf("%s está vacío", opts.passphraseFile), Code: ui.ExitError}
		}
		return bytes.Clone(pass), nil
	case !prompt.Interactive():
		return nil, ui.MissingError(ui.Question{Title: "passphrase del archivo exportado", Flag: "--passphrase-file (o --no-passphrase para no cifrarlo)"})
	}
	first, err := prompt.Password(ui.Question{Title: "Passphrase para cifrar la llave exportada (vacía = sin cifrar)"})
	if err != nil {
		return nil, err
	}
	if len(first) == 0 {
		return nil, nil
	}
	second, err := prompt.Password(ui.Question{Title: "Repite la passphrase"})
	if err != nil {
		clear(first)
		return nil, err
	}
	defer clear(second)
	if !bytes.Equal(first, second) {
		clear(first)
		return nil, &ui.UserError{Msg: "las passphrases no coinciden", Code: ui.ExitError}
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
		Question:    ui.Question{Title: fmt.Sprintf("%s ya existe. ¿Sobrescribirlo?", path), Flag: "--force"},
		Destructive: true,
	})
	if err != nil {
		return err
	}
	if !ok {
		return &ui.UserError{Msg: "exportación cancelada: el archivo ya existe", Code: ui.ExitError}
	}
	return nil
}
