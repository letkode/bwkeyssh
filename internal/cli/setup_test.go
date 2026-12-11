package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/update"
)

// fakeSystem stands for the programs setup runs. A fake Windows executable is
// a file holding the JSON its "version --json" prints.
type fakeSystem struct {
	calls         []string
	bwMissing     bool
	bwVersion     string
	bwStatus      string
	agentService  string // output of sc.exe qc ssh-agent
	systemd       string // output of is-system-running
	legacyEnabled bool
	psProfile     string
	linger        bool
	lingerDenied  bool
	sudoRan       bool
	bridgeActive  bool
	policy        string // PowerShell execution policy; RemoteSigned when empty
}

func (f *fakeSystem) run(_ context.Context, name string, args ...string) ([]byte, error) {
	line := strings.Join(append([]string{filepath.Base(name)}, args...), " ")
	f.calls = append(f.calls, line)
	switch {
	case filepath.Base(name) == "bw" && name != "bw":
		// bw run by its full path, as just installed.
		if args[0] == "status" {
			return []byte(`{"status":"` + f.bwStatus + `"}`), nil
		}
		return []byte("2026.11.1\n"), nil
	case name == "sudo":
		f.sudoRan = true
		return nil, nil
	case name == "powershell.exe" && strings.Contains(line, "Get-ExecutionPolicy"):
		if f.policy == "" {
			return []byte("RemoteSigned\n"), nil
		}
		return []byte(f.policy + "\n"), nil
	case name == "powershell.exe" && strings.Contains(line, "Set-ExecutionPolicy"):
		f.policy = "RemoteSigned"
		return nil, nil
	case name == "powershell.exe" && strings.Contains(line, "Start-Process"):
		f.agentService = "START_TYPE : 4  DISABLED"
		return nil, nil
	case name == "bw" && f.bwMissing:
		return nil, exec.ErrNotFound
	case line == "bw --version":
		if f.bwVersion != "" {
			return []byte(f.bwVersion + "\n"), nil
		}
		return []byte("2026.11.1\n"), nil
	case line == "bw status":
		return []byte(`{"status":"` + f.bwStatus + `"}`), nil
	case name == "sc.exe":
		return []byte(f.agentService), nil
	case name == "powershell.exe":
		return []byte(f.psProfile + "\r\n"), nil
	case name == "pwsh.exe":
		return nil, exec.ErrNotFound
	case strings.HasPrefix(line, "loginctl show-user"):
		return []byte(map[bool]string{true: "Linger=yes\n", false: "Linger=no\n"}[f.linger]), nil
	case line == "loginctl enable-linger":
		if f.linger || f.lingerDenied {
			return nil, errors.New("access denied")
		}
		return nil, nil
	case line == "systemctl --user is-system-running":
		return []byte(f.systemd + "\n"), nil
	case line == "systemctl --user is-active "+unitName():
		return []byte(map[bool]string{true: "active", false: "inactive"}[f.bridgeActive]), nil
	case strings.HasPrefix(line, "systemctl --user is-enabled"):
		return []byte(map[bool]string{true: "enabled", false: "disabled"}[f.legacyEnabled]), nil
	case strings.HasPrefix(line, "systemctl --user is-active"):
		return []byte(map[bool]string{true: "active", false: "inactive"}[f.legacyEnabled]), nil
	case line == "systemctl --user disable --now "+legacyUnit:
		f.legacyEnabled = false
		return nil, nil
	case name == "systemctl":
		return nil, nil
	case strings.HasSuffix(name, ".exe"):
		b, err := os.ReadFile(name) //nolint:gosec // a fake executable of the test
		return b, err
	}
	return nil, errors.New("unexpected command: " + line)
}

func (f *fakeSystem) ran(prefix string) int {
	var n int
	for _, c := range f.calls {
		if strings.HasPrefix(c, prefix) {
			n++
		}
	}
	return n
}

