package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

// exportWorld has one Ed25519 and one RSA key in the vault, with the real
// private key of the fixtures.
func exportWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	for _, k := range []struct{ id, name, file, alg string }{
		{"1", "SSH - web", "rsa2048_openssh", "rsa2048"},
		{"2", "SSH - db", "ed25519_openssh", "ed25519"},
	} {
		w.vault.Items = append(w.vault.Items, vault.Item{
			ID: k.id, Name: k.name, PublicKey: fixturePub(t, k.alg), Fingerprint: manifestFingerprints(t)[strings.TrimRight(k.alg, "0123456789")],
			PrivateKey: fixture(t, k.file),
		})
	}
	return w
}

func parseExported(t *testing.T, path, pass string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var calls int
	key, _, err := keys.Parse(data, func() ([]byte, error) { calls++; return []byte(pass), nil })
	if err != nil {
		t.Fatalf("exported file does not parse: %v", err)
	}
	if (pass != "") != (calls == 1) {
		t.Fatalf("passphrase asked %d times for an output encrypted=%v", calls, pass != "")
	}
	pub, _ := keys.PublicKey(key)
	return keys.Fingerprint(pub)
}

func TestKeysExport(t *testing.T) {
	passFile := func(w *world) string { return writePassFile(t, w.home) }
	fps := manifestFingerprints(t)
	tests := []struct {
		name     string
		args     []string
		file     string
		pass     string
		wantFP   string
		wantHead string
	}{
		{"openssh without passphrase", []string{"web", "-f", "openssh", "--no-passphrase"}, "web", "", fps["rsa"], "-----BEGIN OPENSSH PRIVATE KEY-----"},
		{"pem RSA is PKCS#1", []string{"web", "-f", "pem", "--no-passphrase"}, "web.pem", "", fps["rsa"], "-----BEGIN RSA PRIVATE KEY-----"},
		{"pem Ed25519 is PKCS#8", []string{"db", "-f", "pem", "--no-passphrase"}, "db.pem", "", fps["ed25519"], "-----BEGIN PRIVATE KEY-----"},
		{"ppk v3 by default", []string{"db", "-f", "ppk", "--no-passphrase"}, "db.ppk", "", fps["ed25519"], "PuTTY-User-Key-File-3: ssh-ed25519"},
		{"ppk v2", []string{"db", "-f", "ppk", "--ppk-version", "2", "--no-passphrase"}, "db.ppk", "", fps["ed25519"], "PuTTY-User-Key-File-2: ssh-ed25519"},
		{"ppk with passphrase file", []string{"web", "-f", "ppk", "--passphrase-file", "{pass}"}, "web.ppk", "test-passphrase", fps["rsa"], "PuTTY-User-Key-File-3: ssh-rsa"},
		{"pkcs8 encrypted via pem for ed25519", []string{"db", "-f", "pem", "--passphrase-file", "{pass}"}, "db.pem", "test-passphrase", fps["ed25519"], "-----BEGIN ENCRYPTED PRIVATE KEY-----"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := exportWorld(t)
			out := filepath.Join(w.home, "out")
			args := []string{"keys", "export"}
			for _, a := range tt.args {
				args = append(args, strings.ReplaceAll(a, "{pass}", passFile(w)))
			}
			if code := w.run(append(args, "-o", out)...); code != ui.ExitOK {
				t.Fatalf("exit %d: %s", code, w.errOut.String())
			}
			path := filepath.Join(out, tt.file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.HasPrefix(string(data), tt.wantHead) {
				t.Fatalf("file starts with %q, want %q", strings.SplitN(string(data), "\n", 2)[0], tt.wantHead)
			}
			if runtime.GOOS != "windows" {
				if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
					t.Fatalf("mode = %v, want 0600", fi.Mode().Perm())
				}
			}
			if got := parseExported(t, path, tt.pass); got != tt.wantFP {
				t.Fatalf("exported key fingerprint %s, want %s", got, tt.wantFP)
			}
			if !strings.Contains(w.out.String(), "borrar esta copia") {
				t.Fatalf("the reminder to delete the copy is missing:\n%s", w.out.String())
			}
		})
	}
}

