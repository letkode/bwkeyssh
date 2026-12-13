package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/ui"
)

func gone(path string) bool {
	_, err := os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}

// profiledWorld has a personal host and a host of the profile "acme", with
// its .pub, bw data and cached session.
func profiledWorld(t *testing.T) *world {
	t.Helper()
	w := newWorld(t)
	w.writeConfig("[profiles.acme]\ndefault_key = \"work\"\n\n[profile]\ndefault = \"acme\"\n")
	w.addKey("1", "SSH - work", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	for _, args := range [][]string{
		{"keys", "pub", "work"},
		{"host", "add", "job", "job.example", "me"},
		{"--profile", "personal", "keys", "pub", "work"},
		{"--profile", "personal", "host", "add", "home", "home.example", "me"},
	} {
		if code := w.run(args...); code != ui.ExitOK {
			t.Fatalf("%v: %d %s", args, code, w.errOut.String())
		}
	}
	writeFile(t, filepath.Join(w.plat.Config, "profiles", "acme", "bw", "data.json"), "{}")
	writeFile(t, filepath.Join(w.plat.Cache, "profiles", "acme", "session"), "s")
	return w
}

func TestRemovingAProfileLeavesTheRest(t *testing.T) {
	for _, command := range [][]string{
		{"profile", "rm", "acme"},
		{"--profile", "acme", "uninstall"},
	} {
		w := profiledWorld(t)
		if code := w.run(command...); code != ui.ExitUsage || !strings.Contains(w.errOut.String(), "--remove-hosts") {
			t.Fatalf("%v without a terminal: %d %s", command, code, w.errOut.String())
		}
		if gone(w.profileHosts("acme")) {
			t.Fatal("nothing may be removed without agreement")
		}
		if code := w.run(append(command, "--remove-hosts")...); code != ui.ExitOK {
			t.Fatalf("%v: %d %s%s", command, code, w.out.String(), w.errOut.String())
		}
		for _, path := range []string{
			w.profileHosts("acme"), w.profilePub("acme", "work"),
			filepath.Join(w.plat.Config, "profiles", "acme"), filepath.Join(w.plat.Cache, "profiles", "acme"),
		} {
			if !gone(path) {
				t.Errorf("%v left %s", command, path)
			}
		}
		if gone(w.hostsConf()) || gone(filepath.Join(w.home, ".ssh", "work.pub")) {
			t.Fatalf("%v touched the default account", command)
		}
		cfg := w.readFile(w.configFile())
		if strings.Contains(cfg, "acme") {
			t.Fatalf("%v left the profile in the config:\n%s", command, cfg)
		}
		if ssh := w.readFile(w.sshConfig()); strings.Contains(ssh, "hosts.*.conf") || !strings.Contains(ssh, includeLine) {
			t.Fatalf("%v: include:\n%s", command, ssh)
		}
		if code := w.run("keys", "default"); code != ui.ExitOK {
			t.Fatalf("the configuration must still load: %d %s", code, w.errOut.String())
		}
	}
}

func TestRemovingUnknownOrDefaultProfileIsRefused(t *testing.T) {
	w := profiledWorld(t)
	for _, name := range []string{"personal", "nope"} {
		if code := w.run("profile", "rm", name, "--remove-hosts"); code != ui.ExitError {
			t.Errorf("%s: %d %s", name, code, w.errOut.String())
		}
	}
}

func TestUninstallRemovesEveryProfile(t *testing.T) {
	w := profiledWorld(t)
	if code := w.run("uninstall", "--purge", "--remove-hosts"); code != ui.ExitOK {
		t.Fatalf("%d %s%s", code, w.out.String(), w.errOut.String())
	}
	for _, path := range []string{
		w.hostsConf(), w.profileHosts("acme"), w.profilePub("acme", "work"),
		filepath.Join(w.plat.Config, "profiles", "acme"), filepath.Join(w.plat.Cache, "profiles", "acme", "session"),
	} {
		if !gone(path) {
			t.Errorf("left %s", path)
		}
	}
}