func thisVersion() string {
	return `{"version":"` + buildinfo.Version + `","commit":"` + buildinfo.Commit + `"}`
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// setupWorld is a WSL machine with the Windows executable next to this
// program, systemd running and Bitwarden serving two keys.
func setupWorld(t *testing.T) (*world, *fakeSystem) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the WSL steps use Unix paths")
	}
	w := newWorld(t)
	w.plat.KindValue = platform.WSL
	w.plat.WinHome = t.TempDir()
	w.env["SHELL"] = "/bin/bash"
	w.executable = filepath.Join(w.home, ".local", "bin", buildinfo.Name)
	writeFile(t, w.executable+".exe", thisVersion())
	f := &fakeSystem{bwStatus: "locked", agentService: "START_TYPE : 4  DISABLED", systemd: "running"}
	w.command = f.run
	w.probe = func(context.Context, []string) agent.Result {
		return agent.Result{Status: agent.HasKeys, Keys: make([]agent.Key, 2)}
	}
	return w, f
}

func (w *world) unitPath() string { return userUnitPath(w.home, unitName()) }

func (w *world) homeFile(name string) string { return filepath.Join(w.home, name) }

func TestSetupUnderWSL(t *testing.T) {
	w, f := setupWorld(t)
	writeFile(t, w.homeFile(".bashrc"), "alias l='ls'\n")
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s\n%s", code, w.out.String(), w.errOut.String())
	}
	relay := windowsBinary(w.plat.WinHome)
	if w.readFile(relay) != thisVersion() {
		t.Fatal("the Windows executable was not installed")
	}
	unit := w.readFile(w.unitPath())
	for _, must := range []string{`ExecStart="` + w.executable + `" "bridge" "--relay" "` + relay + `"`, "Restart=always\nRestartSec=2\n", "WantedBy=default.target"} {
		if !strings.Contains(unit, must) {
			t.Fatalf("unit lacks %q:\n%s", must, unit)
		}
	}
	for _, call := range []string{"systemctl --user daemon-reload", "systemctl --user enable " + unitName(), "systemctl --user restart " + unitName(), "loginctl enable-linger"} {
		if !slices.Contains(f.calls, call) {
			t.Fatalf("missing call %q in %q", call, f.calls)
		}
	}
	mark := "# >>> " + buildinfo.Name + " >>>\n"
	wantRC := "alias l='ls'\n\n" + mark +
		"export SSH_AUTH_SOCK=\"$HOME/.ssh/agent.sock\"\n" +
		localBinPath + "\n" +
		nodeOptionsExport + "\n" +
		"sshb() { " + buildinfo.Name + " connect \"$@\"; }\n" +
		"# <<< " + buildinfo.Name + " <<<\n"
	if got := w.readFile(w.homeFile(".bashrc")); got != wantRC {
		t.Fatalf(".bashrc:\n%s\nwant:\n%s", got, wantRC)
	}
	if got := w.readFile(w.homeFile(".profile")); !strings.Contains(got, "SSH_AUTH_SOCK") || strings.Contains(got, "sshb") {
		t.Fatalf(".profile:\n%s", got)
	}
	for _, cfg := range []string{w.sshConfig(), filepath.Join(w.plat.WinHome, ".ssh", "config")} {
		if !strings.Contains(w.readFile(cfg), "Include ~/.ssh/") {
			t.Fatalf("no Include in %s", cfg)
		}
	}
	if out := w.out.String(); !strings.Contains(out, "2 llave(s)") || strings.Contains(out, "ERROR") {
		t.Fatalf("output:\n%s", out)
	}
}

func TestSetupTwiceChangesNothing(t *testing.T) {
	w, f := setupWorld(t)
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	files := []string{w.homeFile(".bashrc"), w.homeFile(".profile"), w.unitPath(), w.sshConfig()}
	before := map[string]string{}
	for _, p := range files {
		before[p] = w.readFile(p)
	}
	f.calls = nil
	w.now = w.now.AddDate(0, 0, 1)
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("second run: exit %d:\n%s", code, w.out.String())
	}
	for _, p := range files {
		if w.readFile(p) != before[p] {
			t.Errorf("%s changed", p)
		}
		if m, _ := filepath.Glob(p + ".bak-*"); len(m) != 0 {
			t.Errorf("backups of an unchanged file: %v", m)
		}
	}
	if f.ran("systemctl --user restart") != 0 || f.ran("systemctl --user start "+unitName()) != 1 {
		t.Fatalf("an unchanged service must not restart: %q", f.calls)
	}
}

