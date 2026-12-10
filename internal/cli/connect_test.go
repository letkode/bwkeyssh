package cli

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/ui"
)

// connectWorld has the .pub files of two keys and a fake ssh that records
// its arguments and exits with code.
func connectWorld(t *testing.T, code int) (*world, *[][]string) {
	t.Helper()
	w := newWorld(t)
	ssh := filepath.Join(w.home, ".ssh")
	if err := os.MkdirAll(ssh, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"id_ed25519.pub", "produccion.pub", "otra.pub"} {
		if err := os.WriteFile(filepath.Join(ssh, name), []byte(fixturePub(t, "ed25519")+"\n"), 0o644); err != nil { //nolint:gosec // a public key
			t.Fatal(err)
		}
	}
	var calls [][]string
	w.sshRun = func(_ context.Context, args []string) (int, error) {
		calls = append(calls, args)
		return code, nil
	}
	return w, &calls
}

func (w *world) pub(name string) string { return filepath.Join(w.home, ".ssh", name+".pub") }

func TestConnectArguments(t *testing.T) {
	tests := []struct {
		name string
		args []string
		key  string
		rest []string
	}{
		{"default key", []string{"deploy@srv"}, "id_ed25519", []string{"deploy@srv"}},
		{"-i before the destination", []string{"-i", "produccion", "deploy@srv"}, "produccion", []string{"deploy@srv"}},
		{"-i after the destination", []string{"deploy@srv", "-i", "produccion"}, "produccion", []string{"deploy@srv"}},
		{"-i with .pub", []string{"-i", "produccion.pub", "srv"}, "produccion", []string{"srv"}},
		{"ssh options go through untouched", []string{"-i", "otra", "srv", "-p", "2222", "-L", "8080:localhost:80"}, "otra", []string{"srv", "-p", "2222", "-L", "8080:localhost:80"}},
		{"-v is ssh's", []string{"-v", "srv"}, "id_ed25519", []string{"-v", "srv"}},
		{"a remote command", []string{"srv", "uptime", "-a"}, "id_ed25519", []string{"srv", "uptime", "-a"}},
		{"-- ends the search for -i", []string{"srv", "--", "ls", "-i", "x"}, "id_ed25519", []string{"srv", "--", "ls", "-i", "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, calls := connectWorld(t, 0)
			if code := w.run(append([]string{"connect"}, tt.args...)...); code != ui.ExitOK {
				t.Fatalf("exit %d: %s", code, w.errOut.String())
			}
			if len(*calls) != 1 {
				t.Fatalf("ssh ran %d times", len(*calls))
			}
			want := append([]string{"-i", w.pub(tt.key), "-o", "IdentitiesOnly=yes"}, tt.rest...)
			if strings.Join((*calls)[0], "\x00") != strings.Join(want, "\x00") {
				t.Fatalf("ssh args = %q\nwant      %q", (*calls)[0], want)
			}
		})
	}
}

func TestConnectUsageErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{"no destination", []string{"connect"}},
		{"only -i", []string{"connect", "-i", "produccion"}},
		{"-i without a value", []string{"connect", "srv", "-i"}},
		{"-i with a path", []string{"connect", "-i", "/home/x/.ssh/produccion.pub", "srv"}},
		{"-i with a Windows path", []string{"connect", "-i", `C:\k\produccion`, "srv"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, calls := connectWorld(t, 0)
			if code := w.run(tt.args...); code != ui.ExitUsage {
				t.Fatalf("exit %d, want %d\n%s", code, ui.ExitUsage, w.errOut.String())
			}
			if len(*calls) != 0 {
				t.Fatal("ssh ran despite the usage error")
			}
		})
	}
}

func TestConnectMissingPub(t *testing.T) {
	w, calls := connectWorld(t, 0)
	if code := w.run("connect", "-i", "nope", "srv"); code != ui.ExitError {
		t.Fatalf("exit %d, want %d", code, ui.ExitError)
	}
	if !strings.Contains(w.errOut.String(), "keys pub nope") || len(*calls) != 0 {
		t.Fatalf("stderr %q, ssh ran %d times", w.errOut.String(), len(*calls))
	}
}

func TestConnectExitCodeIsSSHs(t *testing.T) {
	w, _ := connectWorld(t, 255)
	if code := w.run("connect", "srv"); code != 255 {
		t.Fatalf("exit %d, want 255", code)
	}
	if w.errOut.Len() != 0 || w.out.Len() != 0 {
		t.Fatalf("a failing ssh must not add messages:\nout %q\nerr %q", w.out.String(), w.errOut.String())
	}
}

