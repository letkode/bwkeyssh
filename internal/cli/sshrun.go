package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os/exec"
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
