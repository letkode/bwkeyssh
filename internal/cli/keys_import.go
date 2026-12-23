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
	"unicode/utf8"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
	"golang.org/x/crypto/ssh"
)

const maxKeyFileSize = 1 << 20 // bigger files are not keys

// Result words of "keys import".
func statusImported() string  { return msg.T("keys_import.status_imported") }
func statusWouldBe() string   { return msg.T("keys_import.status_would_be") }
func statusExists() string    { return msg.T("keys_import.status_exists") }
func statusDuplicate() string { return msg.T("keys_import.status_duplicate") }
func statusSkipped() string   { return msg.T("keys_import.status_skipped") }
func statusFailed() string    { return msg.T("keys_import.status_failed") }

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
		Use:     msg.T("keys_import.import_paths"),
		Short:   msg.T("keys_import.imports_private_keys_from_files"),
		Long:    msg.T("keys_import.reads_private_keys_openssh_pem"),
		Example: fmt.Sprintf(msg.T("keys_import.s_keys_import_ssh_dry"), name, name, name),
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
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false, msg.T("keys_import.shows_what_it_would_do"))
	cmd.Flags().BoolVar(&opts.removeOriginal, "remove-originals", false, msg.T("keys_import.deletes_the_files_whose_key"))
	cmd.Flags().StringVar(&opts.passphraseFile, "passphrase-file", "", msg.T("keys_import.file_with_the_passphrase_of"))
	cmd.Flags().String("org", "", msg.T("keys_import.destination_organization_name_or_id"))
	cmd.Flags().String("collection", "", msg.T("keys_import.destination_collection_name_or_id"))
	return cmd
}

// importFiles lists the files to read: files as given, folders one level deep.
func importFiles(paths []string) ([]string, error) {
	var files []string
	for _, p := range paths {
		fi, err := os.Stat(p)
		if err != nil {
			return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_import.cannot_read_s_v"), p, err), Code: ui.ExitError}
		}
		if !fi.IsDir() {
			files = append(files, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_import.cannot_read_the_folder_s"), p, err), Code: ui.ExitError}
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
			return ui.MissingError(ui.Question{Title: msg.T("keys_import.files_or_folders_to_import"), Flag: msg.T("keys_import.the_paths_as_arguments_or")})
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
		return &ui.UserError{Msg: msg.T("keys_import.there_are_no_files_to"), Code: ui.ExitError}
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
		if e.status == statusFailed() {
			failed++
		}
	}
	if failed > 0 {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_import.d_file_s_failed"), failed), Code: ui.ExitError}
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
			return t, ui.UsageError(msg.T("keys_import.give_org_too"), "%s", msg.T("keys_import.collection_needs_an_organization"))
		}
		return t, nil
	}
	id, err := v.ResolveOrganization(ctx, cfg.Bitwarden.Organization)
	if err != nil {
		return t, vaultNotFound(err, msg.T("keys_import.organization"))
	}
	t.orgID = id
	if cfg.Bitwarden.Collection == "" {
		prompt := a.askPrompter()
		if !prompt.Interactive() {
			return t, ui.UsageError(msg.T("keys_import.give_it_with_collection"), "%s", msg.T("keys_import.the_keys_of_an_organization"))
		}
		colls, err := v.ListCollections(ctx, id)
		if err != nil {
			return t, vaultUserError(err)
		}
		if len(colls) == 0 {
			return t, &ui.UserError{Msg: msg.T("keys_import.the_organization_has_no_collection"), Code: ui.ExitError}
		}
		coll, err := pickRef(prompt, ui.Question{Title: titleCollection(), Flag: "--collection"}, "", colls)
		if err != nil {
			return t, err
		}
		t.collectionID = coll.ID
		return t, nil
	}
	if t.collectionID, err = v.ResolveCollection(ctx, id, cfg.Bitwarden.Collection); err != nil {
		return t, vaultNotFound(err, msg.T("keys_import.collection"))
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
				return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_import.cannot_read_s_v"), file, err), Code: ui.ExitError}
			}
			return []byte(strings.TrimRight(string(data), "\r\n")), nil
		}
		p := a.askPrompter()
		secret, err := p.Password(ui.Question{Title: msg.T("keys_import.key_passphrase"), Flag: "--passphrase-file"})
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
		e.status, e.detail = statusFailed(), fmt.Sprintf(format, args...)
		return e
	}

	fi, err := os.Stat(path)
	if err != nil {
		return fail("%v", err)
	}
	if fi.Size() > maxKeyFileSize {
		e.status, e.detail = statusSkipped(), msg.T("keys_import.too_big_to_be_a")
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
		e.status, e.detail = statusSkipped(), msg.T("keys_import.it_is_a_public_key")
		return e
	case keys.Certificate:
		e.status, e.detail = statusSkipped(), msg.T("keys_import.it_is_a_certificate_not")
		return e
	case keys.Unknown:
		e.status, e.detail = statusSkipped(), msg.T("keys_import.it_is_not_a_recognized")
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
		return fail("%s", msg.T("keys_import.the_public_key_in_the"))
	}
	if !checked && a.resolveKnown(e, path, existing, seen) {
		return e
	}
	if !validKeyName(e.name) {
		return fail(msg.T("keys_import.the_name_q_cannot_be"), e.name)
	}
	if names[strings.ToLower(e.name)] {
		return fail(msg.T("keys_import.there_is_already_another_key"), e.name)
	}
	if dryRun {
		e.status, e.detail = statusWouldBe(), fmt.Sprintf(msg.T("keys_import.as_s_s"), cfg.Bitwarden.ItemPrefix, e.name)
		return e
	}

	private, err := keys.Marshal(signer, keys.OpenSSH, keys.Options{Comment: nonEmpty(comment, e.name)})
	if err != nil {
		return fail("%v", err)
	}
	defer clear(private)
	n := a.newItem(cfg, target, e.name, msg.T("keys_import.imported"), private, pub, e.fingerprint)
	if _, err := v.CreateSSHKey(ctx, n); err != nil {
		return fail(msg.T("keys_import.could_not_create_it_in"), vaultUserError(err))
	}
	names[strings.ToLower(e.name)] = true
	e.status, e.detail, e.inVault = statusImported(), fmt.Sprintf(msg.T("keys_import.as_s"), n.Name), true
	return e
}

