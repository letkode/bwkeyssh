package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

const profilesFile = `[bitwarden]
item_prefix = "P - "
organization = "Home"
scope = "all"

[keys]
default_key = "mine"

[profiles.acme]
server = "https://vault.acme.example"
default_key = "acme_key"

[profiles.globex]
`

func loadWith(t *testing.T, body, flag string, env map[string]string) (*Loaded, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return Load(Options{Path: path, Profile: flag, Getenv: func(k string) string { return env[k] }})
}

func TestProfileSelection(t *testing.T) {
	for name, tc := range map[string]struct {
		body, flag, env string
		want            string
	}{
		"no profile set":      {body: profilesFile, want: "personal"},
		"file default":        {body: profilesFile + "[profile]\ndefault = \"acme\"\n", want: "acme"},
		"env beats file":      {body: profilesFile + "[profile]\ndefault = \"acme\"\n", env: "globex", want: "globex"},
		"flag beats env":      {body: profilesFile, env: "globex", flag: "acme", want: "acme"},
		"explicit personal":   {body: profilesFile, env: "acme", flag: "personal", want: "personal"},
		"without any profile": {body: "", want: "personal"},
	} {
		l, err := loadWith(t, tc.body, tc.flag, map[string]string{EnvProfile(): tc.env})
		if err != nil || l.Profile != tc.want {
			t.Errorf("%s: profile %v err %v, want %q", name, l, err, tc.want)
		}
	}
}

func TestProfileReplacesVaultSettings(t *testing.T) {
	l, err := loadWith(t, profilesFile, "acme", nil)
	if err != nil {
		t.Fatal(err)
	}
	// Nothing of the personal account leaks into a company profile.
	want := Bitwarden{Server: "https://vault.acme.example", ItemPrefix: "SSH - ", Scope: "personal"}
	if l.Config.Bitwarden != want || l.Config.Keys.DefaultKey != "acme_key" {
		t.Fatalf("acme = %+v, key %q", l.Config.Bitwarden, l.Config.Keys.DefaultKey)
	}
	l, err = loadWith(t, profilesFile, "globex", nil)
	if err != nil || l.Config.Keys.DefaultKey != "mine" {
		t.Fatalf("a profile without default_key uses keys.default_key: %v %v", l, err)
	}
	l, err = loadWith(t, profilesFile, "acme", map[string]string{EnvVar("bitwarden.scope"): "org"})
	if err != nil || l.Config.Bitwarden.Scope != "org" {
		t.Fatalf("environment must still override a profile: %v %v", l, err)
	}
	if got := l.Config.ProfileNames(); !slices.Equal(got, []string{"personal", "acme", "globex"}) {
		t.Fatalf("names = %v", got)
	}
}

func TestProfileErrors(t *testing.T) {
	var unknown *UnknownProfileError
	if _, err := loadWith(t, profilesFile, "nope", nil); !errors.As(err, &unknown) || unknown.Name != "nope" {
		t.Fatalf("unknown profile: %v", err)
	}
	for _, body := range []string{
		"[profiles.personal]\n",                 // reserved: that is [bitwarden]
		"[profiles.\"Acme Corp\"]\n",            // not a safe file name
		"[profiles.acme]\nscope = \"mine\"\n",   // invalid value
		"[profiles.acme]\nserverr = \"typo\"\n", // unknown key
	} {
		if _, err := loadWith(t, body, "", nil); err == nil {
			t.Errorf("must be rejected: %q", body)
		}
	}
}

func TestSetKeyAndRemoveSectionOfProfile(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	before := "# mine\n[keys]\ndefault_key = \"a\"\n"
	if err := os.WriteFile(path, []byte(before), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := SetKey(path, "profiles.acme.server", "https://x.example", now); err != nil {
		t.Fatal(err)
	}
	l, err := Load(Options{Path: path, Profile: "acme", Getenv: func(string) string { return "" }})
	if err != nil || l.Config.Bitwarden.Server != "https://x.example" {
		t.Fatalf("set: %+v %v", l, err)
	}
	changed, err := RemoveSection(path, "profiles.acme", now)
	got, _ := os.ReadFile(path)
	if err != nil || !changed || string(got) != before {
		t.Fatalf("remove: changed %v err %v\n%q", changed, err, got)
	}
	if changed, err := RemoveSection(path, "profiles.acme", now); err != nil || changed {
		t.Fatalf("removing twice must change nothing: %v %v", changed, err)
	}
}
