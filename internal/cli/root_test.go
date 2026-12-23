package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
)

// run executes the CLI with args, an empty environment and a fake platform
// whose config folder is a temporary folder.
func run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	return runEnv(t, &platform.Static{KindValue: platform.Linux, Config: t.TempDir()}, nil, args...)
}

// runEnv executes the CLI with the given platform and environment and
// returns exit code, stdout and stderr.
func runEnv(t *testing.T, p platform.Platform, env map[string]string, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errOut)
	a.getenv = func(k string) string {
		if v, ok := env[k]; ok {
			return v
		}
		if k == "BWKEYSSH_LANG" {
			return "es" // these tests assert the Spanish texts
		}
		return ""
	}
	a.platform = func() (platform.Platform, error) { return p, nil }
	code := a.run(args)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	buildinfo.Version, buildinfo.Commit = "1.2.3", "abc1234"
	t.Cleanup(func() { buildinfo.Version, buildinfo.Commit = "dev", "none" })

	code, out, _ := run(t, "version")
	if code != ui.ExitOK {
		t.Fatalf("exit code = %d", code)
	}
	if want := buildinfo.Name + " 1.2.3 (commit abc1234)\n"; out != want {
		t.Fatalf("output = %q, want %q", out, want)
	}

	code, out, _ = run(t, "version", "--json")
	if code != ui.ExitOK {
		t.Fatalf("--json exit code = %d", code)
	}
	var got map[string]string
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if got["name"] != buildinfo.Name || got["version"] != "1.2.3" || got["commit"] != "abc1234" {
		t.Fatalf("JSON = %v", got)
	}
}

func TestUsageErrors(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantErr string
	}{
		{"unknown command", []string{"nope"}, `comando desconocido "nope"`},
		{"unknown flag", []string{"--nope"}, "opción inválida"},
		{"extra argument", []string{"version", "extra"}, "no recibe argumentos"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, _, errOut := run(t, tt.args...)
			if code != ui.ExitUsage {
				t.Fatalf("exit code = %d, want %d", code, ui.ExitUsage)
			}
			if !strings.Contains(errOut, tt.wantErr) || !strings.Contains(errOut, "Sugerencia:") {
				t.Fatalf("stderr = %q, want it to contain %q and a hint", errOut, tt.wantErr)
			}
		})
	}
}

func TestHelpIsSpanish(t *testing.T) {
	tests := []struct {
		args []string
		want []string
	}{
		{[]string{"--help"}, []string{"Uso:", "Ejemplos:", "Comandos:", "Opciones:"}},
		{[]string{"version", "-h"}, []string{"Uso:", "Ejemplos:", "Opciones globales:"}},
		{[]string{"help", "version"}, []string{"Uso:", "Ejemplos:", "Opciones globales:"}},
	}
	for _, tt := range tests {
		args := tt.args
		code, out, _ := run(t, args...)
		if code != ui.ExitOK {
			t.Fatalf("%v: exit code = %d", args, code)
		}
		for _, want := range tt.want {
			if !strings.Contains(out, want) {
				t.Errorf("%v: help lacks %q:\n%s", args, want, out)
			}
		}
		for _, english := range []string{"Usage:", "Flags:", "[flags]", "help for"} {
			if strings.Contains(out, english) {
				t.Errorf("%v: help contains English %q:\n%s", args, english, out)
			}
		}
	}
}
