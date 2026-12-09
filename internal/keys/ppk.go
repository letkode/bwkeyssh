package keys

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1" //nolint:gosec // PPK v2 uses SHA-1 for key derivation and MAC
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/ssh"
)

// PuTTY private key files (PPK), following the PuTTY documentation, appendix
// "PPK file format". v2 derives the cipher key with SHA-1 and authenticates
// with HMAC-SHA-1; v3 derives it with Argon2 and authenticates with
// HMAC-SHA-256.

const (
	ppkMacKeyPrefix = "putty-private-key-file-mac-key"
	// Argon2 cost used for new v3 files; the same as puttygen's default.
	ppkArgonMemory = 8192
	ppkArgonPasses = 13
	ppkArgonLanes  = 1
	// Bounds for files we read, so a hostile file cannot exhaust memory.
	ppkMaxArgonMemory = 1 << 20 // KiB
	ppkMaxArgonPasses = 1000
)

type ppkFile struct {
	version    int
	algo       string
	encryption string
	comment    string
	pub, priv  []byte
	kdf        string
	memory     uint32
	passes     uint32
	lanes      uint32
	salt       []byte
	mac        []byte
}

func parsePPKFile(data []byte) (*ppkFile, error) {
	bad := func(format string, args ...any) error {
		return fmt.Errorf("%w: ppk: %s", ErrUnknownFormat, fmt.Sprintf(format, args...))
	}
	lines := strings.Split(strings.TrimSpace(string(normalize(data))), "\n")
	p := &ppkFile{}
	for i := 0; i < len(lines); i++ {
		key, value, ok := strings.Cut(lines[i], ":")
		if !ok {
			return nil, bad("line %d is not a header", i+1)
		}
		value = strings.TrimSpace(value)
		switch key {
		case "PuTTY-User-Key-File-2":
			p.version, p.algo = 2, value
		case "PuTTY-User-Key-File-3":
			p.version, p.algo = 3, value
		case "Encryption":
			p.encryption = value
		case "Comment":
			p.comment = value
		case "Key-Derivation":
			p.kdf = value
		case "Argon2-Memory", "Argon2-Passes", "Argon2-Parallelism":
			n, err := strconv.ParseUint(value, 10, 32)
			if err != nil {
				return nil, bad("%s is not a number", key)
			}
			switch key {
			case "Argon2-Memory":
				p.memory = uint32(n)
			case "Argon2-Passes":
				p.passes = uint32(n)
			default:
				p.lanes = uint32(n)
			}
		case "Argon2-Salt":
			salt, err := hex.DecodeString(value)
			if err != nil {
				return nil, bad("Argon2-Salt is not hex")
			}
			p.salt = salt
		case "Private-MAC":
			mac, err := hex.DecodeString(value)
			if err != nil {
				return nil, bad("Private-MAC is not hex")
			}
			p.mac = mac
		case "Public-Lines", "Private-Lines":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || i+n >= len(lines) {
				return nil, bad("%s is invalid", key)
			}
			blob, err := base64.StdEncoding.DecodeString(strings.Join(lines[i+1:i+1+n], ""))
			if err != nil {
				return nil, bad("%s is not base64", key)
			}
			if key == "Public-Lines" {
				p.pub = blob
			} else {
				p.priv = blob
			}
			i += n
		case "Private-Hash":
			return nil, fmt.Errorf("%w: ppk v1 files are not supported", ErrUnsupported)
		}
	}
	if p.version == 0 || p.pub == nil || p.priv == nil || p.mac == nil {
		return nil, bad("missing fields")
	}
	return p, nil
}

func ppkMACData(algo, encryption, comment string, pub, priv []byte) []byte {
	var b []byte
	b = appendString(b, []byte(algo))
	b = appendString(b, []byte(encryption))
	b = appendString(b, []byte(comment))
	b = appendString(b, pub)
	return appendString(b, priv)
}

