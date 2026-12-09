package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSetKey(t *testing.T) {
	now := time.Date(2026, 12, 9, 10, 0, 0, 0, time.UTC)
	tests := []struct {
		name        string
		initial     *string // nil = file does not exist
		key, value  string
		want        string
		wantChanged bool
		wantBackup  bool
	}{
		{
			name: "creates the file", initial: nil, key: "keys.default_key", value: "work",
			want: "[keys]\ndefault_key = \"work\"\n", wantChanged: true,
		},
		{
			name: "replaces the value and keeps the comment", key: "keys.default_key", value: "work",
			initial: ptr("# my settings\n[keys]\ndefault_key = \"id_ed25519\"   # main key\nimport_dir = \"/in\"\n"),
			want:    "# my settings\n[keys]\ndefault_key = \"work\"   # main key\nimport_dir = \"/in\"\n", wantChanged: true, wantBackup: true,
		},
		{
			name: "inserts into an existing section", key: "keys.default_key", value: "work",
			initial: ptr("[keys]\nimport_dir = \"/in\"\n\n[export]\nformat = \"pem\"\n"),
			want:    "[keys]\nimport_dir = \"/in\"\ndefault_key = \"work\"\n\n[export]\nformat = \"pem\"\n", wantChanged: true, wantBackup: true,
		},
		{
			name: "appends a missing section", key: "keys.default_key", value: "work",
			initial: ptr("[export]\nformat = \"pem\"\n"),
			want:    "[export]\nformat = \"pem\"\n\n[keys]\ndefault_key = \"work\"\n", wantChanged: true, wantBackup: true,
		},
		{
			name: "same value is a no-op", key: "keys.default_key", value: "work",
			initial: ptr("[keys]\ndefault_key = \"work\"\n"),
			want:    "[keys]\ndefault_key = \"work\"\n",
		},
		{
			name: "keeps CRLF and BOM", key: "keys.default_key", value: "work",
			initial: ptr("\ufeff[keys]\r\ndefault_key = \"old\"\r\n"),
			want:    "\ufeff[keys]\r\ndefault_key = \"work\"\r\n", wantChanged: true, wantBackup: true,
		},
		{
			name: "does not touch the same key in another section", key: "keys.default_key", value: "work",
			initial: ptr("[other]\ndefault_key = \"x\"\n[keys]\nimport_dir = \"\"\n"),
			want:    "[other]\ndefault_key = \"x\"\n[keys]\nimport_dir = \"\"\ndefault_key = \"work\"\n", wantChanged: true, wantBackup: true,
		},
		{
			name: "escapes the value", key: "keys.default_key", value: `a"b\c`,
			initial: nil,
			want:    "[keys]\ndefault_key = \"a\\\"b\\\\c\"\n", wantChanged: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "sub", FileName)
			if tt.initial != nil {
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(*tt.initial), 0o640); err != nil { //nolint:gosec // checks the mode is preserved
					t.Fatal(err)
				}
			}
			changed, err := SetKey(path, tt.key, tt.value, now)
			if err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(path)
			if string(got) != tt.want || changed != tt.wantChanged {
				t.Fatalf("changed=%v content:\n%q\nwant changed=%v:\n%q", changed, got, tt.wantChanged, tt.want)
			}
			backups, _ := filepath.Glob(path + ".bak-*")
			if (len(backups) == 1) != tt.wantBackup || len(backups) > 1 {
				t.Fatalf("backups = %v, want backup=%v", backups, tt.wantBackup)
			}
			if tt.wantBackup {
				if b, _ := os.ReadFile(backups[0]); string(b) != *tt.initial {
					t.Fatalf("backup content = %q, want the original", b)
				}
			}
			// The edit must produce a file the loader reads back.
			if strings.Contains(tt.want, "[other]") {
				return // a section the loader rejects on purpose
			}
			if l, err := Load(Options{Path: path, Getenv: func(string) string { return "" }}); err != nil {
				t.Fatalf("result does not load: %v", err)
			} else if tt.key == "keys.default_key" && !strings.Contains(tt.value, `"`) && l.Config.Keys.DefaultKey != tt.value {
				t.Fatalf("default_key = %q after SetKey, want %q", l.Config.Keys.DefaultKey, tt.value)
			}
		})
	}
	t.Run("keeps the file mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), FileName)
		if err := os.WriteFile(path, []byte("[keys]\ndefault_key = \"a\"\n"), 0o640); err != nil { //nolint:gosec // checks the mode is preserved
			t.Fatal(err)
		}
		if _, err := SetKey(path, "keys.default_key", "b", now); err != nil {
			t.Fatal(err)
		}
		if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o640 && os.PathSeparator == '/' {
			t.Fatalf("mode = %v, want 0640", fi.Mode().Perm())
		}
	})
	t.Run("rejects a malformed key", func(t *testing.T) {
		if _, err := SetKey(filepath.Join(t.TempDir(), FileName), "nokey", "x", now); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func ptr(s string) *string { return &s }