func TestKeysExportMissingDataWithoutTerminal(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no name", []string{"keys", "export", "-f", "pem", "--no-passphrase"}, "<nombre>"},
		{"no passphrase choice", []string{"keys", "export", "web", "-f", "pem"}, "--passphrase-file"},
		{"both passphrase flags", []string{"keys", "export", "web", "--no-passphrase", "--passphrase-file", "x"}, "no se pueden usar juntos"},
		{"invalid format", []string{"keys", "export", "web", "-f", "der", "--no-passphrase"}, "openssh, pem, ppk"},
		{"invalid ppk version", []string{"keys", "export", "web", "-f", "ppk", "--ppk-version", "5", "--no-passphrase"}, "2, 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := exportWorld(t)
			out := filepath.Join(w.home, "out")
			if code := w.run(append(tt.args, "-o", out)...); code != ui.ExitUsage {
				t.Fatalf("exit %d, want %d: %s", code, ui.ExitUsage, w.errOut.String())
			}
			if !strings.Contains(w.errOut.String(), tt.want) {
				t.Fatalf("err = %q, want it to mention %q", w.errOut.String(), tt.want)
			}
			if _, err := os.Stat(out); !errors.Is(err, fs.ErrNotExist) {
				t.Fatal("nothing may be written on a usage error")
			}
		})
	}
}

func TestKeysExportUnknownKey(t *testing.T) {
	w := exportWorld(t)
	if code := w.run("keys", "export", "nope", "-f", "pem", "--no-passphrase", "-o", filepath.Join(w.home, "o")); code != ui.ExitError || !strings.Contains(w.errOut.String(), "web, db") {
		t.Fatalf("exit %d, err %q", code, w.errOut.String())
	}
}

func TestKeysExportOverwrite(t *testing.T) {
	w := exportWorld(t)
	out := filepath.Join(w.home, "out")
	target := filepath.Join(out, "web.pem")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	base := []string{"keys", "export", "web", "-f", "pem", "--no-passphrase", "-o", out}

	w.prompt.yes = true // --yes
	if code := w.run(append(base, "--yes")...); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "--force") {
		t.Fatalf("--yes must not overwrite: exit %d, err %q", code, w.errOut.String())
	}
	if got, _ := os.ReadFile(target); string(got) != "old" {
		t.Fatal("the file changed without confirmation")
	}
	if code := w.run(append(base, "--force")...); code != ui.ExitOK {
		t.Fatalf("--force: exit %d: %s", code, w.errOut.String())
	}
	if got, _ := os.ReadFile(target); string(got) == "old" {
		t.Fatal("--force must overwrite")
	}
}

func TestKeysExportInteractive(t *testing.T) {
	w := exportWorld(t)
	out := filepath.Join(w.home, "out")
	w.prompt.interactive = true
	w.prompt.selects = map[string]string{"Formato de exportación": "ppk", "Llave a exportar": "2"}
	w.prompt.passwords = []string{"s3cret", "s3cret"}
	if code := w.run("keys", "export", "-o", out); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if got := parseExported(t, filepath.Join(out, "db.ppk"), "s3cret"); got != manifestFingerprints(t)["ed25519"] {
		t.Fatalf("fingerprint %s", got)
	}

	// Mismatched passphrases stop before anything is written.
	w2 := exportWorld(t)
	out2 := filepath.Join(w2.home, "out")
	w2.prompt.interactive = true
	w2.prompt.selects = map[string]string{"Formato de exportación": "pem", "Llave a exportar": "1"}
	w2.prompt.passwords = []string{"one", "two"}
	if code := w2.run("keys", "export", "-o", out2); code != ui.ExitError || !strings.Contains(w2.errOut.String(), "no coinciden") {
		t.Fatalf("exit %d, err %q", code, w2.errOut.String())
	}
	if _, err := os.Stat(out2); !errors.Is(err, fs.ErrNotExist) {
		t.Fatal("nothing may be written when the passphrases differ")
	}

	// An empty passphrase means "no passphrase"; an overwrite is confirmed.
	w3 := exportWorld(t)
	out3 := filepath.Join(w3.home, "out")
	if err := os.MkdirAll(out3, 0o700); err != nil {
		t.Fatal(err)
	}
	existing := filepath.Join(out3, "web.pem")
	_ = os.WriteFile(existing, []byte("old"), 0o600)
	w3.prompt.interactive, w3.prompt.confirm = true, true
	w3.prompt.passwords = []string{""}
	if code := w3.run("keys", "export", "web", "-f", "pem", "-o", out3); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w3.errOut.String())
	}
	if parseExported(t, existing, "") != manifestFingerprints(t)["rsa"] {
		t.Fatal("overwritten file is not the exported key")
	}
}

