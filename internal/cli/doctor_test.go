package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/cli-kit/doctor"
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

func doctorFindings(t *testing.T, w *world) (int, map[string]doctor.Finding) {
	t.Helper()
	code := w.run("--json", "doctor")
	var list []doctor.Finding
	if err := json.Unmarshal(w.out.Bytes(), &list); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, w.out.String())
	}
	bad := map[string]doctor.Finding{}
	for _, f := range list {
		if f.Status != doctor.StatusOK {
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

func TestDoctorWarnsAboutPrivateKeysOnDisk(t *testing.T) {
	w, _ := healthyWorld(t)
	winSSH := filepath.Join(w.plat.WinHome, ".ssh")
	plain, locked := w.homeFile(".ssh/old_key"), filepath.Join(winSSH, "id_ed25519")
	writeFile(t, plain, string(fixture(t, "ed25519_openssh")))
	writeFile(t, locked, string(fixture(t, "ed25519_openssh_enc")))
	// Not private keys: no warning for these.
	writeFile(t, w.homeFile(".ssh/known_hosts"), "host ssh-ed25519 AAAA\n")
	writeFile(t, filepath.Join(winSSH, "server.crt"), string(fixture(t, "cert.pem")))

	code := w.run("--json", "doctor")
	var list []doctor.Finding
	if err := json.Unmarshal(w.out.Bytes(), &list); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, w.out.String())
	}
	got := map[string]bool{}
	for _, f := range list {
		if f.Check == "private-key" {
			got[f.Message] = true
		}
	}
	want := []string{
		"hay una llave privada en disco (sin passphrase): " + plain,
		"hay una llave privada en disco (con passphrase): " + locked,
	}
	if code != ui.ExitOK || len(got) != len(want) || !got[want[0]] || !got[want[1]] {
		t.Fatalf("exit %d, findings %v\nwant %v", code, got, want)
	}
	if strings.Contains(w.out.String(), "PRIVATE KEY") {
		t.Fatal("doctor showed key content")
	}
	for _, p := range []string{plain, locked} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("doctor must not touch the file: %v", err)
		}
	}
}

func TestDoctorReportsAPowerShellPolicyThatBlocksTheProfile(t *testing.T) {
	w, f := setupWorld(t)
	w.plat.KindValue = platform.Windows
	w.probe = func(context.Context, []string) agent.Result {
		return agent.Result{Status: agent.HasKeys, Keys: make([]agent.Key, 1)}
	}
	f.policy = "Restricted"
	code, bad := doctorFindings(t, w)
	got, ok := bad["execution-policy"]
	if !ok || code != ui.ExitOK || !strings.Contains(got.Fix, allowProfiles) {
		t.Fatalf("exit %d, problems %+v", code, bad)
	}
	f.policy = "RemoteSigned"
	if _, bad = doctorFindings(t, w); bad["execution-policy"].Check != "" {
		t.Fatalf("a policy that allows the profile was reported: %+v", bad)
	}
}

// The text and the JSON of doctor are a public output: they must not change when its internals do.
func TestDoctorOutputIsStable(t *testing.T) {
	for _, mode := range []struct {
		name string
		args []string
	}{{"text", []string{"doctor"}}, {"json", []string{"--json", "doctor"}}} {
		t.Run(mode.name, func(t *testing.T) {
			w, f := healthyWorld(t)
			f.agentService = "START_TYPE : 2 AUTO_START"
			f.bwVersion = "2024.12.0"
			f.bwStatus = "unauthenticated"
			w.run(mode.args...)
			got := w.out.String()
			for from, to := range map[string]string{w.plat.WinHome: "<win>", w.home: "<home>", buildinfo.Name: "<name>"} {
				got = strings.ReplaceAll(got, from, to)
			}
			path := filepath.Join("testdata", "doctor_"+mode.name+".golden")
			if os.Getenv("WRITE_GOLDEN") != "" {
				if err := os.MkdirAll("testdata", 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil || got != string(want) {
				t.Errorf("the output of doctor changed (%v):\n%s", err, got)
			}
		})
	}
}