const legacyRC = `alias l='ls'

# >>> bitwarden-cli >>>
export NODE_OPTIONS="x"
# <<< bitwarden-cli <<<

# >>> bitwarden-ssh-agent >>>
export SSH_AUTH_SOCK="$HOME/.ssh/agent.sock"
# <<< bitwarden-ssh-agent <<<

# >>> ssh-helpers >>>
sshb() { :; }
# <<< ssh-helpers <<<

export KEEP=1
`

func legacyWorld(t *testing.T) (*world, *fakeSystem) {
	t.Helper()
	w, f := setupWorld(t)
	f.legacyEnabled = true
	writeFile(t, userUnitPath(w.home, legacyUnit), "[Service]\n")
	writeFile(t, w.homeFile(".bashrc"), legacyRC)
	writeFile(t, w.homeFile(".profile"), "# >>> bitwarden-ssh-agent-env >>>\nexport SSH_AUTH_SOCK=x\n# <<< bitwarden-ssh-agent-env <<<\n")
	return w, f
}

func TestSetupLeavesTheOldVersionWithoutConsent(t *testing.T) {
	for _, tt := range []struct {
		name        string
		interactive bool
	}{{"no terminal", false}, {"answered no", true}} {
		t.Run(tt.name, func(t *testing.T) {
			w, f := legacyWorld(t)
			w.prompt.interactive = tt.interactive
			w.prompt.yes = true // --yes must not answer a destructive question
			if code := w.run("setup"); code != ui.ExitError {
				t.Fatalf("exit %d:\n%s", code, w.out.String())
			}
			if w.readFile(w.homeFile(".bashrc")) != legacyRC || f.ran("systemctl --user disable") != 0 {
				t.Fatal("the old version was touched without consent")
			}
			if _, err := os.Stat(w.unitPath()); err == nil {
				t.Fatal("the new service was installed next to the old one")
			}
			if !strings.Contains(w.out.String(), "--replace-legacy") || !strings.Contains(w.out.String(), "bitwarden-ssh-agent.service") {
				t.Fatalf("output:\n%s", w.out.String())
			}
		})
	}
}

func TestSetupReplacesTheOldVersion(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
		ask  bool
	}{{"flag", []string{"setup", "--replace-legacy"}, false}, {"confirmed", []string{"setup"}, true}} {
		t.Run(tt.name, func(t *testing.T) {
			w, f := legacyWorld(t)
			w.prompt.interactive, w.prompt.confirm = tt.ask, tt.ask
			if code := w.run(tt.args...); code != ui.ExitOK {
				t.Fatalf("exit %d:\n%s\n%s", code, w.out.String(), w.errOut.String())
			}
			rc := w.readFile(w.homeFile(".bashrc"))
			if strings.Contains(rc, "bitwarden") || strings.Contains(rc, "ssh-helpers") || !strings.HasPrefix(rc, "alias l='ls'\n\nexport KEEP=1\n") {
				t.Fatalf(".bashrc:\n%s", rc)
			}
			if p := w.readFile(w.homeFile(".profile")); strings.Contains(p, "bitwarden") {
				t.Fatalf(".profile:\n%s", p)
			}
			if f.ran("systemctl --user disable --now "+legacyUnit) != 1 {
				t.Fatalf("calls: %q", f.calls)
			}
			if _, err := os.Stat(userUnitPath(w.home, legacyUnit)); err != nil {
				t.Fatal("the old unit file must stay, to go back")
			}
			if m, _ := filepath.Glob(w.homeFile(".bashrc") + ".bak-*"); len(m) == 0 {
				t.Fatal("no backup of .bashrc")
			}
			// Done once: a second run does not ask again.
			w.prompt.confirm = false
			if code := w.run("setup"); code != ui.ExitOK {
				t.Fatalf("second run: exit %d:\n%s", code, w.out.String())
			}
		})
	}
}

