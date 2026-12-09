// Package keys detects, reads and writes SSH private keys in memory:
// OpenSSH, PEM (PKCS#1, SEC1, PKCS#8, encrypted PKCS#8) and PuTTY PPK v2/v3.
// Nothing here touches the disk. Buffers holding private material belong to
// the caller, who should wipe them with clear() once done.
package keys

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rsa"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// Format is a key file format.
type Format string

// Formats returned by Detect. The values are stable: the test manifest uses
// them.
const (
	OpenSSH        Format = "openssh"
	PEMPKCS1       Format = "pem-pkcs1"
	PEMSEC1        Format = "pem-sec1"
	PKCS8          Format = "pkcs8"
	PKCS8Encrypted Format = "pkcs8-encrypted"
	PPKv2          Format = "ppk-v2"
	PPKv3          Format = "ppk-v3"
	PublicOpenSSH  Format = "public-openssh"
	PublicSSH2     Format = "public-ssh2"
	Certificate    Format = "certificate"
	Unknown        Format = "unknown"
)

// Output-only formats for Marshal(): the concrete format is chosen from the
// key (PEM) or from Options.PPKVersion (PPK).
const (
	PEM Format = "pem"
	PPK Format = "ppk"
)

// Errors returned by this package.
var (
	// ErrUnknownFormat means the data is not a recognised key file.
	ErrUnknownFormat = errors.New("unknown key format")
	// ErrNotPrivateKey means the data is a valid file that holds no private key.
	ErrNotPrivateKey = errors.New("not a private key")
	// ErrPassphraseRequired means the key is encrypted and no passphrase source was given.
	ErrPassphraseRequired = errors.New("passphrase required")
	// ErrWrongPassphrase means the passphrase does not decrypt the key.
	ErrWrongPassphrase = errors.New("wrong passphrase")
	// ErrUnsupported means a valid key uses a feature this package does not handle.
	ErrUnsupported = errors.New("unsupported key")
)

// PassphraseFunc returns the passphrase of an encrypted key. It is only
// called when one is needed. Parse wipes the returned slice after use.
type PassphraseFunc func() ([]byte, error)

// Options controls Format.
type Options struct {
	// Passphrase encrypts the output when non-empty (OpenSSH, PKCS#8, PPK).
	Passphrase []byte
	// PPKVersion is 2 or 3 and applies to the PPK output format.
	PPKVersion int
	// Comment is stored in the OpenSSH and PPK output.
	Comment string
}

// normalize removes a UTF-8 BOM and turns CRLF into LF, as files edited on
// Windows arrive.
func normalize(data []byte) []byte {
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	if bytes.Contains(data, []byte("\r\n")) {
		data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
	}
	return data
}

// Detect identifies the format of a key file. It tolerates a BOM and CRLF.
// Unrecognised data yields Unknown and ErrUnknownFormat.
func Detect(data []byte) (Format, error) {
	text := bytes.TrimSpace(normalize(data))
	first, _, _ := bytes.Cut(text, []byte("\n"))
	line := strings.TrimSpace(string(first))

	switch line {
	case "-----BEGIN OPENSSH PRIVATE KEY-----":
		return OpenSSH, nil
	case "-----BEGIN RSA PRIVATE KEY-----":
		return PEMPKCS1, nil
	case "-----BEGIN EC PRIVATE KEY-----":
		return PEMSEC1, nil
	case "-----BEGIN PRIVATE KEY-----":
		return PKCS8, nil
	case "-----BEGIN ENCRYPTED PRIVATE KEY-----":
		return PKCS8Encrypted, nil
	case "---- BEGIN SSH2 PUBLIC KEY ----":
		return PublicSSH2, nil
	case "-----BEGIN CERTIFICATE-----":
		return Certificate, nil
	}
	switch {
	case strings.HasPrefix(line, "PuTTY-User-Key-File-2:"):
		return PPKv2, nil
	case strings.HasPrefix(line, "PuTTY-User-Key-File-3:"):
		return PPKv3, nil
	}
	if pub, _, _, _, err := ssh.ParseAuthorizedKey(text); err == nil {
		if _, ok := pub.(*ssh.Certificate); ok {
			return Certificate, nil
		}
		return PublicOpenSSH, nil
	}
	return Unknown, ErrUnknownFormat
}

// PublicKey returns the SSH public key of a signer.
func PublicKey(key crypto.Signer) (ssh.PublicKey, error) {
	pub, err := ssh.NewPublicKey(key.Public())
	if err != nil {
		return nil, fmt.Errorf("public key: %w", err)
	}
	return pub, nil
}

// Fingerprint returns the SHA256 fingerprint ("SHA256:...") of a public key.
func Fingerprint(pub ssh.PublicKey) string {
	return ssh.FingerprintSHA256(pub)
}

// AuthorizedKey returns the one-line OpenSSH public key, without a trailing
// newline, followed by comment when it is not empty.
func AuthorizedKey(pub ssh.PublicKey, comment string) string {
	line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pub)))
	if comment = strings.TrimSpace(comment); comment != "" {
		line += " " + comment
	}
	return line
}

// Algorithm returns "ed25519", "rsa" or "ecdsa" for a public key.
func Algorithm(pub ssh.PublicKey) string {
	switch t := pub.Type(); {
	case t == ssh.KeyAlgoED25519:
		return "ed25519"
	case t == ssh.KeyAlgoRSA:
		return "rsa"
	case strings.HasPrefix(t, "ecdsa-"):
		return "ecdsa"
	default:
		return t
	}
}

// asSigner normalises the key types returned by x/crypto and the standard
// library to the three supported value types.
func asSigner(key any) (crypto.Signer, error) {
	switch k := key.(type) {
	case *rsa.PrivateKey:
		return k, nil
	case *ecdsa.PrivateKey:
		return k, nil
	case ed25519.PrivateKey:
		return k, nil
	case *ed25519.PrivateKey:
		return *k, nil
	default:
		return nil, fmt.Errorf("%w: key type %T", ErrUnsupported, key)
	}
}
