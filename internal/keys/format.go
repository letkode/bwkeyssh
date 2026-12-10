package keys

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"

	"golang.org/x/crypto/ssh"
)

// PEMFormatFor returns the PEM flavour exported for a key: PKCS#1 for RSA,
// SEC1 for ECDSA and PKCS#8 for Ed25519 (which has no legacy PEM).
func PEMFormatFor(key crypto.Signer) Format {
	switch key.(type) {
	case *rsa.PrivateKey:
		return PEMPKCS1
	case *ecdsa.PrivateKey:
		return PEMSEC1
	default:
		return PKCS8
	}
}

// opensshLineWidth is the base64 width ssh-keygen writes. Go's encoding/pem
// uses 64, and keys stored that way were not loaded by the Bitwarden desktop
// SSH agent.
const opensshLineWidth = 70

// encodeOpenSSH armours an OpenSSH private key block (it has no headers) the
// way ssh-keygen does.
func encodeOpenSSH(block *pem.Block) []byte {
	body := make([]byte, base64.StdEncoding.EncodedLen(len(block.Bytes)))
	defer clear(body)
	base64.StdEncoding.Encode(body, block.Bytes)

	begin, end := "-----BEGIN "+block.Type+"-----\n", "-----END "+block.Type+"-----\n"
	// Sized up front so growing never leaves copies of the key behind.
	out := make([]byte, 0, len(begin)+len(body)+len(body)/opensshLineWidth+1+len(end))
	out = append(out, begin...)
	for rest := body; len(rest) > 0; {
		n := min(opensshLineWidth, len(rest))
		out = append(append(out, rest[:n]...), '\n')
		rest = rest[n:]
	}
	return append(out, end...)
}

// Marshal serialises a private key. Use PEM to get the flavour chosen by
// PEMFormatFor and PPK to follow Options.PPKVersion. A passphrase is
// supported by OpenSSH, PKCS8 and PPK; the legacy PEM flavours refuse it.
// The returned bytes hold private material: the caller should clear() them.
func Marshal(key crypto.Signer, format Format, opts Options) ([]byte, error) {
	switch format {
	case PEM:
		return Marshal(key, PEMFormatFor(key), opts)
	case PPK:
		switch opts.PPKVersion {
		case 2:
			format = PPKv2
		case 3, 0:
			format = PPKv3
		default:
			return nil, fmt.Errorf("unsupported PPK version %d (use 2 or 3)", opts.PPKVersion)
		}
		return Marshal(key, format, opts)
	}

	switch format {
	case OpenSSH:
		var block *pem.Block
		var err error
		if len(opts.Passphrase) > 0 {
			block, err = ssh.MarshalPrivateKeyWithPassphrase(key, opts.Comment, opts.Passphrase)
		} else {
			block, err = ssh.MarshalPrivateKey(key, opts.Comment)
		}
		if err != nil {
			return nil, fmt.Errorf("marshal openssh key: %w", err)
		}
		defer clear(block.Bytes)
		return encodeOpenSSH(block), nil

	case PEMPKCS1:
		k, ok := key.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("%w: PKCS#1 holds RSA keys only", ErrUnsupported)
		}
		if len(opts.Passphrase) > 0 {
			return nil, errLegacyPEMPassphrase
		}
		der := x509.MarshalPKCS1PrivateKey(k)
		defer clear(der)
		return pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: der}), nil

	case PEMSEC1:
		k, ok := key.(*ecdsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("%w: SEC1 holds ECDSA keys only", ErrUnsupported)
		}
		if len(opts.Passphrase) > 0 {
			return nil, errLegacyPEMPassphrase
		}
		der, err := x509.MarshalECPrivateKey(k)
		if err != nil {
			return nil, fmt.Errorf("marshal SEC1 key: %w", err)
		}
		defer clear(der)
		return pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: der}), nil

	case PKCS8, PKCS8Encrypted:
		if len(opts.Passphrase) > 0 {
			return marshalPKCS8Encrypted(key, opts.Passphrase)
		}
		if format == PKCS8Encrypted {
			return nil, errors.New("encrypted PKCS#8 needs a passphrase")
		}
		der, err := x509.MarshalPKCS8PrivateKey(key)
		if err != nil {
			return nil, fmt.Errorf("marshal PKCS#8 key: %w", err)
		}
		defer clear(der)
		return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}), nil

	case PPKv2, PPKv3:
		version := 3
		if format == PPKv2 {
			version = 2
		}
		return marshalPPK(key, version, opts.Comment, opts.Passphrase)
	}
	return nil, fmt.Errorf("cannot write format %q", format)
}

var errLegacyPEMPassphrase = errors.New("legacy PEM (PKCS#1/SEC1) cannot be encrypted here: use PKCS#8, OpenSSH or PPK")