func TestConnectNoSSH(t *testing.T) {
	w, _ := connectWorld(t, 0)
	w.sshRun = func(context.Context, []string) (int, error) { return 0, errSSHNotFound }
	if code := w.run("connect", "srv"); code != ui.ExitError || !strings.Contains(w.errOut.String(), "ssh") {
		t.Fatalf("exit %d:\n%s", code, w.errOut.String())
	}
}

func TestConnectAppliesGlobalFlags(t *testing.T) {
	w, calls := connectWorld(t, 0)
	cfg := filepath.Join(w.home, "alt.toml")
	if err := os.WriteFile(cfg, []byte("[keys]\ndefault_key = \"otra\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"connect", "--config", cfg, "srv"},
		{"connect", "--config=" + cfg, "srv"},
	} {
		*calls = nil
		if code := w.run(args...); code != ui.ExitOK {
			t.Fatalf("%v: exit %d: %s", args, code, w.errOut.String())
		}
		if got := (*calls)[0][1]; got != w.pub("otra") {
			t.Fatalf("%v: key %s, want the default of the config file", args, got)
		}
	}
	if code := w.run("connect", "--config"); code != ui.ExitUsage {
		t.Fatalf("--config without a value: exit %d, want %d", code, ui.ExitUsage)
	}
}

func TestConnectHelp(t *testing.T) {
	w, calls := connectWorld(t, 0)
	for _, args := range [][]string{{"connect", "--help"}, {"connect", "-h"}} {
		if code := w.run(args...); code != ui.ExitOK || !strings.Contains(w.out.String(), "Ejemplo") || len(*calls) != 0 {
			t.Fatalf("%v: exit %d\n%s", args, code, w.out.String())
		}
	}
}

// TestConnectRunsTheRealSSH puts a stand-in ssh in the PATH to check the real
// process plumbing: arguments, output and the exit code.
func TestConnectRunsTheRealSSH(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in ssh is a shell script")
	}
	w, _ := connectWorld(t, 0)
	w.sshRun = nil
	bin := t.TempDir()
	script := "#!/bin/sh\nfor a in \"$@\"; do echo \"arg:$a\"; done\nexit 7\n"
	if err := os.WriteFile(filepath.Join(bin, "ssh"), []byte(script), 0o755); err != nil { //nolint:gosec // a test executable
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	if code := w.run("connect", "-i", "produccion", "srv", "-p", "2222"); code != 7 {
		t.Fatalf("exit %d, want 7\n%s", code, w.errOut.String())
	}
	want := "arg:-i\narg:" + w.pub("produccion") + "\narg:-o\narg:IdentitiesOnly=yes\narg:srv\narg:-p\narg:2222\n"
	if w.out.String() != want {
		t.Fatalf("ssh saw:\n%s\nwant:\n%s", w.out.String(), want)
	}
}

func TestConnectUsesTheKeyOfAManagedHost(t *testing.T) {
	tests := []struct {
		name string
		args []string
		key  string
	}{
		{"alias", []string{"prod"}, "produccion"},
		{"user@alias", []string{"root@prod"}, "produccion"},
		{"options with values before it", []string{"-p", "2222", "-vL", "80:localhost:80", "-p22", "prod"}, "produccion"},
		{"after --", []string{"--", "prod"}, "produccion"},
		{"-i still wins", []string{"-i", "otra", "prod"}, "otra"},
		{"an option value is not the destination", []string{"-l", "prod", "elsewhere"}, "id_ed25519"},
		{"a host without IdentityFile", []string{"gw"}, "id_ed25519"},
		{"not a managed host", []string{"deploy@srv.example.com"}, "id_ed25519"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, calls := connectWorld(t, 0)
			w.run("host", "add", "prod", "prod.example.com", "--key", "produccion")
			w.run("host", "add", "gw", "gw.example.com", "--agent")
			if code := w.run(append([]string{"connect"}, tt.args...)...); code != ui.ExitOK {
				t.Fatalf("exit %d: %s", code, w.errOut.String())
			}
			if got := (*calls)[0][1]; got != w.pub(tt.key) {
				t.Fatalf("key = %s, want %s", got, w.pub(tt.key))
			}
		})
	}
}
