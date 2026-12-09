package keys

import (
	"bytes"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" //nolint:gosec // PBKDF2-HMAC-SHA1 only to read files that already use it
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/binary"
	"encoding/pem"
	"fmt"
	"hash"
)

// Encrypted PKCS#8 (RFC 5958 / RFC 8018): PBES2 with PBKDF2 and AES-CBC, the
// scheme OpenSSL and ssh-keygen write.
var (
	oidPBES2        = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 13}
	oidPBKDF2       = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 5, 12}
	oidHMACSHA1     = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 7}
	oidHMACSHA224   = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 8}
	oidHMACSHA256   = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 9}
	oidHMACSHA384   = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 10}
	oidHMACSHA512   = asn1.ObjectIdentifier{1, 2, 840, 113549, 2, 11}
	oidAES128CBC    = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 2}
	oidAES192CBC    = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 22}
	oidAES256CBC    = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 1, 42}
	pkcs8Iterations = 600_000
	maxIterations   = 10_000_000
)

type encryptedPrivateKeyInfo struct {
	Algo pkix.AlgorithmIdentifier
	Data []byte
}

type pbes2Params struct {
	KDF pkix.AlgorithmIdentifier
	Enc pkix.AlgorithmIdentifier
}

type pbkdf2Params struct {
	Salt      []byte
	Iter      int
	KeyLength int                      `asn1:"optional"`
	PRF       pkix.AlgorithmIdentifier `asn1:"optional"`
}

func prfHash(oid asn1.ObjectIdentifier) (func() hash.Hash, bool) {
	switch {
	case oid.Equal(oidHMACSHA1):
		return sha1.New, true
	case oid.Equal(oidHMACSHA224):
		return sha256.New224, true
	case oid.Equal(oidHMACSHA256):
		return sha256.New, true
	case oid.Equal(oidHMACSHA384):
		return sha512.New384, true
	case oid.Equal(oidHMACSHA512):
		return sha512.New, true
	}
	return nil, false
}

func aesKeyLen(oid asn1.ObjectIdentifier) (int, bool) {
	switch {
	case oid.Equal(oidAES128CBC):
		return 16, true
	case oid.Equal(oidAES192CBC):
		return 24, true
	case oid.Equal(oidAES256CBC):
		return 32, true
	}
	return 0, false
}

// pbkdf2Key is PBKDF2 (RFC 8018) over a []byte password, so the caller can
// wipe it; the standard library only takes strings.
func pbkdf2Key(h func() hash.Hash, password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(h, password)
	hLen := prf.Size()
	blocks := (keyLen + hLen - 1) / hLen
	out := make([]byte, 0, blocks*hLen)
	u := make([]byte, hLen)
	var idx [4]byte
	for block := 1; block <= blocks; block++ {
		binary.BigEndian.PutUint32(idx[:], uint32(block)) //nolint:gosec // block count is tiny
		prf.Reset()
		prf.Write(salt)
		prf.Write(idx[:])
		u = prf.Sum(u[:0])
		t := bytes.Clone(u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:keyLen]
}

// parsePKCS8Encrypted decrypts an "ENCRYPTED PRIVATE KEY" PEM block.
func parsePKCS8Encrypted(block []byte, pass PassphraseFunc) (crypto.Signer, error) {
	if pass == nil {
		return nil, ErrPassphraseRequired
	}
	var info encryptedPrivateKeyInfo
	if rest, err := asn1.Unmarshal(block, &info); err != nil || len(rest) != 0 {
		return nil, fmt.Errorf("%w: encrypted PKCS#8 structure", ErrUnknownFormat)
	}
	if !info.Algo.Algorithm.Equal(oidPBES2) {
		return nil, fmt.Errorf("%w: encryption scheme %v (only PBES2 is supported)", ErrUnsupported, info.Algo.Algorithm)
	}
	var params pbes2Params
	if _, err := asn1.Unmarshal(info.Algo.Parameters.FullBytes, &params); err != nil {
		return nil, fmt.Errorf("%w: PBES2 parameters", ErrUnknownFormat)
	}
	if !params.KDF.Algorithm.Equal(oidPBKDF2) {
		return nil, fmt.Errorf("%w: key derivation %v (only PBKDF2 is supported)", ErrUnsupported, params.KDF.Algorithm)
	}
	var kdf pbkdf2Params
	if _, err := asn1.Unmarshal(params.KDF.Parameters.FullBytes, &kdf); err != nil {
		return nil, fmt.Errorf("%w: PBKDF2 parameters", ErrUnknownFormat)
	}
	if kdf.Iter < 1 || kdf.Iter > maxIterations {
		return nil, fmt.Errorf("%w: PBKDF2 iteration count %d", ErrUnsupported, kdf.Iter)
	}
	h := sha1.New //nolint:gosec // default PRF of RFC 8018 when none is given
	if len(kdf.PRF.Algorithm) > 0 {
		var ok bool
		if h, ok = prfHash(kdf.PRF.Algorithm); !ok {
			return nil, fmt.Errorf("%w: PBKDF2 PRF %v", ErrUnsupported, kdf.PRF.Algorithm)
		}
	}
	keyLen, ok := aesKeyLen(params.Enc.Algorithm)
	if !ok {
		return nil, fmt.Errorf("%w: cipher %v", ErrUnsupported, params.Enc.Algorithm)
	}
	var iv []byte
	if _, err := asn1.Unmarshal(params.Enc.Parameters.FullBytes, &iv); err != nil || len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("%w: cipher IV", ErrUnknownFormat)
	}
	if len(info.Data) == 0 || len(info.Data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("%w: encrypted data length", ErrUnknownFormat)
	}

	password, err := pass()
	if err != nil {
		return nil, fmt.Errorf("read passphrase: %w", err)
	}
	defer clear(password)

	key := pbkdf2Key(h, password, kdf.Salt, kdf.Iter, keyLen)
	defer clear(key)
	blockCipher, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("aes: %w", err)
	}
	plain := make([]byte, len(info.Data))
	defer clear(plain)
	cipher.NewCBCDecrypter(blockCipher, iv).CryptBlocks(plain, info.Data)

	plain, ok = unpad(plain)
	if !ok {
		return nil, ErrWrongPassphrase
	}
	parsed, err := x509.ParsePKCS8PrivateKey(plain)
	if err != nil {
		return nil, ErrWrongPassphrase // a wrong key decrypts to garbage
	}
	return asSigner(parsed)
}

