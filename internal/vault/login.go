package vault

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Status returns bw's state: "unauthenticated", "locked" or "unlocked".
func (b *BW) Status(ctx context.Context) (string, error) { return b.status(ctx) }

// SetServer points bw at a Bitwarden server. bw only allows it before
// logging in.
func (b *BW) SetServer(ctx context.Context, url string) error {
	out, err := b.run(ctx, nil, nil, "config", "server", url)
	clear(out)
	return err
}

// Login runs "bw login" attached to the terminal: bw asks for the e-mail,
// the password and the second factor itself. The session it returns is
// captured and cached instead of being printed.
func (b *BW) Login(ctx context.Context, stdin io.Reader, prompts io.Writer) error {
	cmd := exec.CommandContext(ctx, b.bwPath(), "login", "--raw") //nolint:gosec // the bw CLI; no secrets in arguments
	cmd.Env = slices.DeleteFunc(b.baseEnv(), func(kv string) bool { return strings.HasPrefix(kv, "BW_NOINTERACTION=") })
	var session bytes.Buffer
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, &session, prompts
	if f, ok := prompts.(*os.File); ok {
		cmd.Stderr = f
	}
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: %w", ErrNotInstalled, err)
		}
		return fmt.Errorf("bw login: %w", err)
	}
	defer clear(session.Bytes())
	if s := strings.TrimSpace(session.String()); s != "" {
		b.session = s
		if b.Store != nil {
			_ = b.Store.Save(s) // failing to cache only costs a password next time
		}
	}
	return nil
}
