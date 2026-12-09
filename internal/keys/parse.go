package keys

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// Parse reads a private key. pass is only called when the key is encrypted;
// with a nil pass an encrypted key fails with ErrPassphraseRequired, and a
// wrong passphrase fails with ErrWrongPassphrase (so the caller can ask again).
// The comment is "" when the format has none or it cannot be read without
// decrypting (encrypted OpenSSH keys).
func Parse(data []byte, pass PassphraseFunc) (crypto.Signer, string, error) {
	format, err := Detect(data)
	if err != nil {
		return nil, "", err
	}
	switch format {
	case OpenSSH, PEMPKCS1, PEMSEC1, PKCS8:
		return parsePEM(data, format, pass)
	case PKCS8Encrypted:
		block, _ := pem.Decode(normalize(data))
		if block == nil {
			return nil, "", fmt.Errorf("%w: malformed PEM", ErrUnknownFormat)
		}
		signer, err := parsePKCS8Encrypted(block.Bytes, pass)
		return signer, "", err
	case PPKv2, PPKv3:
		return parsePPK(data, pass)
	default:
		return nil, "", fmt.Errorf("%w: %s", ErrNotPrivateKey, format)
	}
}

func parsePEM(data []byte, format Format, pass PassphraseFunc) (crypto.Signer, string, error) {
	text := normalize(data)
	raw, err := ssh.ParseRawPrivateKey(text)
	var missing *ssh.PassphraseMissingError
	if errors.As(err, &missing) {
		if pass == nil {
			return nil, "", ErrPassphraseRequired
		}
		password, perr := pass()
		if perr != nil {
			return nil, "", fmt.Errorf("read passphrase: %w", perr)
		}
		defer clear(password)
		if len(password) == 0 {
			// An encrypted key never has an empty passphrase; x/crypto
			// would fail with an unfriendly "empty password" error.
			return nil, "", ErrWrongPassphrase
		}
		raw, err = ssh.ParseRawPrivateKeyWithPassphrase(text, password)
		if err != nil && (errors.Is(err, x509.IncorrectPasswordError) || strings.Contains(err.Error(), "incorrect passphrase")) {
			return nil, "", ErrWrongPassphrase
		}
	}
	if err != nil {
		return nil, "", fmt.Errorf("parse %s key: %w", format, err)
	}
	signer, err := asSigner(raw)
	if err != nil {
		return nil, "", err
	}
	comment := ""
	if format == OpenSSH {
		comment = opensshComment(text)
	}
	return signer, comment, nil
}

// OpenSSHPublicKey reads the public key stored in the clear inside an
// OpenSSH private key container, so encrypted keys can be identified without
// their passphrase. It fails for any other layout.
func OpenSSHPublicKey(data []byte) (ssh.PublicKey, error) {
	block, _ := pem.Decode(normalize(data))
	const magic = "openssh-key-v1\x00"
	if block == nil || !strings.HasPrefix(string(block.Bytes), magic) {
		return nil, ErrNotPrivateKey
	}
	r := &wireReader{b: block.Bytes[len(magic):]}
	r.string() // cipher
	r.string() // kdf name
	r.string() // kdf options
	n := r.uint32()
	blob := r.string()
	if r.err != nil || n != 1 {
		return nil, ErrNotPrivateKey
	}
	return ssh.ParsePublicKey(blob)
}

// opensshComment reads the comment of an unencrypted OpenSSH private key.
// x/crypto does not expose it. It returns "" for encrypted keys and for any
// layout it does not recognise.
func opensshComment(text []byte) string {
	block, _ := pem.Decode(text)
	if block == nil {
		return ""
	}
	const magic = "openssh-key-v1\x00"
	if !strings.HasPrefix(string(block.Bytes), magic) {
		return ""
	}
	r := &wireReader{b: block.Bytes[len(magic):]}
	cipherName := r.string()
	r.string() // kdf name
	r.string() // kdf options
	n := r.uint32()
	if r.err != nil || string(cipherName) != "none" || n != 1 {
		return ""
	}
	r.string() // public key
	priv := &wireReader{b: r.string()}
	if r.err != nil {
		return ""
	}
	priv.uint32() // check ints
	priv.uint32()
	var fields int
	switch typ := string(priv.string()); {
	case typ == ssh.KeyAlgoED25519:
		fields = 2
	case typ == ssh.KeyAlgoRSA:
		fields = 6
	case strings.HasPrefix(typ, "ecdsa-sha2-"):
		fields = 3
	default:
		return ""
	}
	for range fields {
		priv.string()
	}
	comment := priv.string()
	if priv.err != nil {
		return ""
	}
	return string(comment)
}
