package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

// writeConfig puts body in the world's config file.
func (w *world) writeConfig(body string) {
	w.t.Helper()
	if err := os.MkdirAll(w.plat.Config, 0o700); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(w.plat.Config, config.FileName), []byte(body), 0o600); err != nil {
		w.t.Fatal(err)
	}
}

func TestProfileFlagAndConfigShow(t *testing.T) {
	w := newWorld(t)
	w.writeConfig("[profiles.acme]\nscope = \"org\"\norganization = \"Acme\"\n")
	w.addKey("1", "SSH - mine", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	w.addKey("2", "SSH - theirs", "org-1", "SHA256:bbb", fixturePub(t, "rsa2048"))

	if code := w.run("--profile", "acme", "keys", "list"); code != ui.ExitOK || !strings.Contains(w.out.String(), "theirs") || strings.Contains(w.out.String(), "mine") {
		t.Fatalf("exit %d: %s%s", code, w.out.String(), w.errOut.String())
	}
	if code := w.run("--profile", "acme", "config", "show"); code != ui.ExitOK || !strings.Contains(w.out.String(), "Perfil: acme") {
		t.Fatalf("show: %d\n%s", code, w.out.String())
	}
	if code := w.run("--profile", "nope", "keys", "list"); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "acme") {
		t.Fatalf("unknown profile from the flag: %d %s", code, w.errOut.String())
	}
	w.env[config.EnvProfile()] = "nope"
	if code := w.run("keys", "list"); code != ui.ExitError {
		t.Fatalf("unknown profile from the environment: %d %s", code, w.errOut.String())
	}
}

func TestEachProfileHasItsOwnBitwardenData(t *testing.T) {
	w := newWorld(t)
	a := newApp(nil, &w.out, &w.errOut)
	cfg := config.Defaults()

	own := a.newBW(cfg, w.plat, w.prompt).(*vault.BW)
	if own.AppData != "" || own.Store.(vault.FileStore).Dir != w.plat.Cache {
		t.Fatalf("the default account keeps bw's folder and its session cache: %+v", own)
	}
	cfg.ActiveProfile = "acme"
	acme := a.newBW(cfg, w.plat, w.prompt).(*vault.BW)
	if acme.AppData != filepath.Join(w.plat.Config, "profiles", "acme", "bw") {
		t.Fatalf("appdata = %q", acme.AppData)
	}
	if dir := acme.Store.(vault.FileStore).Dir; dir != filepath.Join(w.plat.Cache, "profiles", "acme") {
		t.Fatalf("session cache = %q", dir)
	}
}

func TestLockLocksEveryProfile(t *testing.T) {
	w := newWorld(t)
	w.writeConfig("[profiles.acme]\n[profiles.globex]\n")
	if code := w.run("lock"); code != ui.ExitOK || w.vault.Called("Lock") != 3 {
		t.Fatalf("exit %d, locks %d: %s", code, w.vault.Called("Lock"), w.errOut.String())
	}
	w.vault.Calls = nil
	if code := w.run("--profile", "acme", "lock"); code != ui.ExitOK || w.vault.Called("Lock") != 1 {
		t.Fatalf("one profile: exit %d, locks %d", code, w.vault.Called("Lock"))
	}
}

func TestLockIgnoresProfilesThatNeverLoggedIn(t *testing.T) {
	w := newWorld(t)
	w.writeConfig("[profiles.acme]\n")
	w.vault.LockErr = vault.ErrNotLoggedIn
	if code := w.run("lock"); code != ui.ExitOK {
		t.Fatalf("locking everything: exit %d: %s", code, w.errOut.String())
	}
	if code := w.run("--profile", "acme", "lock"); code != ui.ExitVaultLocked {
		t.Fatalf("a named profile reports it: exit %d", code)
	}
}
