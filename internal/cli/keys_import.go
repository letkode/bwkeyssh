package cli

import (
	"context"
	"crypto"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

const maxKeyFileSize = 1 << 20 // bigger files are not keys

// Result words of "keys import".
const (
	statusImported  = "IMPORTADA"
	statusWouldBe   = "IMPORTARÍA"
	statusExists    = "YA EXISTE"
	statusDuplicate = "DUPLICADA"
	statusSkipped   = "OMITIDA"
	statusFailed    = "FALLÓ"
)

type importEntry struct {
	path        string
	status      string
	detail      string
	fingerprint string
	name        string
	// confirmed marks a file whose key is in the vault, so the original may go.
	inVault bool
}

type importOptions struct {
	dryRun         bool
	removeOriginal bool
	passphraseFile string
}

func newKeysImportCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts importOptions
	cmd := &cobra.Command{
		Use:   "import [rutas...]",
		Short: "Importa llaves privadas de archivos o carpetas a Bitwarden",
		Long: "Lee llaves privadas (OpenSSH, PEM, PKCS#8, PPK) de los archivos o carpetas indicados, o de keys.import_dir,\n" +
			"y crea en Bitwarden las que no existen (se compara por huella, tras sincronizar). Los archivos con la misma\n" +
			"llave en distintos formatos se agrupan: el primero da el nombre. Las llaves públicas, los certificados y\n" +
			"lo que no es una llave se omiten. Si falla la sincronización no se crea nada.\n\n" +
			"Las llaves con passphrase la piden en la terminal; sin terminal usa --passphrase-file.",
		Example: "  " + name + " keys import ~/.ssh --dry-run\n  " + name + " keys import ./llaves/mi-servidor.pem\n" +
			"  " + name + " keys import ~/respaldo --remove-originals",
		RunE: func(cmd *cobra.Command, args []string) error {
			overrides := overridesFrom(cmd, map[string]string{"org": "bitwarden.organization", "collection": "bitwarden.collection"})
			if cmd.Flags().Changed("org") {
				overrides = append(overrides, config.Override{Key: "bitwarden.scope", Value: "all", Flag: "--org"})
			}
			l, err := a.loadConfig(overrides)
			if err != nil {
				return err
			}
			return a.runImport(cmd.Context(), l.Config, args, opts)
		},
	}
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, "muestra qué haría sin crear nada")
	cmd.Flags().BoolVar(&opts.removeOriginal, "remove-originals", false, "borra los archivos cuya llave quedó confirmada en Bitwarden")
	cmd.Flags().StringVar(&opts.passphraseFile, "passphrase-file", "", "archivo con la passphrase de las llaves cifradas")
	cmd.Flags().String("org", "", "organización de destino (nombre o ID)")
	cmd.Flags().String("collection", "", "colección de destino (nombre o ID)")
	return cmd
}

// importFiles lists the files to read: files as given, folders one level deep.
func importFiles(paths []string) ([]string, error) {
	var files []string
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, &ui.UserError{Msg: fmt.Sprintf("no se puede leer %s: %v", p, err), Code: ui.ExitError}
		}
		if !fi.IsDir() {
			files = append(files, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil, &ui.UserError{Msg: fmt.Sprintf("no se puede leer la carpeta %s: %v", p, err), Code: ui.ExitError}
		}
		for _, e := range entries {
			if e.Type().IsRegular() {
				files = append(files, filepath.Join(p, e.Name()))
			}
		}
	}
	sort.Strings(files)
	return files, nil
}

// keyNameFromFile is the item name for a key file: its base name without
// the .pem, .ppk or .key extension.
func keyNameFromFile(path string) string {
	base := filepath.Base(path)
	for _, ext := range []string{".pem", ".ppk", ".key"} {
		if strings.EqualFold(filepath.Ext(base), ext) {
			return strings.TrimSuffix(base, filepath.Ext(base))
		}
	}
	return base
}

