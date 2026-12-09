package vault

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFileStore(t *testing.T) {
	t.Run("save, load and clear", func(t *testing.T) {
		store := FileStore{Dir: filepath.Join(t.TempDir(), "cache")}
		if got, err := store.Load(); got != "" || err != nil {
			t.Fatalf("empty store: %q, %v", got, err)
		}
		if err := store.Save("abc=="); err != nil {
			t.Fatal(err)
		}
		if got, err := store.Load(); got != "abc==" || err != nil {
			t.Fatalf("Load = %q, %v", got, err)
		}
		if err := store.Clear(); err != nil {
			t.Fatal(err)
		}
		if got, _ := store.Load(); got != "" {
			t.Fatalf("session survived Clear: %q", got)
		}
		if err := store.Clear(); err != nil {
			t.Fatalf("clearing twice must not fail: %v", err)
		}
	})

	t.Run("a relative folder is refused", func(t *testing.T) {
		if err := (FileStore{Dir: "relative/cache"}).Save("x"); err == nil {
			t.Fatal("expected an error")
		}
	})
}

func TestFileStorePermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permissions")
	}
	t.Run("folder 0700 and file 0600", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "cache")
		store := FileStore{Dir: dir}
		if err := store.Save("secret"); err != nil {
			t.Fatal(err)
		}
		dfi, _ := os.Stat(dir)
		ffi, _ := os.Stat(filepath.Join(dir, sessionFile))
		if dfi.Mode().Perm() != 0o700 || ffi.Mode().Perm() != 0o600 {
			t.Fatalf("folder %v, file %v; want 0700 and 0600", dfi.Mode().Perm(), ffi.Mode().Perm())
		}
		entries, _ := os.ReadDir(dir)
		if len(entries) != 1 {
			t.Fatalf("leftover files in the cache folder: %v", entries)
		}
	})

	t.Run("a loose folder is tightened", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "cache")
		if err := os.Mkdir(dir, 0o755); err != nil { //nolint:gosec // the test needs a loose folder
			t.Fatal(err)
		}
		if err := (FileStore{Dir: dir}).Save("secret"); err != nil {
			t.Fatal(err)
		}
		if fi, _ := os.Stat(dir); fi.Mode().Perm() != 0o700 {
			t.Fatalf("folder mode = %v, want 0700", fi.Mode().Perm())
		}
	})

	t.Run("a symbolic link is refused", func(t *testing.T) {
		base := t.TempDir()
		target := filepath.Join(base, "elsewhere")
		if err := os.Mkdir(target, 0o700); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(base, "cache")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		if err := (FileStore{Dir: link}).Save("secret"); err == nil {
			t.Fatal("a symlinked cache folder must be refused")
		}
		if entries, _ := os.ReadDir(target); len(entries) != 0 {
			t.Fatal("the session was written through the link")
		}
	})
}
