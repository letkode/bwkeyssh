package update

import (
	"crypto/ed25519"
	"errors"
	"testing"

	kit "go.letkode.cl/cli-kit/update"
)

func TestPublicKeyIsTheBuiltInOne(t *testing.T) {
	key, err := PublicKey()
	if err != nil || len(key) != ed25519.PublicKeySize {
		t.Fatalf("key %v, err %v", key, err)
	}
}

// A key that is missing and a key that is damaged are different problems and say so.
func TestParseKeyDistinguishesMissingFromDamaged(t *testing.T) {
	if _, err := parseKey("  \n"); !errors.Is(err, kit.ErrNoPublicKey) {
		t.Errorf("empty key: %v", err)
	}
	if _, err := parseKey("not a key"); err == nil || errors.Is(err, kit.ErrNoPublicKey) {
		t.Errorf("damaged key: %v", err)
	}
}
