package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/ui"
)

// sshCall is what the fake ssh saw.
type sshCall struct {
	args  []string
	stdin string
}

// authorizeWorld has a host "srv" using key "k", and the .pub files.
func authorizeWorld(t *testing.T) (*world, *[]sshCall) {
	t.Helper()
	w := newWorld(t)
	if code := w.run("host", "add", "srv", "srv.example.com", "deploy", "2222", "--key", "k"); code != ui.ExitOK {
		t.Fatalf("host add: exit %d: %s", code, w.errOut.String())
	}
	ssh := filepath.Join(w.home, ".ssh")
	for name, pub := range map[string]string{"k.pub": fixturePub(t, "ed25519") + " k", "id_ed25519.pub": fixturePub(t, "rsa2048") + " me@laptop"} {
		if err := os.WriteFile(filepath.Join(ssh, name), []byte(pub+"\n"), 0o644); err != nil { //nolint:gosec // a public key
			t.Fatal(err)
		}
	}
	return w, &[]sshCall{}
}

func (w *world) fakeSSH(calls *[]sshCall, out string, err error) {
	w.sshCapture = func(_ context.Context, args []string, stdin io.Reader) ([]byte, error) {
		b, _ := io.ReadAll(stdin)
		*calls = append(*calls, sshCall{args: args, stdin: string(b)})
		return []byte(out), err
	}
}

func TestHostAuthorize(t *testing.T) {
	w, calls := authorizeWorld(t)
	w.fakeSSH(calls, markAdded+"\n", nil)

	if code := w.run("host", "authorize", "srv"); code != ui.ExitOK {
		t.Fatalf("exit %d: %s\n%s", code, w.errOut.String(), w.out.String())
	}
	if len(*calls) != 1 {
		t.Fatalf("ssh ran %d times, want 1", len(*calls))
	}
	c := (*calls)[0]
	wantArgs := []string{"-o", "BatchMode=yes", "-i", filepath.Join(w.home, ".ssh", "id_ed25519.pub"), "srv", "sh", "-s"}
	if strings.Join(c.args, "|") != strings.Join(wantArgs, "|") {
		t.Fatalf("args = %v\nwant %v", c.args, wantArgs)
	}
	blob := strings.Fields(fixturePub(t, "ed25519"))[1]
	for _, must := range []string{blob, "chmod 700 ~/.ssh", "chmod 600", "authorized_keys"} {
		if !strings.Contains(c.stdin, must) {
			t.Fatalf("script lacks %q:\n%s", must, c.stdin)
		}
	}
	if strings.Contains(c.stdin, "PRIVATE") {
		t.Fatal("a private key reached the script")
	}
	if !strings.Contains(w.out.String(), "AUTORIZADA") || !strings.Contains(w.out.String(), "connect srv") {
		t.Fatalf("output:\n%s", w.out.String())
	}
}

func TestHostAuthorizeAlreadyThere(t *testing.T) {
	w, calls := authorizeWorld(t)
	w.fakeSSH(calls, markExists+"\n", nil)
	if code := w.run("host", "authorize", "srv"); code != ui.ExitOK || !strings.Contains(w.out.String(), "YA AUTORIZADA") {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
}

func TestHostAuthorizeWithOptions(t *testing.T) {
	t.Run("another key", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, markAdded, nil)
		other := filepath.Join(w.home, ".ssh", "otra.pub")
		if err := os.WriteFile(other, []byte(fixturePub(t, "ed25519")+" otra\n"), 0o644); err != nil { //nolint:gosec // a public key
			t.Fatal(err)
		}
		if code := w.run("host", "authorize", "srv", "--with", "otra.pub"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if got := strings.Join((*calls)[0].args, " "); !strings.Contains(got, "-i "+other) {
			t.Fatalf("args = %s", got)
		}
	})
	t.Run("the host's own key is not passed", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, markAdded, nil)
		if code := w.run("host", "authorize", "srv", "--with", "k"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if strings.Contains(strings.Join((*calls)[0].args, " "), "-i") {
			t.Fatalf("args = %v", (*calls)[0].args)
		}
	})
	t.Run("a missing --with key is reported", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, markAdded, nil)
		if code := w.run("host", "authorize", "srv", "--with", "nope"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if !strings.Contains(w.errOut.String(), "keys pub nope") || strings.Contains(strings.Join((*calls)[0].args, " "), "-i") {
			t.Fatalf("stderr %q, args %v", w.errOut.String(), (*calls)[0].args)
		}
	})
	t.Run("a host without IdentityFile authorizes the default key", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, markAdded, nil)
		w.run("host", "add", "gw", "gw.example.com", "--agent")
		if code := w.run("host", "authorize", "gw", "--with", "k"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		rsa := strings.Fields(fixturePub(t, "rsa2048"))[1]
		if !strings.Contains((*calls)[0].stdin, rsa) {
			t.Fatalf("the default key was not the one authorized:\n%s", (*calls)[0].stdin)
		}
	})
	t.Run("with a terminal ssh may ask for a password", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.prompt.interactive = true
		w.fakeSSH(calls, markAdded, nil)
		if code := w.run("host", "authorize", "srv"); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		if strings.Contains(strings.Join((*calls)[0].args, " "), "BatchMode") {
			t.Fatalf("BatchMode with a terminal: %v", (*calls)[0].args)
		}
	})
}

