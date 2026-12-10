package agent

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for the relay: with the variable set
// it joins its stdin and stdout to the agent socket named there.
func TestMain(m *testing.M) {
	if target := os.Getenv("AGENT_TEST_RELAY"); target != "" {
		conn, err := net.Dial("unix", target)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		if err := Relay(conn, os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func shortDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the bridge runs under WSL")
	}
	dir, err := os.MkdirTemp("", "br")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// startBridge serves a bridge whose relay is this test binary pointed at
// target, and returns its socket and a stop function.
func startBridge(t *testing.T, target string, logw *bytes.Buffer) (string, func()) {
	t.Helper()
	path := filepath.Join(shortDir(t), ".ssh", "agent.sock")
	t.Setenv("AGENT_TEST_RELAY", target)
	l, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	go func() { done <- Serve(ctx, l, []string{self}, logw) }()
	return path, func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Serve: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("the bridge did not stop")
		}
	}
}

func TestBridgeReachesTheAgentThroughTheRelay(t *testing.T) {
	target := serve(t, "SSH - uno", "SSH - dos")
	var logw bytes.Buffer
	path, stop := startBridge(t, target, &logw)

	for i := range 3 { // each connection gets its own relay
		r := Probe(context.Background(), []string{path})
		if r.Status != HasKeys || len(r.Keys) != 2 {
			t.Fatalf("probe %d = %+v\nlog: %s", i, r, logw.String())
		}
	}
	for p, want := range map[string]os.FileMode{path: 0o600, filepath.Dir(path): 0o700} {
		if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
			t.Fatalf("%s: %v %v, want mode %v", p, fi.Mode().Perm(), err, want)
		}
	}
	stop()
	if _, err := os.Stat(path); err == nil {
		t.Fatal("the socket was left behind")
	}
}

func TestBridgeSurvivesARelayThatFails(t *testing.T) {
	var logw bytes.Buffer
	path, stop := startBridge(t, filepath.Join(t.TempDir(), "no-agent.sock"), &logw)
	for range 2 {
		if r := Probe(context.Background(), []string{path}); r.Status != NoAgent {
			t.Fatalf("result = %+v", r)
		}
	}
	stop()
	if !strings.Contains(logw.String(), "relay:") {
		t.Fatalf("the failure was not logged: %q", logw.String())
	}
}

func TestListen(t *testing.T) {
	dir := shortDir(t)
	path := filepath.Join(dir, "a.sock")
	first, err := Listen(path)
	if err != nil {
		t.Fatal(err)
	}
	// Leave the socket behind, as a killed bridge would.
	first.(*net.UnixListener).SetUnlinkOnClose(false)
	_ = first.Close()
	second, err := Listen(path)
	if err != nil {
		t.Fatalf("a stale socket must be replaced: %v", err)
	}
	_ = second.Close()

	file := filepath.Join(dir, "precious")
	if err := os.WriteFile(file, []byte("data"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listen(file); err == nil {
		t.Fatal("a regular file must not be replaced")
	}
	if b, err := os.ReadFile(file); err != nil || string(b) != "data" {
		t.Fatalf("the file was touched: %q %v", b, err)
	}
}
