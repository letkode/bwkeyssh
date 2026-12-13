//go:build !windows

package vault

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoginKeepsTheSessionOffTheScreen(t *testing.T) {
	dir := t.TempDir()
	bw := filepath.Join(dir, "bw")
	script := "#!/bin/sh\necho \"$@\" >>\"" + dir + "/args\"\necho \"${BW_NOINTERACTION:-asks}\" \"$BITWARDENCLI_APPDATA_DIR\" >>\"" + dir + "/env\"\n" +
		"if [ \"$1\" = login ]; then echo 'Email:' >&2; printf 'the-session'; fi\n"
	if err := os.WriteFile(bw, []byte(script), 0o700); err != nil { //nolint:gosec // a test program
		t.Fatal(err)
	}
	store := FileStore{Dir: filepath.Join(dir, "cache")}
	b := &BW{Path: bw, AppData: "/acme/bw", Store: store, Environ: []string{"PATH=/bin:/usr/bin"}}

	var screen bytes.Buffer
	if err := b.SetServer(context.Background(), "https://vault.acme.example"); err != nil {
		t.Fatal(err)
	}
	if err := b.Login(context.Background(), strings.NewReader(""), &screen); err != nil {
		t.Fatal(err)
	}
	if got := screen.String(); !strings.Contains(got, "Email:") || strings.Contains(got, "the-session") {
		t.Fatalf("screen = %q", got)
	}
	if s, _ := store.Load(); s != "the-session" {
		t.Fatalf("cached session = %q", s)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if string(args) != "config server https://vault.acme.example\nlogin --raw\n" {
		t.Fatalf("args = %q", args)
	}
	env, _ := os.ReadFile(filepath.Join(dir, "env"))
	if string(env) != "true /acme/bw\nasks /acme/bw\n" {
		t.Fatalf("only login may ask questions: %q", env)
	}
}
