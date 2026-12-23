// Package update holds what is specific to this program in updating: the public key releases are verified with and the
// download of the Bitwarden CLI. Its own releases are read by go.letkode.cl/cli-kit/update.
package update

import (
	"crypto/ed25519"
	_ "embed"
	"errors"
	"strings"

	kit "go.letkode.cl/cli-kit/update"
)

//go:embed release.pub
var releasePub string

// PublicKey is the key releases are signed with, built into the program.
func PublicKey() (ed25519.PublicKey, error) { return parseKey(releasePub) }

// parseKey tells a missing key (kit.ErrNoPublicKey) from a damaged one, which is not that error.
func parseKey(text string) (ed25519.PublicKey, error) {
	key, err := kit.ParsePublicKey(text)
	if err != nil && strings.TrimSpace(text) != "" {
		return nil, errors.New("invalid built-in release key")
	}
	return key, err
}
