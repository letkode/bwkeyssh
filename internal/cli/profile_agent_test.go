package cli

import (
	"context"
	"strings"
	"testing"

	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func fingerprintOfPub(t *testing.T, line string) string {
	t.Helper()
	pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(line))
	if err != nil {
		t.Fatal(err)
	}
	return ssh.FingerprintSHA256(pub)
}

// offering makes the agent hold the given public keys.
func (w *world) offering(pubs ...string) {
	var keys []agent.Key
	for _, p := range pubs {
		keys = append(keys, agent.Key{Fingerprint: fingerprintOfPub(w.t, p)})
	}
	w.probe = func(context.Context, []string) agent.Result {
		return agent.Result{Status: agent.HasKeys, Keys: keys}
	}
}

func TestConnectSaysWhichAccountToActivate(t *testing.T) {
	w := newWorld(t)
	w.writeConfig(twoProfiles)
	work, other := fixturePub(t, "ed25519"), fixturePub(t, "rsa2048")
	w.addKey("1", "SSH - work", "", "SHA256:aaa", work)
	w.run("--profile", "acme", "keys", "pub", "work")
	w.run("--profile", "acme", "host", "add", "job", "job.example", "deploy")
	ran := 0
	w.sshRun = func(context.Context, []string) (int, error) { ran++; return 0, nil }

	w.offering(other)
	if code := w.run("connect", "job"); code != ui.ExitOK || ran != 1 || !strings.Contains(w.errOut.String(), "acme") || !strings.Contains(w.errOut.String(), "app de Bitwarden") {
		t.Fatalf("exit %d ran %d: %s", code, ran, w.errOut.String())
	}
	w.offering(other, work)
	if w.run("connect", "job"); w.errOut.Len() != 0 {
		t.Fatalf("nothing to say when the key is there: %s", w.errOut.String())
	}
}

func TestDoctorChecksEveryProfile(t *testing.T) {
	w, _ := healthyWorld(t)
	work := fixturePub(t, "ed25519")
	w.writeConfig(twoProfiles)
	w.addKey("1", "SSH - work", "", "SHA256:aaa", work)
	w.run("--profile", "acme", "keys", "pub", "work")
	w.run("--profile", "acme", "host", "add", "job", "job.example", "deploy")
	w.account = &fakeAccount{state: "unauthenticated"}
	w.offering(fixturePub(t, "rsa2048"), fixturePub(t, "ecdsa256"))

	_, bad := doctorFindings(t, w)
	if f := bad["profile-session"]; !strings.Contains(f.Fix, "profile login acme") {
		t.Fatalf("session: %+v", bad)
	}
	if f := bad["profile-account"]; !strings.Contains(f.Message, "acme") || !strings.Contains(f.Message, "job") {
		t.Fatalf("account: %+v", bad)
	}
}

func TestDoctorFindsAnIncludeWithoutTheProfiles(t *testing.T) {
	w, _ := healthyWorld(t)
	w.writeConfig(twoProfiles) // added after setup wrote the Include
	_, bad := doctorFindings(t, w)
	if f := bad["include"]; !strings.Contains(f.Fix, "setup") {
		t.Fatalf("include: %+v", bad)
	}
}
