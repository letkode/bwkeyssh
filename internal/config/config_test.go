package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sample gives, for one key, a value for each layer and what it decodes to.
type sample struct {
	file             string // TOML literal
	fileWant         any
	env, flag        string
	envWant, flgWant any
}

var samples = map[string]sample{
	"bitwarden.server":       {`"https://vault.a"`, "https://vault.a", "https://vault.b", "https://vault.c", "https://vault.b", "https://vault.c"},
	"bitwarden.item_prefix":  {`"A - "`, "A - ", "B - ", "C - ", "B - ", "C - "},
	"bitwarden.scope":        {`"org"`, "org", "all", "personal", "all", "personal"},
	"bitwarden.organization": {`"org-a"`, "org-a", "org-b", "org-c", "org-b", "org-c"},
	"bitwarden.collection":   {`"col-a"`, "col-a", "col-b", "col-c", "col-b", "col-c"},
	"keys.default_key":       {`"a"`, "a", "b", "c", "b", "c"},
	"keys.pub_dirs":          {`["/a"]`, []string{"/a"}, "/b, /b2", "/c", []string{"/b", "/b2"}, []string{"/c"}},
	"keys.import_dir":        {`"/in-a"`, "/in-a", "/in-b", "/in-c", "/in-b", "/in-c"},
	"export.format":          {`"pem"`, "pem", "ppk", "openssh", "ppk", "openssh"},
	"export.ppk_version":     {`2`, 2, "3", "2", 3, 2},
	"session.cache":          {`false`, false, "true", "false", true, false},
	"ssh.pubkey_unbound":     {`false`, false, "true", "false", true, false},
	"agent.socket":           {`"/s/a"`, "/s/a", "/s/b", "/s/c", "/s/b", "/s/c"},
	"ui.language":            {`"es"`, "es", "en", "es", "en", "es"},
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func envFrom(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestEveryKeyHasASample(t *testing.T) {
	for _, k := range AllKeys() {
		if _, ok := samples[k]; !ok {
			t.Errorf("no precedence sample for key %s", k)
		}
	}
}

func TestPrecedence(t *testing.T) {
	defaults, err := Load(Options{Getenv: envFrom(nil)})
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range AllKeys() {
		s := samples[key]
		section, name, _ := strings.Cut(key, ".")
		file := writeFile(t, "["+section+"]\n"+name+" = "+s.file+"\n")
		env := map[string]string{EnvVar(key): s.env}
		flags := []Override{{Key: key, Value: s.flag, Flag: "--test"}}
		defWant, _ := defaults.Value(key)

		layers := []struct {
			name       string
			opts       Options
			want       any
			wantSource Source
		}{
			{"defaults", Options{Path: filepath.Join(t.TempDir(), "missing.toml"), Getenv: envFrom(nil)}, defWant, SourceDefault},
			{"file over defaults", Options{Path: file, Getenv: envFrom(nil)}, s.fileWant, SourceFile},
			{"env over file", Options{Path: file, Getenv: envFrom(env)}, s.envWant, SourceEnv},
			{"flag over env", Options{Path: file, Getenv: envFrom(env), Flags: flags}, s.flgWant, SourceFlag},
		}
		for _, tt := range layers {
			t.Run(key+"/"+tt.name, func(t *testing.T) {
				l, err := Load(tt.opts)
				if err != nil {
					t.Fatal(err)
				}
				got, _ := l.Value(key)
				if !reflect.DeepEqual(got, tt.want) {
					t.Fatalf("value = %#v, want %#v", got, tt.want)
				}
				if l.Origins[key].Source != tt.wantSource {
					t.Fatalf("origin = %+v, want %s", l.Origins[key], tt.wantSource)
				}
			})
		}
	}
}

func TestMissingFileIsDefaults(t *testing.T) {
	l, err := Load(Options{Path: filepath.Join(t.TempDir(), "nope", FileName), Getenv: envFrom(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if l.FileExists || !reflect.DeepEqual(l.Config, Defaults()) {
		t.Fatalf("got %+v (exists=%v), want defaults", l.Config, l.FileExists)
	}
}

func TestFileErrors(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		wantLine int
		check    func(error) bool
	}{
		{"syntax error", "[keys]\ndefault_key = \"a\"\nimport_dir = \n", 3, isParseError},
		{"wrong type", "[export]\n\nppk_version = \"tres\"\n", 3, isParseError},
		{"unknown key", "[keys]\ndefualt_key = \"a\"\n", 0, isUnknownKey},
		{"invalid value", "[bitwarden]\nscope = \"everyone\"\n", 0, isInvalidValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(Options{Path: writeFile(t, tt.content), Getenv: envFrom(nil)})
			if err == nil || !tt.check(err) {
				t.Fatalf("err = %v (%T)", err, err)
			}
			if tt.wantLine > 0 {
				var pe *ParseError
				if !errors.As(err, &pe) || pe.Line != tt.wantLine {
					t.Fatalf("err = %v, want line %d", err, tt.wantLine)
				}
			}
		})
	}
}

func isParseError(err error) bool   { var e *ParseError; return errors.As(err, &e) }
func isUnknownKey(err error) bool   { var e *UnknownKeyError; return errors.As(err, &e) }
func isInvalidValue(err error) bool { var e *InvalidValueError; return errors.As(err, &e) }

func TestEnvAndFlagErrors(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		flags []Override
		check func(error) bool
	}{
		{"bad bool in env", map[string]string{EnvVar("session.cache"): "maybe"}, nil, isInvalidValue},
		{"bad int in env", map[string]string{EnvVar("export.ppk_version"): "x"}, nil, isInvalidValue},
		{"disallowed flag value", nil, []Override{{Key: "export.format", Value: "der", Flag: "--format"}}, isInvalidValue},
		{"unknown flag key", nil, []Override{{Key: "nope.key", Value: "x", Flag: "--x"}}, isUnknownKey},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Load(Options{Getenv: envFrom(tt.env), Flags: tt.flags})
			if err == nil || !tt.check(err) {
				t.Fatalf("err = %v (%T)", err, err)
			}
		})
	}
}