func (a *app) runImport(ctx context.Context, cfg config.Config, args []string, opts importOptions) error {
	paths := args
	if len(paths) == 0 {
		if cfg.Keys.ImportDir == "" {
			return ui.MissingError(ui.Question{Title: "archivos o carpetas a importar", Flag: "las rutas como argumentos (o keys.import_dir en la configuración)"})
		}
		paths = []string{cfg.Keys.ImportDir}
	}
	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	for i := range paths {
		paths[i] = expandHome(paths[i], plat.HomeDir())
	}
	files, err := importFiles(paths)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return &ui.UserError{Msg: "no hay archivos que importar en las rutas indicadas", Code: ui.ExitError}
	}

	v, err := a.openVault(ctx, cfg, syncRequired)
	if err != nil {
		return err
	}
	target, err := a.importTarget(ctx, v, cfg)
	if err != nil {
		return err
	}
	existing, names, err := existingKeys(ctx, v, cfg)
	if err != nil {
		return err
	}

	passFn := a.passphraseSource(opts.passphraseFile)
	var entries []*importEntry
	seen := map[string]*importEntry{} // fingerprint -> entry that owns the key
	for _, path := range files {
		e := a.importOne(ctx, v, cfg, target, path, passFn, existing, names, seen, opts.dryRun)
		entries = append(entries, e)
	}

	a.printImportSummary(entries, opts.dryRun)
	if opts.removeOriginal {
		if err := a.removeOriginals(ctx, v, cfg, entries, opts.dryRun); err != nil {
			return err
		}
	}
	var failed int
	for _, e := range entries {
		if e.status == statusFailed {
			failed++
		}
	}
	if failed > 0 {
		return &ui.UserError{Msg: fmt.Sprintf("%d archivo(s) fallaron", failed), Code: ui.ExitError}
	}
	return nil
}

// importTarget holds where created items go.
type importTarget struct {
	orgID        string
	collectionID string
}

func (a *app) importTarget(ctx context.Context, v vault.Vault, cfg config.Config) (importTarget, error) {
	var t importTarget
	if cfg.Bitwarden.Organization == "" {
		if cfg.Bitwarden.Collection != "" {
			return t, ui.UsageError("indica también --org", "--collection necesita una organización")
		}
		return t, nil
	}
	id, err := v.ResolveOrganization(ctx, cfg.Bitwarden.Organization)
	if err != nil {
		return t, vaultNotFound(err, "organización")
	}
	t.orgID = id
	if cfg.Bitwarden.Collection == "" {
		prompt := a.askPrompter()
		if !prompt.Interactive() {
			return t, ui.UsageError("indícala con --collection", "las llaves de una organización necesitan una colección")
		}
		colls, err := v.ListCollections(ctx, id)
		if err != nil {
			return t, vaultUserError(err)
		}
		if len(colls) == 0 {
			return t, &ui.UserError{Msg: "la organización no tiene ninguna colección que puedas usar", Code: ui.ExitError}
		}
		coll, err := pickRef(prompt, ui.Question{Title: titleCollection, Flag: "--collection"}, "", colls)
		if err != nil {
			return t, err
		}
		t.collectionID = coll.ID
		return t, nil
	}
	if t.collectionID, err = v.ResolveCollection(ctx, id, cfg.Bitwarden.Collection); err != nil {
		return t, vaultNotFound(err, "colección")
	}
	return t, nil
}

// existingKeys returns the fingerprints already in the vault (any scope)
// and the item names in use.
func existingKeys(ctx context.Context, v vault.Vault, cfg config.Config) (map[string]string, map[string]bool, error) {
	items, err := v.ListSSHKeys(ctx, vault.Scope{Kind: vault.ScopeAll})
	if err != nil {
		return nil, nil, vaultUserError(err)
	}
	byFP := map[string]string{}
	names := map[string]bool{}
	for _, it := range items {
		display := vault.DisplayName(it.Name, cfg.Bitwarden.ItemPrefix)
		if fp := fingerprintOf(it); fp != "" {
			byFP[fp] = display
		}
		names[strings.ToLower(display)] = true
	}
	return byFP, names, nil
}

// passphraseSource gives Parse its passphrase: from --passphrase-file, or
// asked in the terminal. Without either it fails naming the flag.
func (a *app) passphraseSource(file string) keys.PassphraseFunc {
	return func() ([]byte, error) {
		if file != "" {
			data, err := os.ReadFile(file) //nolint:gosec // the file the user pointed to
			if err != nil {
				return nil, &ui.UserError{Msg: fmt.Sprintf("no se puede leer %s: %v", file, err), Code: ui.ExitError}
			}
			return []byte(strings.TrimRight(string(data), "\r\n")), nil
		}
		p := a.askPrompter()
		secret, err := p.Password(ui.Question{Title: "Passphrase de la llave", Flag: "--passphrase-file"})
		if err != nil {
			return nil, err
		}
		return secret, nil
	}
}

