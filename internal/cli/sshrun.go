package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
)

// errSSHNotFound means there is no ssh client in the PATH.
var errSSHNotFound = errors.New("ssh not found in PATH")

// captureSSH runs ssh feeding stdin and returns what it printed. Its own
// messages and prompts reach the user through stderr and the terminal.
func (a *app) captureSSH(ctx context.Context, args []string, stdin io.Reader) ([]byte, error) {
	if a.sshCapture != nil {
		return a.sshCapture(ctx, args, stdin)
	}
	path, err := exec.LookPath("ssh")
	if err != nil {
		return nil, errSSHNotFound
	}
	cmd := exec.CommandContext(ctx, path, args...) //nolint:gosec // the ssh client; arguments never hold secrets
	cmd.Stdin = stdin
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = a.stderr
	err = cmd.Run()
	return out.Bytes(), err
}

// runSSH runs ssh attached to the terminal, for an interactive session, and
// returns its exit code. Ctrl+C is left to ssh: this process waits for it.
func (a *app) runSSH(ctx context.Context, args []string) (int, error) {
	if a.sshRun != nil {
		return a.sshRun(ctx, args)
	}
	path, err := exec.LookPath("ssh")
	if err != nil {
		return 0, errSSHNotFound
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt)
	defer signal.Stop(signals)

	cmd := exec.CommandContext(ctx, path, args...) //nolint:gosec // the ssh client; arguments never hold secrets
	cmd.Stdin, cmd.Stdout, cmd.Stderr = a.stdin, a.stdout, a.stderr
	err = cmd.Run()
	var exit *exec.ExitError
	switch {
	case err == nil:
		return 0, nil
	case errors.As(err, &exit):
		return exit.ExitCode(), nil
	}
	return 0, fmt.Errorf("run ssh: %w", err)
}
