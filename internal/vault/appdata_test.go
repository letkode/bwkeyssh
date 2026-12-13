package vault

import (
	"slices"
	"strings"
	"testing"
)

func TestAppDataSelectsTheAccount(t *testing.T) {
	env := []string{"HOME=/h", "BITWARDENCLI_APPDATA_DIR=/theirs", "BW_SESSION=of-another-account"}

	own := (&BW{Environ: env}).baseEnv()
	if !slices.Contains(own, "BITWARDENCLI_APPDATA_DIR=/theirs") {
		t.Fatalf("without AppData the user's setting stays: %v", own)
	}

	b := &BW{Environ: env, AppData: "/profiles/acme/bw"}
	got := slices.DeleteFunc(b.baseEnv(), func(kv string) bool { return !strings.HasPrefix(kv, "BITWARDENCLI_APPDATA_DIR=") })
	if !slices.Equal(got, []string{"BITWARDENCLI_APPDATA_DIR=/profiles/acme/bw"}) {
		t.Fatalf("appdata = %v", got)
	}
	if s := b.envSession(); s != "" {
		t.Fatalf("an exported BW_SESSION belongs to the default account, got %q", s)
	}
	if s := (&BW{Environ: env}).envSession(); s != "of-another-account" {
		t.Fatalf("default account session = %q", s)
	}
}
