package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// healthyWorld is a WSL machine after a successful setup.
func healthyWorld(t *testing.T) (*world, *fakeSystem) {
	t.Helper()
	w, f := setupWorld(t)
	sock := agent.BridgeSocket(w.home)
	w.env["SSH_AUTH_SOCK"] = sock
	w.probe = func(context.Context, []string) agent.Result {
		return agent.Result{Status: agent.HasKeys, Address: sock, Keys: make([]agent.Key, 2)}
	}
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("setup: exit %d:\n%s", code, w.out.String())
	}
	for _, dir := range []string{filepath.Join(w.home, ".ssh"), filepath.Join(w.plat.WinHome, ".ssh")} {
		writeFile(t, filepath.Join(dir, "id_ed25519.pub"), "ssh-ed25519 AAAA\n")
	}
	f.bridgeActive = true
	return w, f
}

func doctorFindings(t *testing.T, w *world) (int, map[string]finding) {
	t.Helper()
	code := w.run("--json", "doctor")
	var list []finding
	if err := json.Unmarshal(w.out.Bytes(), &list); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, w.out.String())
	}
	bad := map[string]finding{}
	for _, f := range list {
		if f.Status != findingOK {
			bad[f.Check] = f
		}
	}
	return code, bad
}

func TestDoctorHealthy(t *testing.T) {
	w, _ := healthyWorld(t)
	code, bad := doctorFindings(t, w)
	if code != ui.ExitOK || len(bad) != 0 {
		t.Fatalf("exit %d, problems %+v", code, bad)
	}
	if code := w.run("doctor"); code != ui.ExitOK || !strings.Contains(w.out.String(), "OK ") {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
}

func TestDoctorDetects(t *testing.T) {
	noAgent := func(w *world, _ *fakeSystem) {
		w.probe = func(context.Context, []string) agent.Result {
			return agent.Result{Status: agent.NoAgent, Err: errors.New("refused")}
		}
	}
	hostsConf := "# x - administrado por " + buildinfo.Name + " (2026-12-10)\nHost x\n    HostName x\n    IdentityFile ~/.ssh/gone.pub\n"
	tests := []struct {
		name   string
		break_ func(w *world, f *fakeSystem)
		check  string
		code   int
		fix    string
	}{
		{"no agent", noAgent, "agent", ui.ExitNoAgent, "setup"},
		{"locked vault", func(w *world, _ *fakeSystem) {
			w.probe = func(context.Context, []string) agent.Result { return agent.Result{Status: agent.NoKeys} }
		}, "agent", ui.ExitError, "desbloquea"},
		{"Windows ssh-agent active", func(_ *world, f *fakeSystem) { f.agentService = "START_TYPE : 2 AUTO_START" }, "windows-agent", ui.ExitError, "Set-Service"},
		{"bridge down", func(_ *world, f *fakeSystem) { f.bridgeActive = false }, "bridge", ui.ExitError, "setup"},
		{"no Windows executable", func(w *world, _ *fakeSystem) { _ = os.Remove(windowsBinary(w.plat.WinHome)) }, "windows-exe", ui.ExitError, "setup"},
		{"other version on Windows", func(w *world, _ *fakeSystem) {
			writeFile(t, windowsBinary(w.plat.WinHome), `{"version":"9","commit":"x"}`)
		}, "windows-exe", ui.ExitOK, "--windows-exe"},
		{"not logged in", func(_ *world, f *fakeSystem) { f.bwStatus = "unauthenticated" }, "session", ui.ExitOK, "bw login"},
		{"old bw", func(_ *world, f *fakeSystem) { f.bwVersion = "2024.12.0" }, "bw", ui.ExitOK, "actualiza"},
		{"bw missing", func(_ *world, f *fakeSystem) { f.bwMissing = true }, "bw", ui.ExitError, "bitwarden.com"},
		{"terminal without the profile", func(w *world, _ *fakeSystem) { w.env["SSH_AUTH_SOCK"] = "/tmp/other" }, "auth-sock", ui.ExitOK, "terminal nueva"},
		{"no profile block", func(w *world, _ *fakeSystem) { _ = os.Remove(w.homeFile(".bashrc")) }, "profile", ui.ExitOK, "setup"},
		{"no Include", func(w *world, _ *fakeSystem) { _ = os.Remove(w.sshConfig()) }, "include", ui.ExitOK, "setup"},
		{"no default .pub", func(w *world, _ *fakeSystem) { _ = os.Remove(w.homeFile(".ssh/id_ed25519.pub")) }, "default-pub", ui.ExitOK, "keys pub id_ed25519"},
		{"host without its .pub", func(w *world, _ *fakeSystem) { writeFile(t, w.hostsConf(), hostsConf) }, "host-pub", ui.ExitError, "keys pub gone"},
		{"host without PubkeyAuthentication, when asked for", func(w *world, _ *fakeSystem) {
			w.env[buildinfo.EnvPrefix()+"SSH_PUBKEY_UNBOUND"] = "true"
			writeFile(t, w.hostsConf(), hostsConf)
		}, "pubkey-unbound", ui.ExitError, "host add x x --key gone"},
		{"key host with unbound", func(w *world, _ *fakeSystem) {
			writeFile(t, w.hostsConf(), hostsConf+"    PubkeyAuthentication unbound\n")
		}, "unbound", ui.ExitError, "host add x x --key gone"},
		{"agent path with backslashes", func(w *world, _ *fakeSystem) {
			writeFile(t, w.hostsConf(), "# gw - administrado por "+buildinfo.Name+" (2026-12-10)\nHost gw\n    HostName s.example.com\n    User u\n"+
				"    IdentityAgent \\\\.\\pipe\\openssh-ssh-agent\n    PubkeyAuthentication unbound\n")
		}, "agent-path", ui.ExitError, "host add gw s.example.com u --agent"},
		{"agent host with unbound", func(w *world, _ *fakeSystem) {
			writeFile(t, w.hostsConf(), "# gw - administrado por "+buildinfo.Name+" (2026-12-10)\nHost gw\n    HostName s.example.com\n    User u\n"+
				"    IdentityAgent //./pipe/openssh-ssh-agent\n    PubkeyAuthentication unbound\n")
		}, "agent-unbound", ui.ExitError, "host add gw s.example.com u --agent"},
		{"old version left", func(w *world, _ *fakeSystem) {
			writeFile(t, w.homeFile(".profile"), "# >>> bitwarden-ssh-agent-env >>>\n# <<< bitwarden-ssh-agent-env <<<\n")
		}, "legacy", ui.ExitOK, "setup"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, f := healthyWorld(t)
			tt.break_(w, f)
			code, bad := doctorFindings(t, w)
			got, ok := bad[tt.check]
			if !ok || code != tt.code {
				t.Fatalf("exit %d (want %d), problems %+v", code, tt.code, bad)
			}
			if !strings.Contains(got.Fix, tt.fix) {
				t.Fatalf("fix = %q, want it to mention %q", got.Fix, tt.fix)
			}
		})
	}
}

func TestDoctorChangesNothing(t *testing.T) {
	w, f := healthyWorld(t)
	before := w.readFile(w.homeFile(".bashrc"))
	_ = os.Remove(w.sshConfig())
	f.calls = nil
	w.run("doctor")
	if _, err := os.Stat(w.sshConfig()); err == nil || w.readFile(w.homeFile(".bashrc")) != before {
		t.Fatal("doctor wrote files")
	}
	for _, c := range f.calls {
		for _, verb := range []string{"restart", "enable", "disable", "daemon-reload", " start "} {
			if strings.Contains(c, verb) && !strings.Contains(c, "is-enabled") {
				t.Fatalf("doctor ran %q", c)
			}
		}
	}
}
