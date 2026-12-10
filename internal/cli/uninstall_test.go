package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// installed is a WSL machine after setup, with a host and a .pub written by
// the tool.
func installed(t *testing.T) (*world, *fakeSystem, map[string]string) {
	t.Helper()
	w, f := setupWorld(t)
	original := map[string]string{
		w.homeFile(".bashrc"):  "alias l='ls'\n",
		w.homeFile(".profile"): "umask 022\n",
		w.sshConfig():          "Host old\n    User x\n",
	}
	for path, content := range original {
		writeFile(t, path, content)
	}
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("setup: exit %d:\n%s", code, w.out.String())
	}
	w.addKey("1", "SSH - alpha", "", "SHA256:a", fixturePub(t, "ed25519"))
	if code := w.run("keys", "pub", "alpha"); code != ui.ExitOK {
		t.Fatalf("keys pub: exit %d: %s", code, w.errOut.String())
	}
	if code := w.run("host", "add", "srv", "srv.example.com", "--key", "alpha"); code != ui.ExitOK {
		t.Fatalf("host add: exit %d: %s", code, w.errOut.String())
	}
	writeFile(t, w.homeFile(".ssh/mine.pub"), "ssh-ed25519 MINE\n")
	return w, f, original
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestUninstall(t *testing.T) {
	w, f, original := installed(t)
	if code := w.run("uninstall"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s\n%s", code, w.out.String(), w.errOut.String())
	}
	for path, content := range original {
		if got := w.readFile(path); got != content {
			t.Errorf("%s = %q, want it as before: %q", path, got, content)
		}
	}
	if exists(w.unitPath()) || exists(windowsBinary(w.plat.WinHome)) {
		t.Error("the service or the Windows executable remain")
	}
	if !slices.Contains(f.calls, "systemctl --user disable --now "+unitName()) {
		t.Errorf("calls: %q", f.calls)
	}
	if !exists(w.hostsConf()) {
		t.Error("hosts must be kept without consent")
	}
	if !exists(w.homeFile(".ssh/alpha.pub")) {
		t.Error("without --purge the .pub files stay")
	}
	// Again: nothing left to do, and no error.
	if code := w.run("uninstall"); code != ui.ExitOK {
		t.Fatalf("second run: exit %d:\n%s", code, w.out.String())
	}
}

func TestUninstallPurgeAndHosts(t *testing.T) {
	w, _, _ := installed(t)
	if code := w.run("uninstall", "--purge", "--remove-hosts"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if exists(w.homeFile(".ssh/alpha.pub")) || exists(filepath.Join(w.plat.WinHome, ".ssh", "alpha.pub")) {
		t.Error("the .pub files written by the tool remain")
	}
	if !exists(w.homeFile(".ssh/mine.pub")) {
		t.Error("a .pub of the user was removed")
	}
	if exists(w.hostsConf()) {
		t.Error("hosts.conf remains")
	}
}

func TestUninstallAsksAboutHosts(t *testing.T) {
	for _, answer := range []bool{true, false} {
		w, _, _ := installed(t)
		w.prompt.interactive, w.prompt.confirm = true, answer
		if code := w.run("uninstall"); code != ui.ExitOK {
			t.Fatalf("exit %d:\n%s", code, w.out.String())
		}
		if exists(w.hostsConf()) == answer {
			t.Fatalf("answer %v: hosts.conf exists = %v", answer, exists(w.hostsConf()))
		}
		if !strings.Contains(strings.Join(w.prompt.asked, " "), buildinfo.Name) {
			t.Fatalf("the question must name the file: %q", w.prompt.asked)
		}
	}
}
