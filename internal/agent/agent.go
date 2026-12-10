// Package agent finds the SSH agent of each platform and asks it which keys
// it offers.
package agent

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	sshagent "golang.org/x/crypto/ssh/agent"

	"github.com/letkode/bwkeyssh/internal/platform"
)

// WindowsPipe is where the agent listens on Windows. Bitwarden takes it when
// the OpenSSH Authentication Agent service is disabled.
const WindowsPipe = `\\.\pipe\openssh-ssh-agent`

// bitwardenSocket is the file the Bitwarden desktop agent creates.
const bitwardenSocket = ".bitwarden-ssh-agent.sock"

// timeout bounds a whole probe of one address, so a stuck agent never hangs
// a command.
const timeout = 15 * time.Second

// BridgeSocket is the socket of the WSL bridge.
func BridgeSocket(home string) string { return filepath.Join(home, ".ssh", "agent.sock") }

// Candidates lists the addresses to try, best first. configured is
// agent.socket: anything but "auto" is the only candidate. Socket paths of
// Bitwarden desktop for Linux and macOS are those of
// https://bitwarden.com/help/ssh-agent/.
func Candidates(kind platform.Kind, home, configured, authSock string) []string {
	if configured != "" && configured != "auto" {
		if rest, ok := strings.CutPrefix(configured, "~/"); ok {
			configured = filepath.Join(home, rest)
		}
		return []string{configured}
	}
	var out []string
	switch kind {
	case platform.Windows:
		return []string{WindowsPipe}
	case platform.WSL:
		return []string{BridgeSocket(home)}
	case platform.MacOS:
		out = []string{
			filepath.Join(home, bitwardenSocket), // .dmg
			filepath.Join(home, "Library", "Containers", "com.bitwarden.desktop", "Data", bitwardenSocket), // App Store
		}
	case platform.Linux:
		out = []string{
			filepath.Join(home, bitwardenSocket), // deb, rpm, AppImage
			filepath.Join(home, "snap", "bitwarden", "current", bitwardenSocket),
			filepath.Join(home, ".var", "app", "com.bitwarden.desktop", "data", bitwardenSocket), // flatpak
		}
	}
	if authSock != "" && !slices.Contains(out, authSock) {
		out = append(out, authSock)
	}
	return out
}

// Status is what a probe found.
type Status int

// The possible results of a probe.
const (
	NoAgent Status = iota // nothing answers
	NoKeys                // an agent without keys: Bitwarden is locked
	HasKeys
)

func (s Status) String() string {
	return [...]string{"no-agent", "no-keys", "has-keys"}[s]
}

// Key is one identity the agent offers.
type Key struct {
	Comment     string
	Type        string
	Fingerprint string
}

// Result describes the agent found.
type Result struct {
	Status  Status
	Address string // where it answered; "" with NoAgent
	Keys    []Key
	Err     error // why nothing answered, with NoAgent
}

// Probe tries the addresses in order and returns the first agent that has
// keys, else the first that answers without them, else NoAgent.
func Probe(ctx context.Context, addresses []string) Result {
	var empty *Result
	var errs []error
	for _, addr := range addresses {
		keys, err := list(ctx, addr)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("%s: %w", addr, err))
		case len(keys) > 0:
			return Result{Status: HasKeys, Address: addr, Keys: keys}
		case empty == nil:
			empty = &Result{Status: NoKeys, Address: addr}
		}
	}
	if empty != nil {
		return *empty
	}
	if len(errs) == 0 {
		errs = append(errs, errors.New("no agent address to try"))
	}
	return Result{Status: NoAgent, Err: errors.Join(errs...)}
}

func list(ctx context.Context, addr string) ([]Key, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := Dial(ctx, addr)
	if err != nil {
		return nil, err
	}
	// Closing is what interrupts a read from an agent that never answers.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer func() {
		stop()
		_ = conn.Close()
	}()

	identities, err := sshagent.NewClient(conn).List()
	if err != nil {
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, fmt.Errorf("list keys: %w", err)
	}
	keys := make([]Key, 0, len(identities))
	for _, id := range identities {
		k := Key{Comment: id.Comment, Type: id.Format}
		if pub, err := ssh.ParsePublicKey(id.Blob); err == nil {
			k.Fingerprint = ssh.FingerprintSHA256(pub)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

func dialUnix(ctx context.Context, addr string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", addr)
}
