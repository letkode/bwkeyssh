// Command relsign signs releases.
//
//	relsign genkey            writes the public key into internal/update and
//	                          prints the private one, to pipe into a secret
//	relsign sign VERSION IN OUT   signs the checksums file IN
package main

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/letkode/bwkeyssh/internal/update"
)

const (
	keyVar  = "RELEASE_SIGNING_KEY"
	pubFile = "internal/update/release.pub"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "relsign:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "genkey":
		return genkey()
	case len(args) == 4 && args[0] == "sign":
		return sign(args[1], args[2], args[3])
	}
	return errors.New("use: relsign genkey | relsign sign VERSION IN OUT")
}

func genkey() error {
	if data, err := os.ReadFile(pubFile); err == nil && strings.TrimSpace(string(data)) != "" {
		return fmt.Errorf("%s already holds a key; empty it first to replace it", pubFile)
	}
	if info, err := os.Stdout.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
		return errors.New("pipe the output into the secret store, so the private key is never shown")
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if err := os.WriteFile(pubFile, []byte(base64.StdEncoding.EncodeToString(pub)+"\n"), 0o644); err != nil { //nolint:gosec // a public key
		return err
	}
	fmt.Print(base64.StdEncoding.EncodeToString(priv.Seed()))
	fmt.Fprintln(os.Stderr, "public key written to", pubFile)
	return nil
}

func sign(version, in, out string) error {
	seed, err := base64.StdEncoding.DecodeString(strings.TrimSpace(os.Getenv(keyVar)))
	if err != nil || len(seed) != ed25519.SeedSize {
		return fmt.Errorf("%s is missing or invalid", keyVar)
	}
	key := ed25519.NewKeyFromSeed(seed)
	// A release signed with another key than the built-in one would be
	// rejected by every installed program.
	pub, err := update.PublicKey()
	if err != nil {
		return err
	}
	if !pub.Equal(key.Public()) {
		return fmt.Errorf("%s does not match %s", keyVar, pubFile)
	}
	data, err := os.ReadFile(in) //nolint:gosec // the checksums of the release
	if err != nil {
		return err
	}
	return os.WriteFile(out, update.Sign(version, data, key), 0o644) //nolint:gosec // a signature
}