func TestNoSessionCacheEnv(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"1", false},
		{"true", false},
		{"0", true},
	}
	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			l, err := Load(Options{Getenv: envFrom(map[string]string{EnvNoSessionCache(): tt.value})})
			if err != nil {
				t.Fatal(err)
			}
			if l.Config.Session.Cache != tt.want {
				t.Fatalf("session.cache = %v, want %v", l.Config.Session.Cache, tt.want)
			}
		})
	}
}

func TestFileWithBOMAndCRLF(t *testing.T) {
	l, err := Load(Options{Path: writeFile(t, "\ufeff[keys]\r\ndefault_key = \"win\"\r\n"), Getenv: envFrom(nil)})
	if err != nil {
		t.Fatal(err)
	}
	if l.Config.Keys.DefaultKey != "win" {
		t.Fatalf("default_key = %q", l.Config.Keys.DefaultKey)
	}
}

func TestResolvePath(t *testing.T) {
	tests := []struct {
		name string
		flag string
		env  map[string]string
		want string
	}{
		{"flag wins", "/f.toml", map[string]string{EnvConfigPath(): "/e.toml"}, "/f.toml"},
		{"env", "", map[string]string{EnvConfigPath(): "/e.toml"}, "/e.toml"},
		{"default", "", nil, filepath.Join("/cfg", FileName)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ResolvePath(tt.flag, envFrom(tt.env), "/cfg"); got != tt.want {
				t.Fatalf("ResolvePath = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestUILanguageRefusesWhatIsNotALanguage(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("[ui]\nlanguage = \"fr\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Load(Options{Path: path, Getenv: func(string) string { return "" }})
	var ie *InvalidValueError
	if !errors.As(err, &ie) || ie.Key != "ui.language" {
		t.Fatalf("err = %v, want an invalid value for ui.language", err)
	}
}
