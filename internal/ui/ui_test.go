package ui

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNoInputFailsWithFlag(t *testing.T) {
	p := NoInput{}
	q := Question{Title: "Nombre de la llave", Flag: "--key"}
	tests := []struct {
		name string
		ask  func() error
	}{
		{"text", func() error { _, err := p.Text(q); return err }},
		{"password", func() error { b, err := p.Password(q); clear(b); return err }},
		{"select", func() error { _, err := p.Select(q, []Option{{"a", "a"}}); return err }},
		{"confirm", func() error { _, err := p.Confirm(ConfirmQuestion{Question: q}); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.ask()
			if ExitCode(err) != ExitUsage {
				t.Fatalf("exit code = %d, want %d (err %v)", ExitCode(err), ExitUsage, err)
			}
			var buf bytes.Buffer
			PrintError(&buf, err)
			if !strings.Contains(buf.String(), "--key") || !strings.Contains(buf.String(), "Nombre de la llave") {
				t.Fatalf("message lacks the flag or the data name: %q", buf.String())
			}
		})
	}
}

func TestNoInputConfirm(t *testing.T) {
	tests := []struct {
		name        string
		yes         bool
		destructive bool
		want        bool
		wantFlag    string
	}{
		{"yes accepts", true, false, true, ""},
		{"no yes asks for --yes", false, false, false, "--yes"},
		{"yes never accepts destructive", true, true, false, "--force"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := ConfirmQuestion{Question: Question{Title: "¿Continuar?"}, Destructive: tt.destructive}
			if tt.destructive {
				q.Flag = "--force"
			}
			got, err := NoInput{Yes: tt.yes}.Confirm(q)
			if got != tt.want {
				t.Fatalf("Confirm = %v, want %v", got, tt.want)
			}
			if tt.wantFlag == "" {
				if err != nil {
					t.Fatalf("unexpected error %v", err)
				}
				return
			}
			var ue *UserError
			if !errors.As(err, &ue) || ue.Code != ExitUsage || !strings.Contains(ue.Hint, tt.wantFlag) {
				t.Fatalf("err = %#v, want usage error naming %s", err, tt.wantFlag)
			}
		})
	}
}

func TestNewPrompterWithoutTerminal(t *testing.T) {
	f, err := os.Create(filepath.Join(t.TempDir(), "in"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	tests := []struct {
		name    string
		noInput bool
	}{
		{"regular file is not a terminal", false},
		{"--no-input", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, ok := NewPrompter(f, f, tt.noInput, false).(NoInput); !ok {
				t.Fatal("expected the non-interactive prompter")
			}
		})
	}
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, ExitOK},
		{"plain", errors.New("x"), ExitError},
		{"user error without code", &UserError{Msg: "x"}, ExitError},
		{"locked", &UserError{Msg: "x", Code: ExitVaultLocked}, ExitVaultLocked},
		{"wrapped usage", fmt.Errorf("ctx: %w", UsageError("", "x")), ExitUsage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExitCode(tt.err); got != tt.want {
				t.Fatalf("ExitCode = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestTerminalPasswordReadsBytesWithoutEcho(t *testing.T) {
	dir := t.TempDir()
	in, err := os.Create(filepath.Join(dir, "in"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(dir, "out"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = in.Close(); _ = out.Close() }()

	var gotFd int
	term := &terminal{in: in, out: out, readPassword: func(fd int) ([]byte, error) {
		gotFd = fd
		return []byte("s3cr3t"), nil
	}}
	secret, err := term.Password(Question{Title: "Contraseña maestra", Default: "ignored"})
	if err != nil {
		t.Fatal(err)
	}
	if string(secret) != "s3cr3t" {
		t.Fatalf("secret = %q", secret)
	}
	if gotFd != int(in.Fd()) { //nolint:gosec // test file descriptor
		t.Fatalf("read from fd %d, want stdin fd %d", gotFd, in.Fd())
	}
	written, err := os.ReadFile(out.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(written) != "Contraseña maestra: \n" {
		t.Fatalf("prompt output = %q (the secret must never be echoed)", written)
	}
}

func TestPrintError(t *testing.T) {
	err := &UserError{Msg: "no se pudo", Hint: "reintenta", Err: errors.New("technical cause")}
	var plain, verbose bytes.Buffer
	PrintError(&plain, err)
	PrintErrorVerbose(&verbose, err)
	if want := "Error: no se pudo\nSugerencia: reintenta\n"; plain.String() != want {
		t.Fatalf("PrintError = %q, want %q", plain.String(), want)
	}
	if want := "Error: no se pudo\nDetalle: technical cause\nSugerencia: reintenta\n"; verbose.String() != want {
		t.Fatalf("PrintErrorVerbose = %q, want %q", verbose.String(), want)
	}
	var other bytes.Buffer
	PrintError(&other, errors.New("plain failure"))
	if other.String() != "Error: plain failure\n" {
		t.Fatalf("plain error = %q", other.String())
	}
}
