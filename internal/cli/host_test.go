package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// named puts the command name in a text written with the NAME placeholder.
func named(s string) string { return strings.ReplaceAll(s, "NAME", buildinfo.Name) }

func (w *world) readFile(path string) string {
	w.t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		w.t.Fatal(err)
	}
	return string(b)
}

func (w *world) sshConfig() string { return filepath.Join(w.home, ".ssh", "config") }
func (w *world) hostsConf() string {
	return filepath.Join(w.home, ".ssh", named("NAME"), "hosts.conf")
}

var includeLine = named("Include ~/.ssh/NAME/hosts.conf")

func TestHostAddWithKey(t *testing.T) {
	w := newWorld(t)
	if err := os.MkdirAll(filepath.Join(w.home, ".ssh"), 0o700); err != nil {
		t.Fatal(err)
	}
	original := "Host old\n    User x\n"
	if err := os.WriteFile(w.sshConfig(), []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	code := w.run("host", "add", "mi-servidor", "servidor.ejemplo.com", "deploy", "2222", "--key", "mi-servidor")
	if code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	want := named("# mi-servidor - administrado por NAME (2026-12-09)\n") +
		"Host mi-servidor\n" +
		"    HostName servidor.ejemplo.com\n" +
		"    User deploy\n" +
		"    Port 2222\n" +
		"    IdentityFile ~/.ssh/mi-servidor.pub\n" +
		"    IdentitiesOnly yes\n" +
		"    PubkeyAuthentication unbound\n"
	if got := w.readFile(w.hostsConf()); got != want {
		t.Fatalf("hosts.conf:\n%s\nwant:\n%s", got, want)
	}
	cfg := w.readFile(w.sshConfig())
	if !strings.HasPrefix(cfg, named("# >>> NAME >>>\n")+includeLine+named("\n# <<< NAME <<<\n\nHost old\n")) || !strings.HasSuffix(cfg, original) {
		t.Fatalf("config:\n%s", cfg)
	}
	if !strings.Contains(w.errOut.String(), "falta") || !strings.Contains(w.errOut.String(), "keys pub mi-servidor") {
		t.Fatalf("a missing .pub must be reported with the fix:\n%s", w.errOut.String())
	}
	out := w.out.String()
	for _, must := range []string{"AÑADIDO", "host authorize mi-servidor", "ssh-copy-id -i ~/.ssh/mi-servidor.pub -p 2222 deploy@servidor.ejemplo.com"} {
		if !strings.Contains(out, must) {
			t.Fatalf("output lacks %q:\n%s", must, out)
		}
	}
	if w.vault.Called("Unlock") != 0 {
		t.Fatal("--key must not need Bitwarden")
	}
}

func TestHostAddIsIdempotent(t *testing.T) {
	w := newWorld(t)
	args := []string{"host", "add", "srv", "srv.example.com", "u", "--key", "k"}
	if code := w.run(args...); code != ui.ExitOK {
		t.Fatalf("first run: exit %d: %s", code, w.errOut.String())
	}
	cfg, hosts := w.readFile(w.sshConfig()), w.readFile(w.hostsConf())
	w.now = w.now.AddDate(0, 0, 3)
	if code := w.run(args...); code != ui.ExitOK {
		t.Fatalf("second run: exit %d: %s", code, w.errOut.String())
	}
	if w.readFile(w.sshConfig()) != cfg || w.readFile(w.hostsConf()) != hosts {
		t.Fatal("repeating the command changed the files")
	}
	if !strings.Contains(w.out.String(), "SIN CAMBIOS") || strings.Contains(w.out.String(), "INCLUDE") {
		t.Fatalf("output:\n%s", w.out.String())
	}
	for _, f := range []string{w.sshConfig(), w.hostsConf()} {
		if m, _ := filepath.Glob(f + ".bak-*"); len(m) != 0 {
			t.Fatalf("an unchanged run left backups: %v", m)
		}
	}
}

func TestHostAddUpdatesAnExistingHost(t *testing.T) {
	w := newWorld(t)
	w.run("host", "add", "srv", "old.example.com", "--key", "k")
	if code := w.run("host", "add", "srv", "new.example.com", "--key", "k"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	got := w.readFile(w.hostsConf())
	if strings.Contains(got, "old.example.com") || strings.Count(got, "Host srv") != 1 || !strings.Contains(w.out.String(), "ACTUALIZADO") {
		t.Fatalf("hosts.conf:\n%s\nout:\n%s", got, w.out.String())
	}
}

func TestHostAddDefaultKeyWarns(t *testing.T) {
	w := newWorld(t)
	if code := w.run("host", "add", "srv", "srv.example.com"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if !strings.Contains(w.readFile(w.hostsConf()), "IdentityFile ~/.ssh/id_ed25519.pub") {
		t.Fatalf("default key not used:\n%s", w.readFile(w.hostsConf()))
	}
	if !strings.Contains(w.errOut.String(), "por defecto") || !strings.Contains(w.errOut.String(), "--new-key") {
		t.Fatalf("no warning about the default key:\n%s", w.errOut.String())
	}
}

func TestHostAddPubkeyUnboundCanBeDisabled(t *testing.T) {
	w := newWorld(t)
	w.env["BWKEYSSH_SSH_PUBKEY_UNBOUND"] = "false"
	if code := w.run("host", "add", "srv", "srv.example.com", "--key", "k"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if strings.Contains(w.readFile(w.hostsConf()), "PubkeyAuthentication") {
		t.Fatalf("PubkeyAuthentication written despite ssh.pubkey_unbound = false:\n%s", w.readFile(w.hostsConf()))
	}
}

func TestHostAddNewKey(t *testing.T) {
	w := newWorld(t)
	if code := w.run("host", "add", "produccion", "prod.example.com", "ubuntu", "--new-key"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	if len(w.vault.Created) != 1 {
		t.Fatalf("created %d items, want 1", len(w.vault.Created))
	}
	n := w.vault.Created[0]
	if n.Name != "SSH - produccion" || !strings.Contains(n.Notes, "Generada el 2026-12-09") {
		t.Fatalf("item = %q / %q", n.Name, n.Notes)
	}
	if f, err := keys.Detect(n.PrivateKey); f != keys.OpenSSH || err != nil {
		t.Fatalf("stored key = %v, %v", f, err)
	}
	signer, _, err := keys.Parse(n.PrivateKey, nil)
	if err != nil {
		t.Fatal(err)
	}
	pub, _ := keys.PublicKey(signer)
	if pub.Type() != ssh.KeyAlgoED25519 {
		t.Fatalf("key type %s, want ed25519", pub.Type())
	}

	pubFile := filepath.Join(w.home, ".ssh", "produccion.pub")
	if got := strings.TrimSpace(w.readFile(pubFile)); got != keys.AuthorizedKey(pub, "produccion") {
		t.Fatalf(".pub = %q", got)
	}
	if !strings.Contains(w.readFile(w.hostsConf()), "IdentityFile ~/.ssh/produccion.pub") {
		t.Fatalf("hosts.conf:\n%s", w.readFile(w.hostsConf()))
	}
	// The private key never reaches the disk.
	entries, _ := os.ReadDir(filepath.Join(w.home, ".ssh"))
	for _, e := range entries {
		if e.Name() == "produccion" {
			t.Fatal("the private key was written to disk")
		}
	}
	if strings.Contains(w.out.String()+w.errOut.String(), "PRIVATE KEY") {
		t.Fatal("the private key was printed")
	}
}

func TestHostAddNewKeyCanBeRepeated(t *testing.T) {
	w := newWorld(t)
	args := []string{"host", "add", "produccion", "prod.example.com", "--new-key"}
	if code := w.run(args...); code != ui.ExitOK {
		t.Fatalf("first run: exit %d: %s", code, w.errOut.String())
	}
	hosts, pub := w.readFile(w.hostsConf()), w.readFile(filepath.Join(w.home, ".ssh", "produccion.pub"))
	if code := w.run(args...); code != ui.ExitOK {
		t.Fatalf("second run: exit %d: %s", code, w.errOut.String())
	}
	if len(w.vault.Created) != 1 {
		t.Fatalf("a repeat created another key: %d items", len(w.vault.Created))
	}
	if w.readFile(w.hostsConf()) != hosts || w.readFile(filepath.Join(w.home, ".ssh", "produccion.pub")) != pub {
		t.Fatal("a repeat changed the files")
	}
}

func TestHostAddNewKeyWritesNothingWhenBitwardenFails(t *testing.T) {
	w := newWorld(t)
	w.vault.CreateErr = os.ErrPermission
	if code := w.run("host", "add", "produccion", "prod.example.com", "--new-key"); code != ui.ExitError {
		t.Fatalf("exit %d, want %d", code, ui.ExitError)
	}
	for _, p := range []string{w.sshConfig(), w.hostsConf(), filepath.Join(w.home, ".ssh", "produccion.pub")} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("%s was written although the key was not created", p)
		}
	}
}

func TestHostAddAgentOnWindows(t *testing.T) {
	w := newWorld(t)
	w.plat.KindValue = platform.Windows
	if code := w.run("host", "add", "srv-gw", "srv.example.com", "deploy", "--agent"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	got := w.readFile(w.hostsConf())
	if !strings.Contains(got, "    IdentityAgent \\\\.\\pipe\\openssh-ssh-agent\r\n") || strings.Contains(got, "IdentityFile") || strings.Contains(got, "IdentitiesOnly") {
		t.Fatalf("agent block:\n%q", got)
	}
	if !strings.Contains(got, "PubkeyAuthentication unbound\r\n") || strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Fatalf("a Windows file must be CRLF with PubkeyAuthentication unbound:\n%q", got)
	}
	if strings.Contains(w.out.String(), "authorize") {
		t.Fatal("agent mode has no key to authorize")
	}
}

func TestHostAddTargetsUnderWSL(t *testing.T) {
	win := t.TempDir()
	setup := func(t *testing.T) *world {
		w := newWorld(t)
		w.plat.KindValue = platform.WSL
		w.plat.WinHome = win
		return w
	}
	winHosts := filepath.Join(win, ".ssh", named("NAME"), "hosts.conf")

	t.Run("key writes both", func(t *testing.T) {
		w := setup(t)
		if code := w.run("host", "add", "srv", "srv.example.com", "--key", "k"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if strings.Contains(w.readFile(w.hostsConf()), "\r") || !strings.Contains(w.readFile(winHosts), "\r\n") {
			t.Fatal("WSL must be LF and Windows CRLF")
		}
	})
	t.Run("agent writes only Windows", func(t *testing.T) {
		w := setup(t)
		if code := w.run("host", "add", "srv-gw", "srv.example.com", "--agent"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if _, err := os.Stat(w.hostsConf()); err == nil {
			t.Fatal("--agent wrote the WSL config by default")
		}
		if !strings.Contains(w.readFile(winHosts), "IdentityAgent") {
			t.Fatalf("Windows config:\n%s", w.readFile(winHosts))
		}
	})
	t.Run("local", func(t *testing.T) {
		w := setup(t)
		if code := w.run("host", "add", "srv", "srv.example.com", "--key", "k", "--target", "local"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if _, err := os.Stat(w.hostsConf()); err != nil {
			t.Fatal("--target local did not write the WSL config")
		}
	})
	t.Run("Windows folder unknown", func(t *testing.T) {
		w := setup(t)
		w.plat.WinHomeErr = os.ErrNotExist
		if code := w.run("host", "add", "srv", "srv.example.com", "--key", "k"); code != ui.ExitOK {
			t.Fatalf("both must fall back to WSL: exit %d: %s", code, w.errOut.String())
		}
		if !strings.Contains(w.errOut.String(), "AVISO") {
			t.Fatalf("no warning:\n%s", w.errOut.String())
		}
		if code := w.run("host", "add", "srv", "srv.example.com", "--agent"); code != ui.ExitError {
			t.Fatalf("--agent needs Windows: exit %d, want %d", code, ui.ExitError)
		}
	})
}

func TestHostAddUsageErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		mention string
	}{
		{"no alias", []string{"host", "add"}, "[alias]"},
		{"no host", []string{"host", "add", "srv"}, "[host]"},
		{"bad alias", []string{"host", "add", "a b", "h"}, "alias"},
		{"wildcard alias", []string{"host", "add", "a*", "h"}, "alias"},
		{"bad port", []string{"host", "add", "srv", "h", "u", "99999"}, "puerto"},
		{"bad key name", []string{"host", "add", "srv", "h", "--key", "../x"}, "nombre de llave"},
		{"key and new-key", []string{"host", "add", "srv", "h", "--key", "k", "--new-key"}, "key"},
		{"bad target", []string{"host", "add", "srv", "h", "--key", "k", "--target", "moon"}, "--target"},
		{"windows target on Linux", []string{"host", "add", "srv", "h", "--key", "k", "--target", "windows"}, "windows"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			if code := w.run(tt.args...); code != ui.ExitUsage {
				t.Fatalf("exit %d, want %d\n%s\n%s", code, ui.ExitUsage, w.out.String(), w.errOut.String())
			}
			if !strings.Contains(w.out.String()+w.errOut.String(), tt.mention) {
				t.Fatalf("the message must mention %q:\n%s\n%s", tt.mention, w.out.String(), w.errOut.String())
			}
			if _, err := os.Stat(w.hostsConf()); err == nil {
				t.Fatal("a usage error wrote files")
			}
		})
	}
}

func TestHostAddAsksWhatIsMissing(t *testing.T) {
	w := newWorld(t)
	w.prompt.interactive = true
	w.prompt.texts = map[string]string{
		"Alias del host":                   "srv",
		"Servidor (nombre o IP)":           "srv.example.com",
		"Usuario (vacío = el que use ssh)": "deploy",
		"Puerto":                           "2200",
	}
	if code := w.run("host", "add", "--key", "k"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	got := w.readFile(w.hostsConf())
	for _, must := range []string{"Host srv\n", "HostName srv.example.com", "User deploy", "Port 2200"} {
		if !strings.Contains(got, must) {
			t.Fatalf("hosts.conf lacks %q:\n%s", must, got)
		}
	}
}

func TestHostListAndRm(t *testing.T) {
	w := newWorld(t)
	w.run("host", "add", "alpha", "alpha.example.com", "deploy", "2222", "--key", "alpha")
	w.run("host", "add", "gw", "gw.example.com", "--agent")
	// A hand-written block in the hosts file, with a comment above the next one.
	hand := "\n# my own note\nHost manual\n    HostName manual.example.com\n    IdentityFile ~/.ssh/manual.pub\n"
	if err := os.WriteFile(w.hostsConf(), []byte(w.readFile(w.hostsConf())+hand), 0o600); err != nil {
		t.Fatal(err)
	}

	if code := w.run("host", "list"); code != ui.ExitOK {
		t.Fatalf("list: exit %d: %s", code, w.errOut.String())
	}
	out := w.out.String()
	for _, want := range []string{"ALIAS", "alpha", "alpha.example.com", "deploy", "2222", "(agente)", "manual", "local"} {
		if !strings.Contains(out, want) {
			t.Fatalf("list lacks %q:\n%s", want, out)
		}
	}

	if code := w.run("--json", "host", "list"); code != ui.ExitOK {
		t.Fatalf("list --json: exit %d", code)
	}
	var rows []hostRow
	if err := json.Unmarshal(w.out.Bytes(), &rows); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, w.out.String())
	}
	if len(rows) != 3 || rows[0].Alias != "alpha" || rows[0].Key != "alpha" || rows[0].Port != 2222 || !rows[0].Managed ||
		!rows[1].Agent || rows[1].Port != 22 || rows[2].Alias != "manual" || rows[2].Managed || rows[2].Key != "manual" {
		t.Fatalf("rows = %+v", rows)
	}

	if code := w.run("host", "rm", "alpha"); code != ui.ExitOK {
		t.Fatalf("rm: exit %d: %s", code, w.errOut.String())
	}
	if !strings.Contains(w.out.String(), "QUITADO") || !strings.Contains(w.out.String(), "La llave alpha no se tocó") {
		t.Fatalf("rm output:\n%s", w.out.String())
	}
	got := w.readFile(w.hostsConf())
	if strings.Contains(got, "alpha") || !strings.Contains(got, "Host gw") || !strings.Contains(got, "# my own note\nHost manual") || strings.Contains(got, "\n\n\n") {
		t.Fatalf("hosts.conf after rm:\n%s", got)
	}
	if code := w.run("host", "rm", "alpha"); code != ui.ExitError || !strings.Contains(w.errOut.String()+w.out.String(), "host list") {
		t.Fatalf("rm of an unknown host: exit %d\n%s\n%s", code, w.out.String(), w.errOut.String())
	}
}

func TestHostListEmpty(t *testing.T) {
	w := newWorld(t)
	if code := w.run("host", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "No hay hosts") {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if code := w.run("--json", "host", "list"); code != ui.ExitOK || strings.TrimSpace(w.out.String()) != "[]" {
		t.Fatalf("empty JSON must be []: exit %d: %q", code, w.out.String())
	}
}

func TestHostAddAgentOnLinuxHasNoPipe(t *testing.T) {
	w := newWorld(t)
	if code := w.run("host", "add", "gw", "gw.example.com", "--agent"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	got := w.readFile(w.hostsConf())
	if strings.Contains(got, "IdentityAgent") || strings.Contains(got, "IdentityFile") {
		t.Fatalf("the pipe is for Windows only:\n%s", got)
	}
}
