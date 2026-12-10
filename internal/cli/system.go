package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/agent"
)

// runCommand runs a system program and returns its standard output, which is
// returned also when the program fails; the error then carries its stderr.
func (a *app) runCommand(ctx context.Context, name string, args ...string) ([]byte, error) {
	if a.command != nil {
		return a.command(ctx, name, args...)
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // fixed system programs; no secrets in arguments
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("%w: %s", err, strings.TrimSpace(errOut.String()))
		}
		return out.Bytes(), err
	}
	return out.Bytes(), nil
}

func (a *app) executablePath() (string, error) {
	if a.executable != nil {
		return a.executable()
	}
	return os.Executable()
}

func (a *app) probeAgent(ctx context.Context, addresses []string) agent.Result {
	if a.probe != nil {
		return a.probe(ctx, addresses)
	}
	return agent.Probe(ctx, addresses)
}

func (a *app) pause(d time.Duration) {
	if a.sleep != nil {
		a.sleep(d)
		return
	}
	time.Sleep(d)
}