// ppkKeys derives the cipher key, IV and MAC key. password is nil for an
// unencrypted file.
func ppkKeys(version int, password []byte, kdf string, memory, passes, lanes uint32, salt []byte) (key, iv, macKey []byte, err error) {
	if version == 2 {
		if password == nil {
			sum := sha1.Sum([]byte(ppkMacKeyPrefix)) //nolint:gosec // defined by the PPK v2 format
			return nil, nil, sum[:], nil
		}
		for i := range 2 {
			h := sha1.New() //nolint:gosec // defined by the PPK v2 format
			h.Write([]byte{0, 0, 0, byte(i)})
			h.Write(password)
			key = h.Sum(key)
		}
		mac := sha1.New() //nolint:gosec // defined by the PPK v2 format
		mac.Write([]byte(ppkMacKeyPrefix))
		mac.Write(password)
		return key[:32], make([]byte, aes.BlockSize), mac.Sum(nil), nil
	}
	if password == nil {
		return nil, nil, nil, nil // v3 authenticates unencrypted files with an empty key
	}
	var derived []byte
	switch kdf {
	case "Argon2id":
		derived = argon2.IDKey(password, salt, passes, memory, uint8(lanes), 80) //nolint:gosec // lanes validated by the caller
	case "Argon2i":
		derived = argon2.Key(password, salt, passes, memory, uint8(lanes), 80) //nolint:gosec // lanes validated by the caller
	default:
		return nil, nil, nil, fmt.Errorf("%w: ppk key derivation %q", ErrUnsupported, kdf)
	}
	return derived[:32], derived[32:48], derived[48:80], nil
}

func ppkMAC(version int, macKey, data []byte) []byte {
	h := sha256.New
	if version == 2 {
		h = sha1.New //nolint:gosec // defined by the PPK v2 format
	}
	m := hmac.New(h, macKey)
	m.Write(data)
	return m.Sum(nil)
}

func parsePPK(data []byte, pass PassphraseFunc) (crypto.Signer, string, error) {
	p, err := parsePPKFile(data)
	if err != nil {
		return nil, "", err
	}
	var password []byte
	switch p.encryption {
	case "none":
	case "aes256-cbc":
		if pass == nil {
			return nil, "", ErrPassphraseRequired
		}
		if password, err = pass(); err != nil {
			return nil, "", fmt.Errorf("read passphrase: %w", err)
		}
		defer clear(password)
		if password == nil {
			password = []byte{}
		}
	default:
		return nil, "", fmt.Errorf("%w: ppk encryption %q", ErrUnsupported, p.encryption)
	}
	if p.version == 3 && password != nil {
		if p.memory == 0 || p.memory > ppkMaxArgonMemory || p.passes == 0 || p.passes > ppkMaxArgonPasses ||
			p.lanes == 0 || p.lanes > 255 || len(p.salt) == 0 {
			return nil, "", fmt.Errorf("%w: ppk Argon2 parameters", ErrUnsupported)
		}
	}
	key, iv, macKey, err := ppkKeys(p.version, password, p.kdf, p.memory, p.passes, p.lanes, p.salt)
	if err != nil {
		return nil, "", err
	}
	defer clear(key)
	defer clear(macKey)

	priv := bytes.Clone(p.priv)
	defer clear(priv)
	if password != nil {
		if len(priv)%aes.BlockSize != 0 {
			return nil, "", fmt.Errorf("%w: ppk private blob length", ErrUnknownFormat)
		}
		blockCipher, err := aes.NewCipher(key)
		if err != nil {
			return nil, "", fmt.Errorf("aes: %w", err)
		}
		cipher.NewCBCDecrypter(blockCipher, iv).CryptBlocks(priv, priv)
	}
	want := ppkMAC(p.version, macKey, ppkMACData(p.algo, p.encryption, p.comment, p.pub, priv))
	if !hmac.Equal(want, p.mac) {
		if password != nil {
			return nil, "", ErrWrongPassphrase
		}
		return nil, "", fmt.Errorf("%w: ppk MAC mismatch (corrupted file)", ErrUnknownFormat)
	}
	signer, err := ppkSigner(p.algo, p.pub, priv)
	if err != nil {
		return nil, "", err
	}
	return signer, p.comment, nil
}

