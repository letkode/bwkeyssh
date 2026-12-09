package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func TestConfigPath(t *testing.T) {
	dir := t.TempDir()
	p := &platform.Static{KindValue: platform.Linux, Config: dir}
	tests := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{"platform folder", nil, []string{"config", "path"}, filepath.Join(dir, config.FileName)},
		{"environment", map[string]string{config.EnvConfigPath(): "/e/c.toml"}, []string{"config", "path"}, "/e/c.toml"},
		{"--config wins", map[string]string{config.EnvConfigPath(): "/e/c.toml"}, []string{"--config", "/f/c.toml", "config", "path"}, "/f/c.toml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, out, errOut := runEnv(t, p, tt.env, tt.args...)
			if code != ui.ExitOK || strings.TrimSpace(out) != tt.want {
				t.Fatalf("code=%d out=%q err=%q, want %q", code, out, errOut, tt.want)
			}
		})
	}
}

func TestConfigShow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, config.FileName)
	if err := os.WriteFile(path, []byte("[keys]\ndefault_key = \"trabajo\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p := &platform.Static{KindValue: platform.Linux, Config: dir}
	env := map[string]string{config.EnvVar("bitwarden.scope"): "org"}

	code, out, errOut := runEnv(t, p, env, "config", "show")
	if code != ui.ExitOK {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	for _, want := range []string{
		"Archivo: " + path,
		`keys.default_key`, `"trabajo"`, "archivo " + path,
		`"org"`, "variable " + config.EnvVar("bitwarden.scope"),
		`export.format`, `"openssh"`, "por defecto",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}

	code, out, errOut = runEnv(t, p, env, "config", "show", "--json")
	if code != ui.ExitOK {
		t.Fatalf("--json code=%d err=%q", code, errOut)
	}
	var got struct {
		Path   string `json:"path"`
		Exists bool   `json:"exists"`
		Values []struct {
			Key    string `json:"key"`
			Value  any    `json:"value"`
			Source string `json:"source"`
		} `json:"values"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if got.Path != path || !got.Exists || len(got.Values) != len(config.AllKeys()) {
		t.Fatalf("unexpected JSON header: %+v", got)
	}
	sources := map[string]string{}
	for _, v := range got.Values {
		sources[v.Key] = v.Source
	}
	if sources["keys.default_key"] != "file" || sources["bitwarden.scope"] != "env" || sources["export.format"] != "default" {
		t.Fatalf("sources = %v", sources)
	}
}

func TestConfigShowErrors(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		env      map[string]string
		wantCode int
		want     string
	}{
		{"invalid TOML names the line", "[keys]\n\ndefault_key = \n", nil, ui.ExitError, "línea 3"},
		{"bad env value", "", map[string]string{config.EnvVar("export.format"): "der"}, ui.ExitError, "valores permitidos: openssh, pem, ppk"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != "" {
				if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(tt.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			code, _, errOut := runEnv(t, &platform.Static{KindValue: platform.Linux, Config: dir}, tt.env, "config", "show")
			if code != tt.wantCode || !strings.Contains(errOut, tt.want) {
				t.Fatalf("code=%d err=%q, want %d and %q", code, errOut, tt.wantCode, tt.want)
			}
		})
	}
}
