package agent

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

// Listen creates the bridge socket: its folder 0700 and the socket 0600. A
// socket left by an earlier run is removed; anything else at path is not.
func Listen(path string) (net.Listener, error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	if err := os.Chmod(dir, 0o700); err != nil { //nolint:gosec // 0700 is the point
		return nil, fmt.Errorf("protect %s: %w", dir, err)
	}
	switch fi, err := os.Lstat(path); {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("check %s: %w", path, err)
	case fi.Mode()&os.ModeSocket == 0:
		return nil, fmt.Errorf("%s exists and is not a socket", path)
	default:
		if err := os.Remove(path); err != nil {
			return nil, fmt.Errorf("remove the old socket: %w", err)
		}
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return nil, fmt.Errorf("listen on %s: %w", path, err)
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = l.Close()
		return nil, fmt.Errorf("protect %s: %w", path, err)
	}
	return l, nil
}

// Serve hands every connection on l to a new run of command, joined to its
// stdin and stdout, until ctx ends. It closes l and waits for the children.
// Failures of one connection are written to logw and do not stop the bridge.
func Serve(ctx context.Context, l net.Listener, command []string, logw io.Writer) error {
	stop := context.AfterFunc(ctx, func() { _ = l.Close() })
	defer stop()

	var wg sync.WaitGroup
	defer wg.Wait()
	log := &syncWriter{w: logw}
	for {
		conn, err := l.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			_ = l.Close()
			return fmt.Errorf("accept: %w", err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := join(ctx, conn, command, log); err != nil && ctx.Err() == nil {
				_, _ = fmt.Fprintf(log, "relay: %v\n", err)
			}
		}()
	}
}

func join(ctx context.Context, conn net.Conn, command []string, logw io.Writer) error {
	defer func() { _ = conn.Close() }()
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd := exec.CommandContext(ctx, command[0], command[1:]...) //nolint:gosec // the relay chosen at setup
	// A Windows program started from a Linux folder has no valid directory.
	cmd.Dir = filepath.Dir(command[0])
	cmd.Stderr = logw
	cmd.WaitDelay = 2 * time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", command[0], err)
	}
	stopClose := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stopClose()

	go func() {
		_, _ = io.Copy(stdin, conn)
		_ = stdin.Close() // the client left: the relay sees the end and exits
	}()
	_, _ = io.Copy(conn, stdout)
	_ = conn.Close()
	return cmd.Wait()
}

type syncWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}