// --- keys default (T1.8) ---

func TestKeysDefault(t *testing.T) {
	w := newWorld(t)
	path := filepath.Join(w.plat.Config, config.FileName)

	if code := w.run("keys", "default"); code != ui.ExitOK || !strings.Contains(w.out.String(), "id_ed25519 (por defecto)") {
		t.Fatalf("show: exit %d, out %q", code, w.out.String())
	}

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	original := "# my settings\n[keys]\ndefault_key = \"id_ed25519\" # main\nimport_dir = \"/in\"\n"
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := w.run("keys", "default", "trabajo.pub"); code != ui.ExitOK {
		t.Fatalf("set: exit %d: %s", code, w.errOut.String())
	}
	got, _ := os.ReadFile(path)
	if string(got) != "# my settings\n[keys]\ndefault_key = \"trabajo\" # main\nimport_dir = \"/in\"\n" {
		t.Fatalf("file after set:\n%s", got)
	}
	if backups, _ := filepath.Glob(path + ".bak-*"); len(backups) != 1 {
		t.Fatalf("backups = %v", backups)
	}
	if code := w.run("keys", "default"); code != ui.ExitOK || !strings.Contains(w.out.String(), "trabajo (archivo") {
		t.Fatalf("show after set: exit %d, out %q", code, w.out.String())
	}
	if code := w.run("keys", "default", "trabajo"); code != ui.ExitOK || !strings.Contains(w.out.String(), "ya estaba así") {
		t.Fatalf("idempotent set: exit %d, out %q", code, w.out.String())
	}
	if backups, _ := filepath.Glob(path + ".bak-*"); len(backups) != 1 {
		t.Fatalf("repeating the command must not create backups: %v", backups)
	}
}

func TestKeysDefaultCreatesFileAndWarnsWhenShadowed(t *testing.T) {
	w := newWorld(t)
	if code := w.run("keys", "default", "nueva"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if got, _ := os.ReadFile(filepath.Join(w.plat.Config, config.FileName)); string(got) != "[keys]\ndefault_key = \"nueva\"\n" {
		t.Fatalf("new file:\n%s", got)
	}

	w.env["BWKEYSSH_KEYS_DEFAULT_KEY"] = "otra"
	code := w.run("keys", "default", "tercera")
	if code != ui.ExitError || !strings.Contains(w.errOut.String(), "BWKEYSSH_KEYS_DEFAULT_KEY") {
		t.Fatalf("a shadowing variable must be reported: exit %d, err %q", code, w.errOut.String())
	}
}

func TestKeysDefaultInvalidName(t *testing.T) {
	w := newWorld(t)
	for _, name := range []string{"../x", "a/b", ".."} {
		if code := w.run("keys", "default", name); code != ui.ExitUsage {
			t.Fatalf("%q: exit %d, want %d", name, code, ui.ExitUsage)
		}
	}
}

// --- lock (T1.9) ---

func TestLock(t *testing.T) {
	w := newWorld(t)
	if code := w.run("lock"); code != ui.ExitOK || w.vault.Called("Lock") != 1 || !strings.Contains(w.out.String(), "bloqueado") {
		t.Fatalf("exit %d, calls %v, out %q", code, w.vault.Calls, w.out.String())
	}
	if w.vault.Called("Unlock") != 0 || w.vault.Called("Sync") != 0 {
		t.Fatalf("lock must not unlock or sync: %v", w.vault.Calls)
	}
}