// importOne classifies one file and, unless dryRun, creates its item.
func (a *app) importOne(ctx context.Context, v vault.Vault, cfg config.Config, target importTarget, path string,
	passFn keys.PassphraseFunc, existing map[string]string, names map[string]bool, seen map[string]*importEntry, dryRun bool) *importEntry {
	e := &importEntry{path: path}
	fail := func(format string, args ...any) *importEntry {
		e.status, e.detail = statusFailed, fmt.Sprintf(format, args...)
		return e
	}

	fi, err := os.Stat(path)
	if err != nil {
		return fail("%v", err)
	}
	if fi.Size() > maxKeyFileSize {
		e.status, e.detail = statusSkipped, "demasiado grande para ser una llave"
		return e
	}
	data, err := os.ReadFile(path) //nolint:gosec // the file the user asked to import
	if err != nil {
		return fail("%v", err)
	}
	defer clear(data)

	format, _ := keys.Detect(data)
	switch format { //nolint:exhaustive // the private formats fall through to parsing
	case keys.PublicOpenSSH, keys.PublicSSH2:
		e.status, e.detail = statusSkipped, "es una llave pública"
		return e
	case keys.Certificate:
		e.status, e.detail = statusSkipped, "es un certificado, no una llave"
		return e
	case keys.Unknown:
		e.status, e.detail = statusSkipped, "no es una llave SSH reconocida"
		return e
	}

	// An OpenSSH key carries its public half in the clear: identify it first,
	// so keys already in the vault never ask for their passphrase.
	checked := false
	var preFingerprint string
	if format == keys.OpenSSH {
		if pk, err := keys.OpenSSHPublicKey(data); err == nil {
			preFingerprint = keys.Fingerprint(pk)
			e.fingerprint = preFingerprint
			if a.resolveKnown(e, path, existing, seen) {
				return e
			}
			checked = true
		}
	}

	signer, comment, err := a.parseWithRetries(data, passFn)
	if err != nil {
		return fail("%s", importErrorText(err))
	}
	pub, err := keys.PublicKey(signer)
	if err != nil {
		return fail("%v", err)
	}
	e.fingerprint = keys.Fingerprint(pub)
	if checked && e.fingerprint != preFingerprint {
		return fail("la llave pública del archivo no coincide con la privada")
	}
	if !checked && a.resolveKnown(e, path, existing, seen) {
		return e
	}
	if !validKeyName(e.name) {
		return fail("el nombre %q no sirve como nombre de llave", e.name)
	}
	if names[strings.ToLower(e.name)] {
		return fail("ya hay en Bitwarden otra llave llamada %q; renombra el archivo", e.name)
	}
	if dryRun {
		e.status, e.detail = statusWouldBe, "como "+cfg.Bitwarden.ItemPrefix+e.name
		return e
	}

	private, err := keys.Marshal(signer, keys.OpenSSH, keys.Options{Comment: nonEmpty(comment, e.name)})
	if err != nil {
		return fail("%v", err)
	}
	defer clear(private)
	n := a.newItem(cfg, target, e.name, "Importada", private, pub, e.fingerprint)
	if _, err := v.CreateSSHKey(ctx, n); err != nil {
		return fail("no se pudo crear en Bitwarden: %v", vaultUserError(err))
	}
	names[strings.ToLower(e.name)] = true
	e.status, e.detail, e.inVault = statusImported, "como "+n.Name, true
	return e
}

// resolveKnown settles a key whose fingerprint is already known: a duplicate
// of an earlier file, or one already in the vault. Otherwise it registers the
// key as seen and reports false.
func (a *app) resolveKnown(e *importEntry, path string, existing map[string]string, seen map[string]*importEntry) bool {
	if owner, ok := seen[e.fingerprint]; ok {
		e.status, e.detail, e.name, e.inVault = statusDuplicate, "de "+owner.name, owner.name, owner.inVault
		return true
	}
	e.name = keyNameFromFile(path)
	seen[e.fingerprint] = e
	if display, ok := existing[e.fingerprint]; ok {
		e.status, e.detail, e.name, e.inVault = statusExists, "como "+display, display, true
		return true
	}
	return false
}

// newItem describes the Bitwarden item of a key; origin ("Importada",
// "Generada") opens its notes. private is the OpenSSH private key; the caller
// wipes it.
func (a *app) newItem(cfg config.Config, target importTarget, name, origin string, private []byte, pub ssh.PublicKey, fingerprint string) vault.NewItem {
	n := vault.NewItem{
		Name:           cfg.Bitwarden.ItemPrefix + name,
		Notes:          fmt.Sprintf("%s el %s\n\nConfig: IdentityFile ~/.ssh/%s.pub", origin, a.now().Format("2006-01-02"), name),
		PrivateKey:     private,
		PublicKey:      keys.AuthorizedKey(pub, name),
		Fingerprint:    fingerprint,
		OrganizationID: target.orgID,
	}
	if target.collectionID != "" {
		n.CollectionIDs = []string{target.collectionID}
	}
	return n
}