// ppkSigner builds the key from the public blob and the decrypted private blob.
func ppkSigner(algo string, pubBlob, priv []byte) (crypto.Signer, error) {
	pr := &wireReader{b: pubBlob}
	if typ := pr.string(); pr.err != nil || string(typ) != algo {
		return nil, fmt.Errorf("%w: ppk public blob", ErrUnknownFormat)
	}
	sr := &wireReader{b: priv}
	switch {
	case algo == ssh.KeyAlgoED25519:
		pub := pr.string()
		seed := sr.string()
		if pr.err != nil || sr.err != nil || len(seed) != ed25519.SeedSize {
			return nil, fmt.Errorf("%w: ppk ed25519 blob", ErrUnknownFormat)
		}
		key := ed25519.NewKeyFromSeed(seed)
		if !bytes.Equal(key.Public().(ed25519.PublicKey), pub) { //nolint:forcetypeassert // always ed25519.PublicKey
			return nil, fmt.Errorf("%w: ppk public and private keys differ", ErrUnknownFormat)
		}
		return key, nil
	case algo == ssh.KeyAlgoRSA:
		e, n := pr.mpint(), pr.mpint()
		d, p, q := sr.mpint(), sr.mpint(), sr.mpint()
		if pr.err != nil || sr.err != nil || !e.IsInt64() {
			return nil, fmt.Errorf("%w: ppk rsa blob", ErrUnknownFormat)
		}
		key := &rsa.PrivateKey{
			PublicKey: rsa.PublicKey{N: n, E: int(e.Int64())},
			D:         d,
			Primes:    []*big.Int{p, q},
		}
		if err := key.Validate(); err != nil {
			return nil, fmt.Errorf("%w: ppk rsa key: %w", ErrUnknownFormat, err)
		}
		key.Precompute()
		return key, nil
	case strings.HasPrefix(algo, "ecdsa-sha2-"):
		curve, point := pr.string(), pr.string()
		d := sr.mpint()
		if pr.err != nil || sr.err != nil {
			return nil, fmt.Errorf("%w: ppk ecdsa blob", ErrUnknownFormat)
		}
		c, size, ok := curveByName(string(curve))
		if !ok {
			return nil, fmt.Errorf("%w: ppk curve %q", ErrUnsupported, curve)
		}
		key, err := ecdsa.ParseRawPrivateKey(c, d.FillBytes(make([]byte, size)))
		if err != nil {
			return nil, fmt.Errorf("%w: ppk ecdsa key: %w", ErrUnknownFormat, err)
		}
		derived, err := key.PublicKey.Bytes()
		if err != nil || !bytes.Equal(derived, point) {
			return nil, fmt.Errorf("%w: ppk public and private keys differ", ErrUnknownFormat)
		}
		return key, nil
	default:
		return nil, fmt.Errorf("%w: ppk algorithm %q", ErrUnsupported, algo)
	}
}

func curveByName(name string) (elliptic.Curve, int, bool) {
	switch name {
	case "nistp256":
		return elliptic.P256(), 32, true
	case "nistp384":
		return elliptic.P384(), 48, true
	case "nistp521":
		return elliptic.P521(), 66, true
	}
	return nil, 0, false
}

