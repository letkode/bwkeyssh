package update

import (
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
)

//go:embed release.pub
var releasePub string

// ErrNoPublicKey means this build cannot verify releases.
var ErrNoPublicKey = errors.New("this build has no release signing key")

// PublicKey is the key releases are signed with, built into the program.
func PublicKey() (ed25519.PublicKey, error) {
	text := strings.TrimSpace(releasePub)
	if text == "" {
		return nil, ErrNoPublicKey
	}
	key, err := base64.StdEncoding.DecodeString(text)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("invalid built-in release key")
	}
	return key, nil
}

// message is what gets signed: the checksums bound to their version, so an
// old signed release cannot be passed off as a new one.
func message(version string, checksums []byte) []byte {
	return append([]byte("release "+strings.TrimPrefix(version, "v")+"\n"), checksums...)
}

// Sign returns the base64 signature of the checksums of a version.
func Sign(version string, checksums []byte, key ed25519.PrivateKey) []byte {
	sig := ed25519.Sign(key, message(version, checksums))
	return []byte(base64.StdEncoding.EncodeToString(sig) + "\n")
}

// Verify checks a signature made by Sign.
func Verify(version string, checksums, signature []byte, key ed25519.PublicKey) error {
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || !ed25519.Verify(key, message(version, checksums), sig) {
		return errors.New("the signature of the release does not match")
	}
	return nil
}