func TestHostAuthorizeFailures(t *testing.T) {
	t.Run("unknown host", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, "", nil)
		if code := w.run("host", "authorize", "nope"); code != ui.ExitError || len(*calls) != 0 || !strings.Contains(w.errOut.String(), "host list") {
			t.Fatalf("exit %d, ssh calls %d\n%s", code, len(*calls), w.errOut.String())
		}
	})
	t.Run("missing .pub", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, "", nil)
		if err := os.Remove(filepath.Join(w.home, ".ssh", "k.pub")); err != nil {
			t.Fatal(err)
		}
		if code := w.run("host", "authorize", "srv"); code != ui.ExitError || len(*calls) != 0 || !strings.Contains(w.errOut.String(), "keys pub k") {
			t.Fatalf("exit %d, ssh calls %d\n%s", code, len(*calls), w.errOut.String())
		}
	})
	t.Run("ssh fails: prints the manual command", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, "", errors.New("exit status 255"))
		if code := w.run("host", "authorize", "srv"); code != ui.ExitError {
			t.Fatalf("exit %d", code)
		}
		want := "ssh-copy-id -i " + filepath.Join(w.home, ".ssh", "k.pub") + " -p 2222 deploy@srv.example.com"
		if !strings.Contains(w.errOut.String(), want) {
			t.Fatalf("the manual command is missing:\n%s\nwant %s", w.errOut.String(), want)
		}
	})
	t.Run("no ssh client", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, "", errSSHNotFound)
		if code := w.run("host", "authorize", "srv"); code != ui.ExitError || !strings.Contains(w.errOut.String(), "ssh-copy-id") {
			t.Fatalf("exit %d:\n%s", code, w.errOut.String())
		}
	})
	t.Run("no confirmation from the server", func(t *testing.T) {
		w, calls := authorizeWorld(t)
		w.fakeSSH(calls, "something else\n", nil)
		if code := w.run("host", "authorize", "srv"); code != ui.ExitError || strings.Contains(w.out.String(), "AUTORIZADA") {
			t.Fatalf("exit %d:\n%s", code, w.out.String())
		}
	})
}

// TestAuthorizeScriptOnARealShell runs the script with sh against a fake
// home: permissions, the missing final newline and idempotence.
func TestAuthorizeScriptOnARealShell(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX sh")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("no sh")
	}
	home := t.TempDir()
	run := func(line string) string {
		cmd := exec.Command(sh, "-s")
		cmd.Env = append(os.Environ(), "HOME="+home)
		cmd.Stdin = strings.NewReader(authorizeScript(line))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("sh: %v\n%s", err, out)
		}
		return string(out)
	}
	keyA := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA host-a"
	keyB := "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB host-b"
	file := filepath.Join(home, ".ssh", "authorized_keys")

	// An existing file whose last line has no newline.
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil { //nolint:gosec // a fake home, to see the mode fixed
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte("ssh-rsa EXISTING someone"), 0o644); err != nil { //nolint:gosec // a fake file, to see the mode fixed
		t.Fatal(err)
	}

	if out := run(keyA); !strings.Contains(out, markAdded) {
		t.Fatalf("first run: %q", out)
	}
	got, _ := os.ReadFile(file)
	if string(got) != "ssh-rsa EXISTING someone\n"+keyA+"\n" {
		t.Fatalf("authorized_keys:\n%q", got)
	}
	if out := run(keyA); !strings.Contains(out, markExists) {
		t.Fatalf("second run: %q", out)
	}
	// The same key under another comment is the same key.
	if out := run(strings.Replace(keyA, "host-a", "renamed", 1)); !strings.Contains(out, markExists) {
		t.Fatalf("same key, new comment: %q", out)
	}
	if out := run(keyB); !strings.Contains(out, markAdded) {
		t.Fatalf("another key: %q", out)
	}
	got, _ = os.ReadFile(file)
	if strings.Count(string(got), "\n") != 3 || strings.Contains(string(got), "renamed") {
		t.Fatalf("authorized_keys:\n%q", got)
	}
	for path, want := range map[string]os.FileMode{file: 0o600, filepath.Dir(file): 0o700} {
		if fi, _ := os.Stat(path); fi.Mode().Perm() != want {
			t.Fatalf("%s mode %v, want %v", path, fi.Mode().Perm(), want)
		}
	}
}
