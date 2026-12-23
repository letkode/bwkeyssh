package update

import (
	"crypto/ed25519"
	"encoding/base64"
	"strings"
	"testing"

	kit "go.letkode.cl/cli-kit/update"
)

// What the copies already installed check: the signature of "release <version without v>\n" + checksums.txt.
// If this changes, those copies can no longer update.
func TestSignatureFormatOfInstalledCopies(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	sums := []byte("abc123  bwkeyssh_linux_amd64\n")
	for _, version := range []string{"0.5.0", "v0.5.0"} {
		message := append([]byte("release 0.5.0\n"), sums...)

		// A release signed the way the old tool did is accepted by the shared module.
		old := []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(priv, message)) + "\n")
		if err := kit.Verify(version, sums, old, pub); err != nil {
			t.Errorf("%s: an old signature is rejected: %v", version, err)
		}

		// And a release signed by the shared module passes the check the old copies do.
		sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(kit.Sign(version, sums, priv))))
		if err != nil || !ed25519.Verify(pub, message, sig) {
			t.Errorf("%s: a new signature is rejected by the old check (%v)", version, err)
		}
	}
}