func nonEmpty(s, fallback string) string {
	if s != "" {
		return s
	}
	return fallback
}

// parseWithRetries parses a key, asking again (up to three times) when an
// interactively typed passphrase is wrong.
func (a *app) parseWithRetries(data []byte, passFn keys.PassphraseFunc) (crypto.Signer, string, error) {
	interactive := a.askPrompter().Interactive()
	for attempt := 1; ; attempt++ {
		signer, comment, err := keys.Parse(data, passFn)
		if errors.Is(err, keys.ErrWrongPassphrase) && interactive && attempt < maxPasswordAttempts {
			_, _ = fmt.Fprintln(a.stderr, "Passphrase incorrecta, inténtalo de nuevo.")
			continue
		}
		return signer, comment, err
	}
}

func importErrorText(err error) string {
	var ue *ui.UserError
	switch {
	case errors.Is(err, keys.ErrWrongPassphrase):
		return "passphrase incorrecta"
	case errors.Is(err, keys.ErrPassphraseRequired):
		return "la llave tiene passphrase"
	case errors.As(err, &ue):
		if ue.Hint != "" {
			return ue.Msg + " (" + ue.Hint + ")"
		}
		return ue.Msg
	}
	return err.Error()
}

func (a *app) printImportSummary(entries []*importEntry, dryRun bool) {
	counts := map[string]int{}
	for _, e := range entries {
		counts[e.status]++
		line := fmt.Sprintf("%-10s %s", e.status, e.path)
		if e.detail != "" {
			line += " — " + e.detail
		}
		_, _ = fmt.Fprintln(a.stdout, line)
	}
	created := statusImported
	if dryRun {
		created = statusWouldBe
	}
	_, _ = fmt.Fprintf(a.stdout, "\nTotales: %d %s, %d %s, %d %s, %d %s, %d %s\n",
		counts[created], created, counts[statusExists], statusExists, counts[statusDuplicate], statusDuplicate,
		counts[statusSkipped], statusSkipped, counts[statusFailed], statusFailed)
	if dryRun {
		_, _ = fmt.Fprintln(a.stdout, "(simulación: no se creó nada en Bitwarden)")
	}
}

// removeOriginals deletes the files whose key is confirmed in the vault after
// a fresh sync. Anything it cannot confirm is kept.
func (a *app) removeOriginals(ctx context.Context, v vault.Vault, cfg config.Config, entries []*importEntry, dryRun bool) error {
	if dryRun {
		_, _ = fmt.Fprintln(a.stdout, "(simulación: no se borra ningún archivo)")
		return nil
	}
	if err := v.Sync(ctx); err != nil {
		return &ui.UserError{
			Msg:  "no se pudo confirmar las llaves en Bitwarden; no se borró ningún archivo",
			Hint: "vuelve a ejecutar con --remove-originals cuando haya conexión (las llaves ya importadas figuran como YA EXISTE)",
			Code: ui.ExitError, Err: err,
		}
	}
	confirmed, _, err := existingKeys(ctx, v, cfg)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(a.stdout)
	for _, e := range entries {
		if e.fingerprint == "" || !e.inVault {
			continue
		}
		if _, ok := confirmed[e.fingerprint]; !ok {
			_, _ = fmt.Fprintf(a.stdout, "CONSERVADA %s — la llave no figura en Bitwarden tras sincronizar\n", e.path)
			continue
		}
		if err := shred(e.path); err != nil {
			_, _ = fmt.Fprintf(a.stderr, "ERROR: no se pudo borrar %s: %v\n", e.path, err)
			continue
		}
		_, _ = fmt.Fprintf(a.stdout, "BORRADA    %s\n", e.path)
	}
	return nil
}

// shred overwrites a file with zeros before removing it. On SSDs and
// journaling file systems this is best effort.
func shred(path string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("stat %s: %w", path, err)
	}
	if f, err := os.OpenFile(path, os.O_WRONLY, 0); err == nil { //nolint:gosec // the file being removed
		zeros := make([]byte, 4096)
		for remaining := fi.Size(); remaining > 0; remaining -= int64(len(zeros)) {
			n := min(remaining, int64(len(zeros)))
			if _, err := f.Write(zeros[:n]); err != nil {
				break
			}
		}
		_ = f.Sync()
		_ = f.Close()
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove %s: %w", path, err)
	}
	return nil
}
