package update

import (
	"crypto/ed25519"
	"testing"
)

func TestPublicKeyIsTheBuiltInOne(t *testing.T) {
	key, err := PublicKey()
	if err != nil || len(key) != ed25519.PublicKeySize {
		t.Fatalf("key %v, err %v", key, err)
	}
}
