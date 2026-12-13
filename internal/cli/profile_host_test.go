package cli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/ui"
)

const twoProfiles = "[profiles.acme]\ndefault_key = \"work\"\n"

func (w *world) profileHosts(profile string) string {
	return filepath.Join(w.home, ".ssh", named("NAME"), "hosts."+profile+".conf")
}

func (w *world) profilePub(profile, key string) string {
	return filepath.Join(w.home, ".ssh", named("NAME"), profile, key+".pub")
}

func TestProfileHostsLiveApart(t *testing.T) {
	w := newWorld(t)
	w.writeConfig(twoProfiles)
	w.addKey("1", "SSH - work", "", "SHA256:aaa", fixturePub(t, "ed25519"))

	if code := w.run("--profile", "acme", "keys", "pub", "work"); code != ui.ExitOK {
		t.Fatalf("keys pub: %d %s", code, w.errOut.String())
	}
	if _, err := os.Stat(w.profilePub("acme", "work")); err != nil {
		t.Fatalf("a profile's .pub goes in its own folder: %v", err)
	}
	if code := w.run("--profile", "acme", "host", "add", "job", "job.example", "deploy"); code != ui.ExitOK {
		t.Fatalf("host add: %d %s", code, w.errOut.String())
	}
	got := w.readFile(w.profileHosts("acme"))
	if !strings.Contains(got, named("IdentityFile ~/.ssh/NAME/acme/work.pub")) {
		t.Fatalf("profile default key:\n%s", got)
	}
	config := w.readFile(w.sshConfig())
	if !strings.Contains(config, includeLine+"\n") || !strings.Contains(config, named("Include ~/.ssh/NAME/hosts.*.conf")) {
		t.Fatalf("both files must be included:\n%s", config)
	}

	if code := w.run("host", "add", "home", "home.example", "me", "--key", "mine"); code != ui.ExitOK {
		t.Fatalf("personal host: %d %s", code, w.errOut.String())
	}
	if got := w.readFile(w.hostsConf()); strings.Contains(got, "job") {
		t.Fatalf("personal file must only have personal hosts:\n%s", got)
	}
	if code := w.run("host", "add", "job", "other.example"); code != ui.ExitError || !strings.Contains(w.errOut.String(), "acme") {
		t.Fatalf("an alias of another profile must be refused: %d %s", code, w.errOut.String())
	}

	var rows []hostRow
	w.run("host", "list", "--json")
	if err := json.Unmarshal(w.out.Bytes(), &rows); err != nil || len(rows) != 2 || rows[0].Profile != "personal" || rows[1].Profile != "acme" || rows[1].Key != "work" {
		t.Fatalf("list: %v %+v", err, rows)
	}
	w.run("--profile", "acme", "host", "list")
	if strings.Contains(w.out.String(), "home") || !strings.Contains(w.out.String(), "PERFIL") {
		t.Fatalf("--profile narrows the list:\n%s", w.out.String())
	}
	if code := w.run("host", "rm", "job"); code != ui.ExitOK {
		t.Fatalf("rm finds it in any profile: %d %s", code, w.errOut.String())
	}
	if got := w.readFile(w.profileHosts("acme")); strings.Contains(got, "job") {
		t.Fatalf("not removed:\n%s", got)
	}
}

func TestConnectAndAuthorizeUseTheHostsProfile(t *testing.T) {
	w := newWorld(t)
	w.writeConfig(twoProfiles)
	w.addKey("1", "SSH - work", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	w.run("--profile", "acme", "keys", "pub", "work")
	w.run("--profile", "acme", "host", "add", "job", "job.example", "deploy")

	var ran []string
	w.sshRun = func(_ context.Context, args []string) (int, error) {
		ran = args
		return 0, nil
	}
	// No --profile: the host says which one it is.
	if code := w.run("connect", "job"); code != ui.ExitOK || ran[1] != w.profilePub("acme", "work") {
		t.Fatalf("connect: %d %v %s", code, ran, w.errOut.String())
	}
	var script []byte
	w.sshCapture = func(_ context.Context, _ []string, stdin io.Reader) ([]byte, error) {
		script, _ = io.ReadAll(stdin)
		return []byte(markAdded), nil
	}
	if code := w.run("host", "authorize", "job"); code != ui.ExitOK || !strings.Contains(string(script), strings.Fields(fixturePub(t, "ed25519"))[1]) {
		t.Fatalf("authorize: %d %s", code, w.errOut.String())
	}
}

func TestKeysDefaultWritesTheProfile(t *testing.T) {
	w := newWorld(t)
	w.writeConfig(twoProfiles)
	if code := w.run("--profile", "acme", "keys", "default", "deploy"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s", code, w.errOut.String())
	}
	if got := w.loadProfile("acme").Keys.DefaultKey; got != "deploy" {
		t.Fatalf("acme default = %q", got)
	}
	if got := w.loadProfile("personal").Keys.DefaultKey; got != "id_ed25519" {
		t.Fatalf("personal default must not change: %q", got)
	}
}

func TestHostMultiplexIsOptInAndNotRepeated(t *testing.T) {
	w := newWorld(t)
	for range 2 {
		if code := w.run("host", "add", "box", "box.example", "me", "--key", "k", "--multiplex"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
	}
	got := w.readFile(w.hostsConf())
	for _, line := range []string{"ControlMaster auto", named("ControlPath ~/.ssh/NAME/cm-%C"), "ControlPersist 10m"} {
		if strings.Count(got, line) != 1 {
			t.Fatalf("%q must appear once:\n%s", line, got)
		}
	}
}
