package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/update"
	"go.letkode.cl/bwkeyssh/internal/vault"
	"go.letkode.cl/bwkeyssh/internal/vault/fake"
	kit "go.letkode.cl/cli-kit/update"
)

var fixtures = filepath.Join("..", "..", "testdata", "keys")

// scripted is a Prompter answering from queues.
type scripted struct {
	interactive bool
	passwords   []string
	selects     map[string]string // title -> value
	texts       map[string]string // title -> answer of a text question
	confirm     bool
	yes         bool // what --yes would be for the real prompter
	asked       []string
}

func (s *scripted) Interactive() bool { return s.interactive }
func (s *scripted) Text(q ui.Question) (string, error) {
	s.asked = append(s.asked, q.Title)
	if v, ok := s.texts[q.Title]; ok && s.interactive {
		return v, nil
	}
	return "", ui.MissingError(q)
}

func (s *scripted) Password(q ui.Question) ([]byte, error) {
	if !s.interactive {
		return ui.NoInput{Yes: s.yes}.Password(q)
	}
	s.asked = append(s.asked, q.Title)
	if len(s.passwords) == 0 {
		return nil, ui.MissingError(q)
	}
	p := s.passwords[0]
	s.passwords = s.passwords[1:]
	return []byte(p), nil
}

func (s *scripted) Confirm(q ui.ConfirmQuestion) (bool, error) {
	if !s.interactive {
		return ui.NoInput{Yes: s.yes}.Confirm(q)
	}
	s.asked = append(s.asked, q.Title)
	return s.confirm, nil
}

func (s *scripted) Select(q ui.Question, o []ui.Option) (string, error) {
	if !s.interactive {
		return ui.NoInput{Yes: s.yes}.Select(q, o)
	}
	s.asked = append(s.asked, q.Title)
	if v, ok := s.selects[q.Title]; ok {
		return v, nil
	}
	return "", ui.MissingError(q)
}

// world is a fake machine: home folder, platform, vault, prompter, env.
type world struct {
	t      *testing.T
	home   string
	plat   *platform.Static
	vault  *fake.Vault
	prompt *scripted
	env    map[string]string
	now    time.Time
	// sshCapture replaces the ssh client when set.
	sshCapture func(ctx context.Context, args []string, stdin io.Reader) ([]byte, error)
	sshRun     func(ctx context.Context, args []string) (int, error)
	// system replaces the programs setup runs, and the agent.
	command    func(ctx context.Context, name string, args ...string) ([]byte, error)
	executable string
	probe      func(ctx context.Context, addresses []string) agent.Result
	releases   func() (kit.Client, error)
	bwReleases func() update.BWClient
	account    account
	// interactive drops the --no-input that run adds.
	interactive bool
	out         bytes.Buffer
	errOut      bytes.Buffer
}

func newWorld(t *testing.T) *world {
	t.Helper()
	home := t.TempDir()
	return &world{
		t: t, home: home,
		plat: &platform.Static{
			KindValue: platform.Linux, Home: home, SSH: filepath.Join(home, ".ssh"),
			Config: filepath.Join(home, ".config", "tool"), Cache: filepath.Join(home, "cache"),
		},
		vault:  &fake.Vault{Organizations: map[string]string{"Acme": "org-1"}, Collections: map[string]map[string]string{"org-1": {"Servers": "col-1"}}},
		prompt: &scripted{},
		env:    map[string]string{"BWKEYSSH_LANG": "es"}, // the tests assert the Spanish texts
		now:    time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC),
	}
}