func TestSetupStopsAtTheWindowsAgentService(t *testing.T) {
	w, f := legacyWorld(t)
	f.agentService = "START_TYPE : 2  AUTO_START"
	if code := w.run("setup", "--replace-legacy"); code != ui.ExitError {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(w.out.String(), "Set-Service ssh-agent -StartupType Disabled") {
		t.Fatalf("output:\n%s", w.out.String())
	}
	if _, err := os.Stat(w.unitPath()); err == nil || w.readFile(w.homeFile(".bashrc")) != legacyRC || f.ran("systemctl --user disable") != 0 {
		t.Fatal("the agent steps ran with the Windows service active")
	}
}

func TestSetupNeedsTheMatchingWindowsExecutable(t *testing.T) {
	tests := []struct {
		name    string
		content string // "" = no executable
		mention string
	}{
		{"missing", "", "--windows-exe"},
		{"another version", `{"version":"9.9.9","commit":"abc"}`, "9.9.9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, f := legacyWorld(t)
			if err := os.Remove(w.executable + ".exe"); err != nil {
				t.Fatal(err)
			}
			if tt.content != "" {
				writeFile(t, w.executable+".exe", tt.content)
			}
			if code := w.run("setup", "--replace-legacy"); code != ui.ExitError {
				t.Fatalf("exit %d", code)
			}
			if !strings.Contains(w.out.String(), tt.mention) {
				t.Fatalf("output lacks %q:\n%s", tt.mention, w.out.String())
			}
			if _, err := os.Stat(windowsBinary(w.plat.WinHome)); err == nil {
				t.Fatal("a wrong executable was installed")
			}
			if w.readFile(w.homeFile(".bashrc")) != legacyRC || f.ran("systemctl --user disable") != 0 {
				t.Fatal("the working old version was removed without a replacement")
			}
		})
	}
}

func TestSetupWindowsExeFlag(t *testing.T) {
	w, _ := setupWorld(t)
	if err := os.Remove(w.executable + ".exe"); err != nil {
		t.Fatal(err)
	}
	writeFile(t, w.homeFile("downloaded.exe"), thisVersion())
	if code := w.run("setup", "--windows-exe", "~/downloaded.exe"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	// Once installed, the source is no longer needed.
	if err := os.Remove(w.homeFile("downloaded.exe")); err != nil {
		t.Fatal(err)
	}
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("second run: exit %d:\n%s", code, w.out.String())
	}
}

func TestSetupWithoutSystemd(t *testing.T) {
	w, f := setupWorld(t)
	f.systemd = "offline"
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	rc := w.readFile(w.homeFile(".bashrc"))
	if !strings.Contains(rc, `bridge >/dev/null 2>&1 &)`) || !strings.Contains(w.out.String(), "/etc/wsl.conf") {
		t.Fatalf(".bashrc:\n%s\noutput:\n%s", rc, w.out.String())
	}
	if _, err := os.Stat(w.unitPath()); err == nil {
		t.Fatal("a unit was written without systemd")
	}
}

func TestSetupOnLinuxUsesTheSocketFound(t *testing.T) {
	w, f := setupWorld(t)
	w.plat.KindValue = platform.Linux
	w.env["SHELL"] = "/usr/bin/zsh"
	w.probe = func(_ context.Context, addresses []string) agent.Result {
		return agent.Result{Status: agent.HasKeys, Address: addresses[0], Keys: make([]agent.Key, 1)}
	}
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if rc := w.readFile(w.homeFile(".zshrc")); !strings.Contains(rc, `export SSH_AUTH_SOCK="$HOME/.bitwarden-ssh-agent.sock"`) {
		t.Fatalf(".zshrc:\n%s", rc)
	}
	if f.ran("sc.exe") != 0 || f.ran("systemctl") != 0 {
		t.Fatalf("Windows steps ran on Linux: %q", f.calls)
	}
}

