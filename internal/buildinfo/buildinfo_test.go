package buildinfo

import "testing"

func TestEnvPrefix(t *testing.T) {
	if got, want := EnvPrefix(), "BWKEYSSH_"; got != want {
		t.Fatalf("EnvPrefix() = %q, want %q", got, want)
	}
}
