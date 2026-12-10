package agent

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	sshagent "golang.org/x/crypto/ssh/agent"

	"github.com/letkode/bwkeyssh/internal/platform"
)

func TestCandidates(t *testing.T) {
	home := filepath.FromSlash("/home/ana")
	in := func(parts ...string) string { return filepath.Join(append([]string{home}, parts...)...) }
	sock := ".bitwarden-ssh-agent.sock"
	tests := []struct {
		name       string
		kind       platform.Kind
		configured string
		authSock   string
		want       []string
	}{
		{"windows", platform.Windows, "auto", "/ignored", []string{WindowsPipe}},
		{"wsl uses the bridge", platform.WSL, "auto", "/ignored", []string{in(".ssh", "agent.sock")}},
		{"linux", platform.Linux, "auto", "/run/other.sock", []string{in(sock), in("snap", "bitwarden", "current", sock), in(".var", "app", "com.bitwarden.desktop", "data", sock), "/run/other.sock"}},
		{"macos", platform.MacOS, "", "", []string{in(sock), in("Library", "Containers", "com.bitwarden.desktop", "Data", sock)}},
		{"SSH_AUTH_SOCK is not repeated", platform.MacOS, "auto", in(sock), []string{in(sock), in("Library", "Containers", "com.bitwarden.desktop", "Data", sock)}},
		{"configured wins", platform.Linux, "/my/agent.sock", "/run/other.sock", []string{"/my/agent.sock"}},
		{"configured with ~", platform.Linux, "~/a.sock", "", []string{in("a.sock")}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Candidates(tt.kind, home, tt.configured, tt.authSock); !slices.Equal(got, tt.want) {
				t.Fatalf("Candidates = %q\nwant         %q", got, tt.want)
			}
		})
	}
}

// serve runs an agent holding keys on a new Unix socket and returns its path.
// The folder name is short because socket paths are limited to ~100 bytes.
func serve(t *testing.T, comments ...string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("Unix sockets; the pipe has its own test")
	}
	dir, err := os.MkdirTemp("", "ag")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "a.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	serveOn(t, l, comments...)
	return path
}

func serveOn(t *testing.T, l net.Listener, comments ...string) {
	t.Helper()
	t.Cleanup(func() { _ = l.Close() })
	keyring := sshagent.NewKeyring()
	for _, c := range comments {
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		if err := keyring.Add(sshagent.AddedKey{PrivateKey: priv, Comment: c}); err != nil {
			t.Fatal(err)
		}
	}
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = conn.Close() }()
				_ = sshagent.ServeAgent(keyring, conn)
			}()
		}
	}()
}

func TestProbe(t *testing.T) {
	ctx := context.Background()
	full := serve(t, "SSH - uno", "SSH - dos")
	empty := serve(t)
	missing := filepath.Join(t.TempDir(), "none.sock")

	t.Run("keys", func(t *testing.T) {
		r := Probe(ctx, []string{missing, empty, full})
		if r.Status != HasKeys || r.Address != full || len(r.Keys) != 2 {
			t.Fatalf("result = %+v", r)
		}
		k := r.Keys[0]
		if k.Comment != "SSH - uno" || k.Type != "ssh-ed25519" || !strings.HasPrefix(k.Fingerprint, "SHA256:") {
			t.Fatalf("key = %+v", k)
		}
	})
	t.Run("an agent without keys", func(t *testing.T) {
		if r := Probe(ctx, []string{missing, empty}); r.Status != NoKeys || r.Address != empty || r.Err != nil {
			t.Fatalf("result = %+v", r)
		}
	})
	t.Run("nothing answers", func(t *testing.T) {
		r := Probe(ctx, []string{missing})
		if r.Status != NoAgent || r.Err == nil || !strings.Contains(r.Err.Error(), "none.sock") {
			t.Fatalf("result = %+v", r)
		}
	})
	t.Run("no candidates", func(t *testing.T) {
		if r := Probe(ctx, nil); r.Status != NoAgent || r.Err == nil {
			t.Fatalf("result = %+v", r)
		}
	})
}

func TestProbeGivesUpOnASilentAgent(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix sockets")
	}
	dir, err := os.MkdirTemp("", "ag")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	path := filepath.Join(dir, "s.sock")
	l, err := net.Listen("unix", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if r := Probe(ctx, []string{path}); r.Status != NoAgent {
		t.Fatalf("result = %+v", r)
	}
}
