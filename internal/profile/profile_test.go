package profile

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

var editor = Editor{Now: func() time.Time { return time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC) }}

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rc")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func backups(path string) int {
	m, _ := filepath.Glob(path + ".bak-*")
	return len(m)
}

func TestUpsert(t *testing.T) {
	const block = "# >>> tool >>>\nexport A=1\n# <<< tool <<<\n"
	tests := []struct {
		name, before, after string
		changed             bool
	}{
		{"appended after a blank line", "alias l='ls'\n", "alias l='ls'\n\n" + block, true},
		{"no second blank line", "x\n\n", "x\n\n" + block, true},
		{"no final newline", "x", "x\n\n" + block, true},
		{"replaced in place", "x\n# >>> tool >>>\nold\n# <<< tool <<<\ny\n", "x\n" + block + "y\n", true},
		{"already right", "x\n\n" + block + "y\n", "x\n\n" + block + "y\n", false},
		{"another tool's block is left alone", "# >>> other >>>\nz\n# <<< other <<<\n", "# >>> other >>>\nz\n# <<< other <<<\n\n" + block, true},
		{"CRLF", "x\r\n", "x\r\n\r\n# >>> tool >>>\r\nexport A=1\r\n# <<< tool <<<\r\n", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := write(t, tt.before)
			changed, err := editor.Upsert(path, "tool", []string{"export A=1"})
			if err != nil || changed != tt.changed {
				t.Fatalf("Upsert = %v, %v", changed, err)
			}
			if got := read(t, path); got != tt.after {
				t.Fatalf("file = %q\nwant   %q", got, tt.after)
			}
			if want := map[bool]int{true: 1, false: 0}[tt.changed]; backups(path) != want {
				t.Fatalf("backups = %d, want %d", backups(path), want)
			}
		})
	}
}

func TestUpsertNewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "rc")
	if _, err := editor.Upsert(path, "tool", []string{"a"}); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "# >>> tool >>>\na\n# <<< tool <<<\n" {
		t.Fatalf("file = %q", got)
	}
}

func TestRemove(t *testing.T) {
	path := write(t, "one\n\n# >>> tool >>>\na\n# <<< tool <<<\n\ntwo\n")
	removed, err := editor.Remove(path, "tool")
	if err != nil || !removed {
		t.Fatalf("Remove = %v, %v", removed, err)
	}
	if got := read(t, path); got != "one\n\ntwo\n" {
		t.Fatalf("file = %q", got)
	}
	if removed, err = editor.Remove(path, "tool"); err != nil || removed {
		t.Fatalf("second Remove = %v, %v", removed, err)
	}
	if removed, err = editor.Remove(filepath.Join(t.TempDir(), "none"), "tool"); err != nil || removed {
		t.Fatalf("missing file: %v, %v", removed, err)
	}
}

func TestAddThenRemoveRestoresTheFile(t *testing.T) {
	const original = "a\nb\n"
	path := write(t, original)
	if _, err := editor.Upsert(path, "tool", []string{"x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := editor.Remove(path, "tool"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != original {
		t.Fatalf("file = %q, want %q", got, original)
	}
}

func TestUnclosedBlockIsNotTouched(t *testing.T) {
	const original = "# >>> tool >>>\na\n"
	path := write(t, original)
	if _, err := editor.Upsert(path, "tool", []string{"x"}); err == nil {
		t.Fatal("want an error")
	}
	if _, err := editor.Remove(path, "tool"); err == nil {
		t.Fatal("want an error")
	}
	if read(t, path) != original {
		t.Fatal("the file was modified")
	}
}

func TestBlockAndPermissions(t *testing.T) {
	path := write(t, "# >>> tool >>>\na\nb\n# <<< tool <<<\n")
	body, ok, err := Block(path, "tool")
	if err != nil || !ok || !slices.Equal(body, []string{"a", "b"}) {
		t.Fatalf("Block = %q, %v, %v", body, ok, err)
	}
	if _, err := editor.Upsert(path, "tool", []string{"c"}); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v, want the original 0600", fi.Mode().Perm())
		}
	}
	if !strings.Contains(read(t, path), "\nc\n") {
		t.Fatal("not updated")
	}
}