// unpad removes PKCS#7 padding.
func unpad(b []byte) ([]byte, bool) {
	if len(b) == 0 {
		return nil, false
	}
	n := int(b[len(b)-1])
	if n == 0 || n > aes.BlockSize || n > len(b) {
		return nil, false
	}
	for _, c := range b[len(b)-n:] {
		if int(c) != n {
			return nil, false
		}
	}
	return b[:len(b)-n], true
}

// marshalPKCS8Encrypted writes the key as PBES2 (PBKDF2-HMAC-SHA256,
// AES-256-CBC) in a PEM block.
func marshalPKCS8Encrypted(key crypto.Signer, password []byte) ([]byte, error) {
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return nil, fmt.Errorf("marshal PKCS#8: %w", err)
	}
	defer clear(der)

	salt := make([]byte, 16)
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("random salt: %w", err)
	}
	if _, err := rand.Read(iv); err != nil {
		return nil, fmt.Errorf("random iv: %w", err)
	}
	derived := pbkdf2Key(sha256.New, password, salt, pkcs8Iterations, 32)
	defer clear(derived)
	blockCipher, err := aes.NewCipher(derived)
	if err != nil {
		return nil, fmt.Errorf("aes: %w", err)
	}
	padLen := aes.BlockSize - len(der)%aes.BlockSize
	padded := append(bytes.Clone(der), bytes.Repeat([]byte{byte(padLen)}, padLen)...)
	defer clear(padded)
	encrypted := make([]byte, len(padded))
	cipher.NewCBCEncrypter(blockCipher, iv).CryptBlocks(encrypted, padded)

	kdfDER, err := asn1.Marshal(pbkdf2Params{
		Salt: salt, Iter: pkcs8Iterations,
		PRF: pkix.AlgorithmIdentifier{Algorithm: oidHMACSHA256, Parameters: asn1.NullRawValue},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal PBKDF2 parameters: %w", err)
	}
	ivDER, err := asn1.Marshal(iv)
	if err != nil {
		return nil, fmt.Errorf("marshal iv: %w", err)
	}
	paramsDER, err := asn1.Marshal(pbes2Params{
		KDF: pkix.AlgorithmIdentifier{Algorithm: oidPBKDF2, Parameters: asn1.RawValue{FullBytes: kdfDER}},
		Enc: pkix.AlgorithmIdentifier{Algorithm: oidAES256CBC, Parameters: asn1.RawValue{FullBytes: ivDER}},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal PBES2 parameters: %w", err)
	}
	out, err := asn1.Marshal(encryptedPrivateKeyInfo{
		Algo: pkix.AlgorithmIdentifier{Algorithm: oidPBES2, Parameters: asn1.RawValue{FullBytes: paramsDER}},
		Data: encrypted,
	})
	if err != nil {
		return nil, fmt.Errorf("marshal encrypted PKCS#8: %w", err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: out}), nil
}