func (w *world) run(args ...string) int {
	w.t.Helper()
	w.out.Reset()
	w.errOut.Reset()
	a := newApp(strings.NewReader(""), &w.out, &w.errOut)
	a.getenv = func(k string) string { return w.env[k] }
	a.platform = func() (platform.Platform, error) { return w.plat, nil }
	a.prompter = func() ui.Prompter { return w.prompt }
	a.vaultFactory = func() vault.Vault { return w.vault }
	a.accountFactory = func(config.Config) account {
		if w.account == nil {
			return &fakeAccount{state: "unlocked"}
		}
		return w.account
	}
	a.clock = func() time.Time { return w.now }
	a.sshCapture = w.sshCapture
	a.sshRun = w.sshRun
	a.command, a.probe = w.command, w.probe
	// Never the real release server.
	a.releases = w.releases
	a.bwReleases = w.bwReleases
	if a.bwReleases == nil {
		a.bwReleases = func() update.BWClient { return update.BWClient{API: "http://127.0.0.1:1"} }
	}
	if a.releases == nil {
		a.releases = func() (kit.Client, error) { return kit.Client{}, kit.ErrNoPublicKey }
	}
	a.executable = func() (string, error) { return w.executable, nil }
	a.sleep = func(time.Duration) {}
	if w.interactive {
		return a.run(args)
	}
	return a.run(append([]string{"--no-input"}, args...))
}

// runInteractive is run as from a terminal: without --no-input.
func (w *world) runInteractive(args ...string) int {
	w.t.Helper()
	w.interactive = true
	defer func() { w.interactive = false }()
	return w.run(args...)
}

func (w *world) configFile() string { return filepath.Join(w.plat.Config, config.FileName) }

func (w *world) addKey(id, name, org, fingerprint, publicKey string) {
	w.vault.Items = append(w.vault.Items, vault.Item{
		ID: id, Name: name, OrganizationID: org, Fingerprint: fingerprint, PublicKey: publicKey,
	})
}

func fixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(fixtures, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func fixturePub(t *testing.T, id string) string {
	return strings.TrimSpace(string(fixture(t, id+".pub")))
}

// --- keys list (T1.4) ---

func TestKeysList(t *testing.T) {
	w := newWorld(t)
	w.addKey("1", "SSH - alpha", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	w.addKey("2", "SSH - beta", "org-1", "SHA256:bbb", fixturePub(t, "rsa2048"))
	w.addKey("3", "legacy-name", "", "", fixturePub(t, "ecdsa256")) // no stored fingerprint, no prefix

	code := w.run("keys", "list")
	if code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	out := w.out.String()
	for _, want := range []string{"NOMBRE", "alpha", "ed25519", "SHA256:aaa", "personal", "legacy-name", "ecdsa"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "SSH - ") || strings.Contains(out, "beta") {
		t.Errorf("prefix must be stripped and org keys hidden under the default scope:\n%s", out)
	}
	if !strings.Contains(out, "SHA256:") || strings.Count(out, "SHA256:") < 2 {
		t.Errorf("the missing fingerprint must be computed from the public key:\n%s", out)
	}

	w.run("keys", "list", "--scope", "all", "--json")
	var rows []keyRow
	if err := json.Unmarshal(w.out.Bytes(), &rows); err != nil || len(rows) != 3 {
		t.Fatalf("JSON rows = %d, err %v\n%s", len(rows), err, w.out.String())
	}
	if rows[1].Name != "beta" || rows[1].Scope != "org" || rows[1].OrganizationID != "org-1" {
		t.Fatalf("org row = %+v", rows[1])
	}
	if w.vault.Called("Sync") != 2 {
		t.Fatalf("list must sync: %v", w.vault.Calls)
	}

	if code := w.run("keys", "list", "--scope", "nope"); code != ui.ExitUsage {
		t.Fatalf("invalid scope exit = %d, want %d", code, ui.ExitUsage)
	}
}

func TestKeysListEmptyAndErrors(t *testing.T) {
	w := newWorld(t)
	if code := w.run("keys", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "No hay llaves SSH") {
		t.Fatalf("empty list: exit %d, out %q", code, w.out.String())
	}
	w.vault.SyncErr = errors.New("offline")
	w.addKey("1", "SSH - alpha", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	if code := w.run("keys", "list"); code != ui.ExitOK || !strings.Contains(w.errOut.String(), "AVISO") || !strings.Contains(w.out.String(), "alpha") {
		t.Fatalf("read-only commands must warn and use local data: exit %d\nerr %q\nout %q", code, w.errOut.String(), w.out.String())
	}
	w.vault.SyncErr = nil
	w.vault.UnlockErr = vault.ErrLocked
	if code := w.run("keys", "list"); code != ui.ExitVaultLocked {
		t.Fatalf("locked vault exit = %d, want %d", code, ui.ExitVaultLocked)
	}
	w.vault.UnlockErr = vault.ErrNotInstalled
	if code := w.run("keys", "list"); code != ui.ExitError || !strings.Contains(w.errOut.String(), "bw") {
		t.Fatalf("missing bw: exit %d, err %q", code, w.errOut.String())
	}
}

// --- keys pub (T1.5) ---

func TestKeysPubWithoutArgsShowsHelp(t *testing.T) {
	w := newWorld(t)
	if code := w.run("keys", "pub"); code != ui.ExitOK || !strings.Contains(w.out.String(), "Uso:") {
		t.Fatalf("exit %d, out %q", code, w.out.String())
	}
	if w.vault.Called("Unlock") != 0 {
		t.Fatal("showing help must not touch the vault")
	}
}

func TestKeysPub(t *testing.T) {
	w := newWorld(t)
	pubA, pubB := fixturePub(t, "ed25519"), fixturePub(t, "rsa2048")
	w.addKey("1", "SSH - Alpha", "", "SHA256:aaa", pubA)
	w.addKey("2", "SSH - beta", "", "SHA256:bbb", pubB)
	alpha := filepath.Join(w.plat.SSH, "Alpha.pub")

	t.Run("by name, case-insensitive, .pub optional", func(t *testing.T) {
		if code := w.run("keys", "pub", "alpha.PUB"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		got, err := os.ReadFile(alpha)
		if err != nil || strings.TrimSpace(string(got)) != pubA {
			t.Fatalf("content %q, err %v", got, err)
		}
		if _, err := os.Stat(filepath.Join(w.plat.SSH, "beta.pub")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal("only the requested key must be written")
		}
		if !strings.Contains(w.out.String(), "ESCRITA") {
			t.Fatalf("out = %q", w.out.String())
		}
	})

	t.Run("an identical file is not rewritten, even with CRLF", func(t *testing.T) {
		if err := os.WriteFile(alpha, []byte(pubA+"\r\n"), 0o644); err != nil { //nolint:gosec // a .pub
			t.Fatal(err)
		}
		old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		_ = os.Chtimes(alpha, old, old)
		if code := w.run("keys", "pub", "alpha"); code != ui.ExitOK {
			t.Fatalf("exit %d", code)
		}
		fi, _ := os.Stat(alpha)
		if !fi.ModTime().Equal(old) || !strings.Contains(w.out.String(), "SIN CAMBIOS") {
			t.Fatalf("file was rewritten (mtime %v), out %q", fi.ModTime(), w.out.String())
		}
	})

	t.Run("a different file is backed up and replaced", func(t *testing.T) {
		if err := os.WriteFile(alpha, []byte("ssh-ed25519 OLD\n"), 0o644); err != nil { //nolint:gosec // a .pub
			t.Fatal(err)
		}
		if code := w.run("keys", "pub", "alpha"); code != ui.ExitOK {
			t.Fatalf("exit %d", code)
		}
		backups, _ := filepath.Glob(alpha + ".bak-*")
		if len(backups) != 1 {
			t.Fatalf("backups = %v", backups)
		}
		if b, _ := os.ReadFile(backups[0]); string(b) != "ssh-ed25519 OLD\n" {
			t.Fatalf("backup = %q", b)
		}
	})

	t.Run("-a writes every key into -d folders", func(t *testing.T) {
		dir := filepath.Join(w.home, "pubs")
		if code := w.run("keys", "pub", "-a", "-d", dir); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		for _, n := range []string{"Alpha.pub", "beta.pub"} {
			if _, err := os.Stat(filepath.Join(dir, n)); err != nil {
				t.Fatal(err)
			}
		}
	})

	t.Run("unknown name lists the available ones and writes nothing", func(t *testing.T) {
		code := w.run("keys", "pub", "beta", "nope", "-d", filepath.Join(w.home, "other"))
		if code != ui.ExitError || !strings.Contains(w.errOut.String(), "nope") || !strings.Contains(w.errOut.String(), "Alpha, beta") {
			t.Fatalf("exit %d, err %q", code, w.errOut.String())
		}
		if _, err := os.Stat(filepath.Join(w.home, "other")); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal("nothing must be written when a name is unknown")
		}
	})
}

func TestKeysPubUnsafeNamesAreSkipped(t *testing.T) {
	w := newWorld(t)
	w.addKey("1", "SSH - ../../evil", "", "SHA256:x", fixturePub(t, "ed25519"))
	code := w.run("keys", "pub", "-a")
	if code != ui.ExitError || !strings.Contains(w.errOut.String(), "no sirve como archivo") {
		t.Fatalf("exit %d, err %q", code, w.errOut.String())
	}
	if _, err := os.Stat(filepath.Join(w.home, "evil.pub")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("a vault name must never escape the destination folder")
	}
}

func TestKeysPubWSLWritesBothSSHFolders(t *testing.T) {
	w := newWorld(t)
	winHome := filepath.Join(w.home, "winhome")
	w.plat.KindValue, w.plat.WinHome = platform.WSL, winHome
	w.addKey("1", "SSH - alpha", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	if code := w.run("keys", "pub", "alpha"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	for _, dir := range []string{w.plat.SSH, filepath.Join(winHome, ".ssh")} {
		if _, err := os.Stat(filepath.Join(dir, "alpha.pub")); err != nil {
			t.Fatal(err)
		}
	}
	// A failing Windows lookup falls back to the Linux folder with a warning.
	w.plat.WinHomeErr = errors.New("no cmd.exe")
	w.plat.WinHome = ""
	if code := w.run("keys", "pub", "alpha"); code != ui.ExitOK || !strings.Contains(w.errOut.String(), "AVISO") {
		t.Fatalf("exit %d, err %q", code, w.errOut.String())
	}
}

// --- keys import (T1.6) ---

// privateKeyMarkers appear in any file holding a private key.
var privateKeyMarkers = []string{"PRIVATE KEY-----", "PuTTY-User-Key-File"}

// scanForPrivateKeys lists files under dirs that hold a private key.
func scanForPrivateKeys(t *testing.T, dirs ...string) []string {
	t.Helper()
	var found []string
	for _, dir := range dirs {
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil //nolint:nilerr // best-effort scan
			}
			data, rerr := os.ReadFile(path) //nolint:gosec // scanning test folders
			if rerr != nil {
				return nil //nolint:nilerr // best-effort scan
			}
			for _, m := range privateKeyMarkers {
				if bytes.Contains(data, []byte(m)) {
					found = append(found, path)
					break
				}
			}
			return nil
		})
	}
	return found
}

func writePassFile(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "pass.txt")
	if err := os.WriteFile(path, []byte("test-passphrase\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func manifestFingerprints(t *testing.T) map[string]string {
	t.Helper()
	data := fixture(t, "manifest.json")
	var m struct {
		Files []struct{ File, Algorithm, Fingerprint string } `json:"files"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, f := range m.Files {
		if f.Fingerprint != "" {
			out[f.Algorithm] = f.Fingerprint
		}
	}
	return out
}

func TestKeysImportTestdata(t *testing.T) {
	w := newWorld(t)
	sysTmp := t.TempDir()
	t.Setenv("TMPDIR", sysTmp) // os.TempDir() now belongs to this test
	pass := writePassFile(t, w.home)

	code := w.run("keys", "import", fixtures, "--passphrase-file", pass)
	if code != ui.ExitOK {
		t.Fatalf("exit %d\nstderr: %s\nstdout:\n%s", code, w.errOut.String(), w.out.String())
	}
	out := w.out.String()

	// One item per distinct key, named after the first file in sorted order.
	if len(w.vault.Created) != 3 {
		t.Fatalf("created %d items, want 3 (one per key):\n%s", len(w.vault.Created), out)
	}
	want := manifestFingerprints(t)
	for _, n := range w.vault.Created {
		matched := false
		for _, fp := range want {
			matched = matched || n.Fingerprint == fp
		}
		if !matched || !strings.HasPrefix(n.Name, "SSH - ") {
			t.Errorf("unexpected item %q (%s)", n.Name, n.Fingerprint)
		}
		if f, err := keys.Detect(n.PrivateKey); f != keys.OpenSSH || err != nil {
			t.Errorf("%s: stored key format = %v, %v; want openssh", n.Name, f, err)
		}
		if !strings.Contains(n.Notes, "Importada el 2026-12-09") || !strings.Contains(n.Notes, "Config: IdentityFile ~/.ssh/") {
			t.Errorf("notes = %q", n.Notes)
		}
	}
	for _, status := range []string{statusImported(), statusDuplicate(), statusSkipped()} {
		if !strings.Contains(out, status) {
			t.Errorf("summary lacks %s:\n%s", status, out)
		}
	}
	for _, skipped := range []string{"cert.crt", "request.csr", "notes.txt", "empty", "ed25519.pub", "ed25519_rfc4716.pub"} {
		if !regexpLine(out, statusSkipped(), skipped) {
			t.Errorf("%s must be OMITIDA:\n%s", skipped, out)
		}
	}
	if strings.Contains(out, statusFailed()+" ") && !strings.Contains(out, "0 "+statusFailed()) {
		t.Errorf("unexpected failures:\n%s", out)
	}

	// A second run finds everything already there.
	w.vault.Created = nil
	if code := w.run("keys", "import", fixtures, "--passphrase-file", pass); code != ui.ExitOK {
		t.Fatalf("second run exit %d: %s", code, w.errOut.String())
	}
	if len(w.vault.Created) != 0 || strings.Contains(w.out.String(), "\n"+statusImported()+" ") || strings.HasPrefix(w.out.String(), statusImported()+" ") {
		t.Fatalf("a second run must create nothing:\n%s", w.out.String())
	}
	if !strings.Contains(w.out.String(), statusExists()) {
		t.Fatalf("second run must report %s:\n%s", statusExists(), w.out.String())
	}

	// No private key was written anywhere this test can reach.
	if found := scanForPrivateKeys(t, w.home, sysTmp); len(found) > 0 {
		t.Fatalf("private keys found on disk: %v", found)
	}
}

func regexpLine(out, status, file string) bool {
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, status) && strings.Contains(line, string(filepath.Separator)+file+" ") {
			return true
		}
		if strings.HasPrefix(line, status) && strings.HasSuffix(strings.Fields(line)[1], string(filepath.Separator)+file) {
			return true
		}
	}
	return false
}

func TestKeysImportDryRun(t *testing.T) {
	w := newWorld(t)
	pass := writePassFile(t, w.home)
	if code := w.run("keys", "import", fixtures, "--passphrase-file", pass, "--dry-run"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if len(w.vault.Created) != 0 || w.vault.Called("Create") != 0 {
		t.Fatalf("--dry-run called create: %v", w.vault.Calls)
	}
	if !strings.Contains(w.out.String(), statusWouldBe()) || !strings.Contains(w.out.String(), "simulación") {
		t.Fatalf("out:\n%s", w.out.String())
	}
}

func TestKeysImportNeedsPassphraseSource(t *testing.T) {
	w := newWorld(t)
	code := w.run("keys", "import", fixtures)
	if code != ui.ExitError {
		t.Fatalf("exit %d, want %d (encrypted files fail)", code, ui.ExitError)
	}
	if !strings.Contains(w.out.String(), "--passphrase-file") {
		t.Fatalf("the failure must name the flag:\n%s", w.out.String())
	}
	if len(w.vault.Created) != 3 {
		t.Fatalf("plain keys must still be imported, created %d", len(w.vault.Created))
	}
}

func TestKeysImportInteractivePassphrase(t *testing.T) {
	w := newWorld(t)
	w.prompt.interactive = true
	w.prompt.passwords = []string{"wrong", "test-passphrase"}
	code := w.run("keys", "import", filepath.Join(fixtures, "ed25519_openssh_enc"))
	if code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	if !strings.Contains(w.errOut.String(), "Passphrase incorrecta") || len(w.vault.Created) != 1 {
		t.Fatalf("retry after a wrong passphrase failed:\nerr %q\ncreated %d", w.errOut.String(), len(w.vault.Created))
	}
}

func TestKeysImportKnownEncryptedKeyNeedsNoPassphrase(t *testing.T) {
	w := newWorld(t)
	w.addKey("1", "SSH - alpha", "", "SHA256:50Tnnkp/mx6KRyedobGQ6c6Wcohj9+iNfxxVvVo2DO0", fixturePub(t, "ed25519"))
	// No passphrase source and no terminal: asking would fail the file.
	code := w.run("keys", "import", filepath.Join(fixtures, "ed25519_openssh_enc"))
	if code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	if !strings.Contains(w.out.String(), statusExists()) || len(w.vault.Created) != 0 {
		t.Fatalf("want %s and nothing created:\n%s", statusExists(), w.out.String())
	}
}

func TestKeysImportNamesAndGrouping(t *testing.T) {
	w := newWorld(t)
	src := filepath.Join(w.home, "src")
	if err := os.MkdirAll(src, 0o700); err != nil {
		t.Fatal(err)
	}
	copies := map[string]string{
		"web.pem":     "rsa2048_pkcs1.pem",
		"web.ppk":     "rsa2048_v3.ppk",
		"db.key":      "ed25519_pkcs8.pem",
		"web.pub":     "rsa2048.pub",
		"cert.crt":    "cert.crt",
		"readme.txt":  "notes.txt",
		"keyfile":     "ecdsa256_sec1_crlf.pem",
		"bom.openssh": "ed25519_openssh_bom", // same key as db.key
	}
	for dst, from := range copies {
		if err := os.WriteFile(filepath.Join(src, dst), fixture(t, from), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if code := w.run("keys", "import", src); code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	var names []string
	for _, n := range w.vault.Created {
		names = append(names, n.Name)
	}
	// Sorted order: bom.openssh, cert.crt, db.key, keyfile, readme.txt, web.pem, web.ppk, web.pub.
	if strings.Join(names, ",") != "SSH - bom.openssh,SSH - keyfile,SSH - web" {
		t.Fatalf("created %v", names)
	}
	out := w.out.String()
	if !strings.Contains(out, "DUPLICADA") || !strings.Contains(out, "de web") || !strings.Contains(out, "de bom.openssh") {
		t.Fatalf("duplicates must point to the owner:\n%s", out)
	}
}

func TestKeysImportSyncFailureCreatesNothing(t *testing.T) {
	w := newWorld(t)
	w.vault.SyncErr = errors.New("offline")
	code := w.run("keys", "import", filepath.Join(fixtures, "ed25519_openssh"))
	if code != ui.ExitError || len(w.vault.Created) != 0 || w.vault.Called("Create") != 0 {
		t.Fatalf("exit %d, calls %v", code, w.vault.Calls)
	}
	if !strings.Contains(w.errOut.String(), "no se modificó nada") {
		t.Fatalf("err = %q", w.errOut.String())
	}
}

func TestKeysImportNameCollision(t *testing.T) {
	w := newWorld(t)
	w.addKey("1", "SSH - ed25519_openssh", "", "SHA256:someone-else", fixturePub(t, "rsa2048"))
	code := w.run("keys", "import", filepath.Join(fixtures, "ed25519_openssh"))
	if code != ui.ExitError || len(w.vault.Created) != 0 || !strings.Contains(w.out.String(), "renombra el archivo") {
		t.Fatalf("exit %d, created %d\n%s", code, len(w.vault.Created), w.out.String())
	}
}

func TestKeysImportOrganization(t *testing.T) {
	file := filepath.Join(fixtures, "ed25519_openssh")
	tests := []struct {
		name     string
		args     []string
		wantCode int
		check    func(t *testing.T, w *world)
	}{
		{"org and collection", []string{"--org", "acme", "--collection", "servers"}, ui.ExitOK, func(t *testing.T, w *world) {
			n := w.vault.Created[0]
			if n.OrganizationID != "org-1" || len(n.CollectionIDs) != 1 || n.CollectionIDs[0] != "col-1" {
				t.Fatalf("item = %+v", n)
			}
		}},
		{"org without collection", []string{"--org", "Acme"}, ui.ExitUsage, nil},
		{"collection without org", []string{"--collection", "Servers"}, ui.ExitUsage, nil},
		{"unknown org", []string{"--org", "Nope", "--collection", "x"}, ui.ExitError, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			code := w.run(append([]string{"keys", "import", file}, tt.args...)...)
			if code != tt.wantCode {
				t.Fatalf("exit %d, want %d: %s", code, tt.wantCode, w.errOut.String())
			}
			if tt.check != nil {
				tt.check(t, w)
			} else if len(w.vault.Created) != 0 {
				t.Fatal("nothing must be created on error")
			}
		})
	}
}

func TestKeysImportNeedsPaths(t *testing.T) {
	w := newWorld(t)
	if code := w.run("keys", "import"); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "import_dir") {
		t.Fatalf("exit %d, err %q", code, w.errOut.String())
	}
	// keys.import_dir supplies the default.
	w.env["BWKEYSSH_KEYS_IMPORT_DIR"] = filepath.Join(fixtures, "ed25519_openssh")
	if code := w.run("keys", "import"); code != ui.ExitOK || len(w.vault.Created) != 1 {
		t.Fatalf("exit %d, created %d: %s", code, len(w.vault.Created), w.errOut.String())
	}
}

func TestKeysImportRemoveOriginals(t *testing.T) {
	setup := func(t *testing.T) (*world, string, string, string) {
		w := newWorld(t)
		src := filepath.Join(w.home, "src")
		if err := os.MkdirAll(src, 0o700); err != nil {
			t.Fatal(err)
		}
		key := filepath.Join(src, "server.pem")
		pub := filepath.Join(src, "server.pub")
		if err := os.WriteFile(key, fixture(t, "rsa2048_pkcs1.pem"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(pub, fixture(t, "rsa2048.pub"), 0o644); err != nil { //nolint:gosec // a .pub
			t.Fatal(err)
		}
		return w, src, key, pub
	}

	t.Run("deletes confirmed private keys only", func(t *testing.T) {
		w, src, key, pub := setup(t)
		if code := w.run("keys", "import", src, "--remove-originals"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
		}
		if _, err := os.Stat(key); !errors.Is(err, fs.ErrNotExist) {
			t.Fatal("the imported private key file must be deleted")
		}
		if _, err := os.Stat(pub); err != nil {
			t.Fatal("a public key file is not an original private key and must stay")
		}
		if w.vault.Called("Sync") != 2 {
			t.Fatalf("a sync must confirm before deleting: %v", w.vault.Calls)
		}
	})

	t.Run("keeps files when the confirming sync fails", func(t *testing.T) {
		w, src, key, _ := setup(t)
		w.vault.FailSyncOnCall = 2
		if code := w.run("keys", "import", src, "--remove-originals"); code != ui.ExitError {
			t.Fatalf("exit %d, want %d", code, ui.ExitError)
		}
		if _, err := os.Stat(key); err != nil {
			t.Fatal("the original must be kept when the key cannot be confirmed in Bitwarden")
		}
		if len(w.vault.Created) != 1 {
			t.Fatal("the key itself was imported")
		}
	})

	t.Run("dry-run deletes nothing", func(t *testing.T) {
		w, src, key, _ := setup(t)
		if code := w.run("keys", "import", src, "--remove-originals", "--dry-run"); code != ui.ExitOK {
			t.Fatalf("exit %d", code)
		}
		if _, err := os.Stat(key); err != nil {
			t.Fatal("--dry-run must not delete")
		}
	})
}