// resolveKnown settles a key whose fingerprint is already known: a duplicate
// of an earlier file, or one already in the vault. Otherwise it registers the
// key as seen and reports false.
func (a *app) resolveKnown(e *importEntry, path string, existing map[string]string, seen map[string]*importEntry) bool {
	if owner, ok := seen[e.fingerprint]; ok {
		e.status, e.detail, e.name, e.inVault = statusDuplicate(), fmt.Sprintf(msg.T("keys_import.of_s"), owner.name), owner.name, owner.inVault
		return true
	}
	e.name = keyNameFromFile(path)
	seen[e.fingerprint] = e
	if display, ok := existing[e.fingerprint]; ok {
		e.status, e.detail, e.name, e.inVault = statusExists(), fmt.Sprintf(msg.T("keys_import.as_s"), display), display, true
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
		Notes:          fmt.Sprintf(msg.T("keys_import.s_on_s_config_identityfile"), origin, a.now().Format("2006-01-02"), name),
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
			_, _ = fmt.Fprintln(a.stderr, msg.T("keys_import.wrong_passphrase_try_again"))
			continue
		}
		return signer, comment, err
	}
}

func importErrorText(err error) string {
	var ue *ui.UserError
	switch {
	case errors.Is(err, keys.ErrWrongPassphrase):
		return msg.T("keys_import.wrong_passphrase")
	case errors.Is(err, keys.ErrPassphraseRequired):
		return msg.T("keys_import.the_key_has_a_passphrase")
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
	width := 0 // the widest status word, which depends on the language
	for _, st := range []string{statusImported(), statusWouldBe(), statusExists(), statusDuplicate(), statusSkipped(), statusFailed()} {
		width = max(width, utf8.RuneCountInString(st))
	}
	for _, e := range entries {
		counts[e.status]++
		line := fmt.Sprintf("%-*s %s", width, e.status, e.path)
		if e.detail != "" {
			line += " — " + e.detail
		}
		_, _ = fmt.Fprintln(a.stdout, line)
	}
	created := statusImported()
	if dryRun {
		created = statusWouldBe()
	}
	_, _ = fmt.Fprintf(a.stdout, msg.T("keys_import.totals_d_s_d_s"),
		counts[created], created, counts[statusExists()], statusExists(), counts[statusDuplicate()], statusDuplicate(),
		counts[statusSkipped()], statusSkipped(), counts[statusFailed()], statusFailed())
	if dryRun {
		_, _ = fmt.Fprintln(a.stdout, msg.T("keys_import.dry_run_nothing_was_created"))
	}
}

// removeOriginals deletes the files whose key is confirmed in the vault after
// a fresh sync. Anything it cannot confirm is kept.
func (a *app) removeOriginals(ctx context.Context, v vault.Vault, cfg config.Config, entries []*importEntry, dryRun bool) error {
	if dryRun {
		_, _ = fmt.Fprintln(a.stdout, msg.T("keys_import.dry_run_no_file_is"))
		return nil
	}
	if err := v.Sync(ctx); err != nil {
		return &ui.UserError{
			Msg:  msg.T("keys_import.could_not_confirm_the_keys"),
			Hint: msg.T("keys_import.run_it_again_with_remove"),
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
			_, _ = fmt.Fprintf(a.stdout, msg.T("keys_import.kept_s_the_key_is"), e.path)
			continue
		}
		if err := shred(e.path); err != nil {
			_, _ = fmt.Fprintf(a.stderr, msg.T("keys_import.error_could_not_delete_s"), e.path, err)
			continue
		}
		_, _ = fmt.Fprintf(a.stdout, msg.T("keys_import.deleted_s"), e.path)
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
