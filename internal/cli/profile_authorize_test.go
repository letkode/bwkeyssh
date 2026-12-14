package cli

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// acmeHostWorld has a host "job" of profile acme, whose key is "work".
func acmeHostWorld(t *testing.T) (*world, *[]sshCall) {
	t.Helper()
	w := newWorld(t)
	w.writeConfig(twoProfiles)
	w.addKey("1", "SSH - work", "", "SHA256:aaa", fixturePub(t, "ed25519"))
	w.run("--profile", "acme", "keys", "pub", "work")
	if code := w.run("--profile", "acme", "host", "add", "job", "job.example", "deploy"); code != ui.ExitOK {
		t.Fatalf("host add: %d %s", code, w.errOut.String())
	}
	return w, &[]sshCall{}
}

func (w *world) writePub(path, line string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(line+"\n"), 0o644); err != nil { //nolint:gosec // a public key
		w.t.Fatal(err)
	}
}

// The key that already has access to a server usually belongs to another
// account: it has to be found there.
func TestHostAuthorizeUsesKeysOfOtherProfiles(t *testing.T) {
	personal := func(w *world, key string) string { return filepath.Join(w.home, ".ssh", key+".pub") }
	authorize := func(t *testing.T, w *world, calls *[]sshCall, args ...string) string {
		t.Helper()
		w.fakeSSH(calls, markAdded, nil)
		if code := w.run(append([]string{"host", "authorize", "job"}, args...)...); code != ui.ExitOK {
			t.Fatalf("exit %d: %s", code, w.errOut.String())
		}
		return strings.Join((*calls)[0].args, " ")
	}
	t.Run("--with from the default account", func(t *testing.T) {
		w, calls := acmeHostWorld(t)
		w.writePub(personal(w, "mine"), fixturePub(t, "rsa2048"))
		if got := authorize(t, w, calls, "--with", "mine"); !strings.Contains(got, "-i "+personal(w, "mine")) {
			t.Fatalf("args = %s", got)
		}
	})
	t.Run("without --with, the default key of the default account too", func(t *testing.T) {
		w, calls := acmeHostWorld(t)
		w.writePub(personal(w, "id_ed25519"), fixturePub(t, "rsa2048"))
		if got := authorize(t, w, calls); !strings.Contains(got, "-i "+personal(w, "id_ed25519")) {
			t.Fatalf("args = %s", got)
		}
	})
	t.Run("same name in two accounts: ssh gets both", func(t *testing.T) {
		w, calls := acmeHostWorld(t)
		w.writePub(personal(w, "shared"), fixturePub(t, "rsa2048"))
		w.writePub(w.profilePub("acme", "shared"), fixturePub(t, "rsa2048"))
		got := authorize(t, w, calls, "--with", "shared")
		if !strings.Contains(got, "-i "+personal(w, "shared")) || !strings.Contains(got, "-i "+w.profilePub("acme", "shared")) {
			t.Fatalf("args = %s", got)
		}
	})
	t.Run("a failure says which account to activate", func(t *testing.T) {
		w, calls := acmeHostWorld(t)
		w.fakeSSH(calls, "", errors.New("exit status 255"))
		if code := w.run("host", "authorize", "job"); code != ui.ExitError || !strings.Contains(w.errOut.String(), "activa en la app") {
			t.Fatalf("exit %d:\n%s", code, w.errOut.String())
		}
	})
}

// Windows has no ssh-copy-id, and piping the .pub through PowerShell can
// prepend a byte order mark that makes sshd ignore the line.
func TestManualAuthorizationOnWindows(t *testing.T) {
	w := newWorld(t)
	w.plat.KindValue = platform.Windows
	if code := w.run("host", "add", "srv", "srv.example.com", "deploy", "2222", "--key", "k"); code != ui.ExitOK {
		t.Fatalf("host add: %d %s", code, w.errOut.String())
	}
	check := func(out string) {
		t.Helper()
		if strings.Contains(out, "ssh-copy-id") || !strings.Contains(out, "Get-Content") || !strings.Contains(out, "authorized_keys") {
			t.Fatalf("manual steps for Windows:\n%s", out)
		}
	}
	check(w.out.String())
	w.writePub(filepath.Join(w.home, ".ssh", "k.pub"), fixturePub(t, "ed25519"))
	w.sshCapture = func(context.Context, []string, io.Reader) ([]byte, error) { return nil, errors.New("exit status 255") }
	if code := w.run("host", "authorize", "srv"); code != ui.ExitError {
		t.Fatalf("exit %d", code)
	}
	check(w.errOut.String())
}