func ppkPrivateBlob(key crypto.Signer) ([]byte, error) {
	switch k := key.(type) {
	case ed25519.PrivateKey:
		return appendString(nil, k.Seed()), nil
	case *rsa.PrivateKey:
		k.Precompute()
		var b []byte
		b = appendMpint(b, k.D)
		b = appendMpint(b, k.Primes[0])
		b = appendMpint(b, k.Primes[1])
		return appendMpint(b, k.Precomputed.Qinv), nil
	case *ecdsa.PrivateKey:
		d, err := k.Bytes()
		if err != nil {
			return nil, fmt.Errorf("ecdsa private scalar: %w", err)
		}
		defer clear(d)
		return appendMpint(nil, new(big.Int).SetBytes(d)), nil
	}
	return nil, fmt.Errorf("%w: key type %T", ErrUnsupported, key)
}

func marshalPPK(key crypto.Signer, version int, comment string, password []byte) ([]byte, error) {
	if version != 2 && version != 3 {
		return nil, fmt.Errorf("unsupported PPK version %d (use 2 or 3)", version)
	}
	pub, err := PublicKey(key)
	if err != nil {
		return nil, err
	}
	priv, err := ppkPrivateBlob(key)
	if err != nil {
		return nil, err
	}
	defer clear(priv)

	encrypted := len(password) > 0
	encryption := "none"
	var salt []byte
	var pw []byte
	if encrypted {
		encryption = "aes256-cbc"
		pw = password
		if version == 3 {
			salt = make([]byte, 16)
			if _, err := rand.Read(salt); err != nil {
				return nil, fmt.Errorf("random salt: %w", err)
			}
		}
		// Pad with random bytes up to the cipher block size.
		if pad := aes.BlockSize - len(priv)%aes.BlockSize; pad != aes.BlockSize {
			filler := make([]byte, pad)
			if _, err := rand.Read(filler); err != nil {
				return nil, fmt.Errorf("random padding: %w", err)
			}
			priv = append(priv, filler...)
		}
	}
	cipherKey, iv, macKey, err := ppkKeys(version, pw, "Argon2id", ppkArgonMemory, ppkArgonPasses, ppkArgonLanes, salt)
	if err != nil {
		return nil, err
	}
	defer clear(cipherKey)
	defer clear(macKey)

	algo := pub.Type()
	pubBlob := pub.Marshal()
	mac := ppkMAC(version, macKey, ppkMACData(algo, encryption, comment, pubBlob, priv))
	stored := bytes.Clone(priv)
	defer clear(stored)
	if encrypted {
		blockCipher, err := aes.NewCipher(cipherKey)
		if err != nil {
			return nil, fmt.Errorf("aes: %w", err)
		}
		cipher.NewCBCEncrypter(blockCipher, iv).CryptBlocks(stored, stored)
	}

	var out strings.Builder
	fmt.Fprintf(&out, "PuTTY-User-Key-File-%d: %s\n", version, algo)
	fmt.Fprintf(&out, "Encryption: %s\n", encryption)
	fmt.Fprintf(&out, "Comment: %s\n", comment)
	writeBase64Lines(&out, "Public-Lines", pubBlob)
	if encrypted && version == 3 {
		fmt.Fprintf(&out, "Key-Derivation: Argon2id\nArgon2-Memory: %d\nArgon2-Passes: %d\nArgon2-Parallelism: %d\nArgon2-Salt: %s\n",
			ppkArgonMemory, ppkArgonPasses, ppkArgonLanes, hex.EncodeToString(salt))
	}
	writeBase64Lines(&out, "Private-Lines", stored)
	fmt.Fprintf(&out, "Private-MAC: %s\n", hex.EncodeToString(mac))
	return []byte(out.String()), nil
}

func writeBase64Lines(out *strings.Builder, header string, blob []byte) {
	encoded := base64.StdEncoding.EncodeToString(blob)
	n := (len(encoded) + 63) / 64
	fmt.Fprintf(out, "%s: %d\n", header, n)
	for i := 0; i < len(encoded); i += 64 {
		out.WriteString(encoded[i:min(i+64, len(encoded))])
		out.WriteByte('\n')
	}
}