func TestSetupOnWindows(t *testing.T) {
	w, f := setupWorld(t)
	w.plat.KindValue = platform.Windows
	f.psProfile = filepath.Join(w.home, "Documents", "profile.ps1")
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if got := w.readFile(f.psProfile); !strings.Contains(got, "function sshb { "+buildinfo.Name+" connect @args }\r\n") {
		t.Fatalf("profile:\n%q", got)
	}
	if f.ran("systemctl") != 0 {
		t.Fatalf("systemd steps ran on Windows: %q", f.calls)
	}
}

func TestSetupReportsBWAndAgentProblems(t *testing.T) {
	t.Run("bw missing", func(t *testing.T) {
		w, f := setupWorld(t)
		f.bwMissing = true
		if code := w.run("setup"); code != ui.ExitError || !strings.Contains(w.out.String(), "bitwarden.com/help/cli") {
			t.Fatalf("exit %d:\n%s", code, w.out.String())
		}
		if _, err := os.Stat(w.unitPath()); err != nil {
			t.Fatal("the agent does not need bw: the bridge must still be installed")
		}
	})
	t.Run("not logged in", func(t *testing.T) {
		w, f := setupWorld(t)
		f.bwStatus = "unauthenticated"
		w.env[buildinfo.EnvPrefix()+"BITWARDEN_SERVER"] = "https://vault.example.com"
		if code := w.run("setup"); code != ui.ExitOK || !strings.Contains(w.out.String(), "bw config server https://vault.example.com && bw login") {
			t.Fatalf("exit %d:\n%s", code, w.out.String())
		}
	})
	t.Run("Bitwarden locked", func(t *testing.T) {
		w, _ := setupWorld(t)
		w.probe = func(context.Context, []string) agent.Result { return agent.Result{Status: agent.NoKeys} }
		if code := w.run("setup"); code != ui.ExitOK || !strings.Contains(w.out.String(), "desbloquea") {
			t.Fatalf("exit %d:\n%s", code, w.out.String())
		}
	})
	t.Run("no agent", func(t *testing.T) {
		w, _ := setupWorld(t)
		var probes int
		w.probe = func(context.Context, []string) agent.Result {
			probes++
			return agent.Result{Status: agent.NoAgent, Err: errors.New("refused")}
		}
		if code := w.run("setup"); code != ui.ExitError || probes != 5 {
			t.Fatalf("exit %d after %d probes:\n%s", code, probes, w.out.String())
		}
	})
}

func TestSetupLingerAlreadyOn(t *testing.T) {
	w, f := setupWorld(t)
	f.linger = true
	if code := w.run("setup"); code != ui.ExitOK || strings.Contains(w.out.String(), "linger") || f.ran("loginctl enable-linger") != 0 {
		t.Fatalf("exit %d, calls %q:\n%s", code, f.calls, w.out.String())
	}
}

func TestSetupRestartsTheBridgeAfterAnUpdate(t *testing.T) {
	w, f := setupWorld(t)
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	// The installed executable is from another version, as after an update.
	writeFile(t, windowsBinary(w.plat.WinHome), `{"version":"0.0.1","commit":"old"}`)
	f.calls = nil
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if f.ran("systemctl --user restart "+unitName()) != 1 {
		t.Fatalf("the bridge kept running the old program: %q", f.calls)
	}
}

// bwServer publishes a Bitwarden CLI release for the system of the test.
func bwServer(t *testing.T, w *world) {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.Create("bw")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte("bw program"))
	_ = z.Close()
	arch := ""
	if runtime.GOARCH == "arm64" {
		arch = "-arm64"
	}
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zip" {
			_, _ = rw.Write(buf.Bytes())
			return
		}
		_ = json.NewEncoder(rw).Encode([]map[string]any{{"tag_name": "cli-v2026.11.1", "assets": []map[string]string{{
			"name": "bw-bit-linux" + arch + "-2026.11.1.zip", "url": s.URL + "/zip",
			"digest": fmt.Sprintf("sha256:%x", sha256.Sum256(buf.Bytes())),
		}}}})
	}))
	t.Cleanup(s.Close)
	w.bwReleases = func() update.Client { return update.Client{Repo: "o/r", API: s.URL} }
}

