package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/ui"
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
