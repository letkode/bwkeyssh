package fileutil

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestBackup(t *testing.T) {
	now := time.Date(2026, 12, 9, 14, 30, 5, 0, time.UTC)
	dir := t.TempDir()
	path := filepath.Join(dir, "config")

	if got, err := Backup(path, now); got != "" || err != nil {
		t.Fatalf("missing file: %q, %v; want no backup and no error", got, err)
	}

	if err := os.WriteFile(path, []byte("original\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	backup, err := Backup(path, now)
	if err != nil {
		t.Fatal(err)
	}
	if want := path + ".bak-20261209-143005"; backup != want {
		t.Fatalf("backup = %q, want %q", backup, want)
	}
	if got, _ := os.ReadFile(backup); string(got) != "original\n" {
		t.Fatalf("backup content = %q", got)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(backup); fi.Mode().Perm() != 0o600 {
			t.Fatalf("backup mode = %v, want the original 0600", fi.Mode().Perm())
		}
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "out")
	for _, content := range []string{"first", "second, longer"} {
		if err := WriteAtomic(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, _ := os.ReadFile(path); string(got) != content {
			t.Fatalf("content = %q, want %q", got, content)
		}
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 1 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
	if err := WriteAtomic(filepath.Join(dir, "no-such-dir", "f"), nil, 0o600); err == nil {
		t.Fatal("expected an error for a missing folder")
	}
}