func TestSetupInstallsBWOnlyWithConsent(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		answer    *bool // nil = no terminal
		installed bool
	}{
		{"no terminal", []string{"setup"}, nil, false},
		{"--yes is not consent", []string{"--yes", "setup"}, nil, false},
		{"answered no", []string{"setup"}, new(bool), false},
		{"answered yes", []string{"setup"}, func() *bool { v := true; return &v }(), true},
		{"flag", []string{"setup", "--install-missing"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, f := setupWorld(t)
			f.bwMissing = true
			bwServer(t, w)
			if tt.answer != nil {
				w.prompt.interactive, w.prompt.confirm = true, *tt.answer
			}
			code := w.run(tt.args...)
			dest := w.homeFile(".local/bin/bw")
			if exists(dest) != tt.installed {
				t.Fatalf("installed = %v, want %v:\n%s", exists(dest), tt.installed, w.out.String())
			}
			if want := map[bool]int{true: ui.ExitOK, false: ui.ExitError}[tt.installed]; code != want {
				t.Fatalf("exit %d, want %d:\n%s", code, want, w.out.String())
			}
		})
	}
}

func TestSetupOffersLingerThroughSudo(t *testing.T) {
	w, f := setupWorld(t)
	f.lingerDenied = true
	w.env["USER"] = "ana"
	if code := w.run("setup"); code != ui.ExitOK || f.sudoRan || !strings.Contains(w.out.String(), "sudo loginctl enable-linger ana") {
		t.Fatalf("without consent: exit %d, sudo %v:\n%s", code, f.sudoRan, w.out.String())
	}
	w.prompt.interactive, w.prompt.confirm = true, true
	if code := w.run("setup"); code != ui.ExitOK || !f.sudoRan || f.ran("sudo loginctl enable-linger ana") != 1 {
		t.Fatalf("with consent: exit %d, calls %q:\n%s", code, f.calls, w.out.String())
	}
}

func TestSetupOffersToDisableTheWindowsAgentService(t *testing.T) {
	w, f := setupWorld(t)
	f.agentService = "START_TYPE : 2  AUTO_START"
	w.prompt.interactive, w.prompt.confirm = true, true
	if code := w.run("setup"); code != ui.ExitOK || !strings.Contains(w.out.String(), "deshabilitado") || !exists(w.unitPath()) {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
}

func TestSetupOffersToAllowThePowerShellProfile(t *testing.T) {
	windows := func(t *testing.T) (*world, *fakeSystem) {
		w, f := setupWorld(t)
		w.plat.KindValue = platform.Windows
		f.psProfile = filepath.Join(w.home, "Documents", "profile.ps1")
		f.policy = "Restricted"
		return w, f
	}
	t.Run("no consent: tells how", func(t *testing.T) {
		w, f := windows(t)
		if code := w.run("setup"); code != ui.ExitOK || f.policy != "Restricted" || !strings.Contains(w.out.String(), allowProfiles) {
			t.Fatalf("exit %d, policy %q:\n%s", code, f.policy, w.out.String())
		}
	})
	t.Run("--yes is not consent", func(t *testing.T) {
		w, f := windows(t)
		if w.run("--yes", "setup"); f.policy != "Restricted" {
			t.Fatalf("policy changed with --yes: %q", f.policy)
		}
	})
	t.Run("consent changes it", func(t *testing.T) {
		w, f := windows(t)
		w.prompt.interactive, w.prompt.confirm = true, true
		if code := w.run("setup"); code != ui.ExitOK || f.policy != "RemoteSigned" || !strings.Contains(w.out.String(), "RemoteSigned") {
			t.Fatalf("exit %d, policy %q:\n%s", code, f.policy, w.out.String())
		}
	})
	t.Run("AllSigned is only reported", func(t *testing.T) {
		w, f := windows(t)
		f.policy = "AllSigned"
		w.prompt.interactive, w.prompt.confirm = true, true
		if w.run("setup"); f.policy != "AllSigned" || !strings.Contains(w.out.String(), "AllSigned") {
			t.Fatalf("policy %q:\n%s", f.policy, w.out.String())
		}
	})
}
