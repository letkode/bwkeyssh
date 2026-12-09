package platform

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// fakeEnv builds an Env from a map of variables and a /proc/version text.
func fakeEnv(goos, procVersion string, vars map[string]string, dirs ...string) Env {
	return Env{
		GOOS:   goos,
		Getenv: func(k string) string { return vars[k] },
		ReadFile: func(name string) ([]byte, error) {
			if name == "/proc/version" && procVersion != "" {
				return []byte(procVersion), nil
			}
			return nil, fs.ErrNotExist
		},
		Stat: func(name string) (os.FileInfo, error) {
			for _, d := range dirs {
				if d == name {
					return dirInfo{}, nil
				}
			}
			return nil, fs.ErrNotExist
		},
		Run: func(context.Context, string, string, ...string) ([]byte, error) {
			return nil, errors.New("unexpected command")
		},
		UID: 1000,
	}
}

// utf16le encodes s as cmd.exe /u writes it to a pipe.
func utf16le(s string) string {
	var b []byte
	for _, u := range utf16.Encode([]rune(s)) {
		b = append(b, byte(u), byte(u>>8))
	}
	return string(b)
}

type dirInfo struct{}

func (dirInfo) Name() string       { return "dir" }
func (dirInfo) Size() int64        { return 0 }
func (dirInfo) Mode() fs.FileMode  { return fs.ModeDir | 0o700 }
func (dirInfo) ModTime() time.Time { return time.Time{} }
func (dirInfo) IsDir() bool        { return true }
func (dirInfo) Sys() any           { return nil }

func TestDetect(t *testing.T) {
	name := buildinfo.Name
	tests := []struct {
		name       string
		env        Env
		wantKind   Kind
		wantSSH    string
		wantConfig string
		wantCache  string
		wantCacheE bool
	}{
		{
			name:       "linux with XDG",
			env:        fakeEnv("linux", "Linux version 6.8.0-generic", map[string]string{"HOME": "/home/ana", "XDG_CONFIG_HOME": "/cfg", "XDG_RUNTIME_DIR": "/run/user/1000"}),
			wantKind:   Linux,
			wantSSH:    filepath.Join("/home/ana", ".ssh"),
			wantConfig: filepath.Join("/cfg", name),
			wantCache:  filepath.Join("/run/user/1000", name),
		},
		{
			name:       "linux without runtime dir falls back to /run/user/<uid>",
			env:        fakeEnv("linux", "Linux version 6.8.0", map[string]string{"HOME": "/home/ana"}, "/run/user/1000"),
			wantKind:   Linux,
			wantSSH:    filepath.Join("/home/ana", ".ssh"),
			wantConfig: filepath.Join("/home/ana", ".config", name),
			wantCache:  filepath.Join("/run/user/1000", name),
		},
		{
			name:       "linux without any runtime dir",
			env:        fakeEnv("linux", "Linux version 6.8.0", map[string]string{"HOME": "/home/ana"}),
			wantKind:   Linux,
			wantSSH:    filepath.Join("/home/ana", ".ssh"),
			wantConfig: filepath.Join("/home/ana", ".config", name),
			wantCacheE: true,
		},
		{
			name:       "wsl2",
			env:        fakeEnv("linux", "Linux version 5.15.167.4-microsoft-standard-WSL2", map[string]string{"HOME": "/home/ana", "XDG_RUNTIME_DIR": "/run/user/1000"}),
			wantKind:   WSL,
			wantSSH:    filepath.Join("/home/ana", ".ssh"),
			wantConfig: filepath.Join("/home/ana", ".config", name),
			wantCache:  filepath.Join("/run/user/1000", name),
		},
		{
			name:       "wsl1",
			env:        fakeEnv("linux", "Linux version 4.4.0-19041-Microsoft", map[string]string{"HOME": "/home/ana", "XDG_RUNTIME_DIR": "/run/user/1000"}),
			wantKind:   WSL,
			wantSSH:    filepath.Join("/home/ana", ".ssh"),
			wantConfig: filepath.Join("/home/ana", ".config", name),
			wantCache:  filepath.Join("/run/user/1000", name),
		},
		{
			name:       "macos",
			env:        fakeEnv("darwin", "", map[string]string{"HOME": "/Users/ana", "TMPDIR": "/var/folders/xy/T/"}),
			wantKind:   MacOS,
			wantSSH:    filepath.Join("/Users/ana", ".ssh"),
			wantConfig: filepath.Join("/Users/ana", ".config", name),
			wantCache:  filepath.Join("/var/folders/xy/T/", name),
		},
		{
			name:       "windows",
			env:        fakeEnv("windows", "", map[string]string{"USERPROFILE": "C:/Users/ana", "APPDATA": "C:/Users/ana/AppData/Roaming", "LOCALAPPDATA": "C:/Users/ana/AppData/Local"}),
			wantKind:   Windows,
			wantSSH:    filepath.Join("C:/Users/ana", ".ssh"),
			wantConfig: filepath.Join("C:/Users/ana/AppData/Roaming", name),
			wantCache:  filepath.Join("C:/Users/ana/AppData/Local", "Temp", name),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := Detect(tt.env)
			if err != nil {
				t.Fatal(err)
			}
			if p.Kind() != tt.wantKind || p.SSHDir() != tt.wantSSH || p.ConfigDir() != tt.wantConfig {
				t.Fatalf("got kind=%s ssh=%s config=%s", p.Kind(), p.SSHDir(), p.ConfigDir())
			}
			cache, err := p.CacheDir()
			if tt.wantCacheE {
				if err == nil {
					t.Fatalf("CacheDir = %q, want an error", cache)
				}
				return
			}
			if err != nil || cache != tt.wantCache {
				t.Fatalf("CacheDir = %q, %v; want %q", cache, err, tt.wantCache)
			}
		})
	}
}

func TestDetectErrors(t *testing.T) {
	tests := []struct {
		name string
		env  Env
	}{
		{"unsupported os", fakeEnv("plan9", "", map[string]string{"HOME": "/h"})},
		{"no home", fakeEnv("linux", "", map[string]string{})},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Detect(tt.env); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestWindowsHome(t *testing.T) {
	type call struct{ dir, cmd string }
	tests := []struct {
		name    string
		proc    string
		outputs map[string]string // program -> stdout
		want    string
		wantWin string // path handed to wslpath
		wantErr error
		anyErr  bool
	}{
		{
			name:    "wsl, cmd.exe output in UTF-16LE",
			proc:    "microsoft-standard-WSL2",
			outputs: map[string]string{"cmd.exe": utf16le("C:\\Users\\ana\r\n"), "wslpath": "/mnt/c/Users/ana\n"},
			want:    "/mnt/c/Users/ana",
			wantWin: "C:\\Users\\ana",
		},
		{
			name:    "non-ASCII user name",
			proc:    "microsoft-standard-WSL2",
			outputs: map[string]string{"cmd.exe": utf16le("C:\\Users\\José Muñoz\r\n"), "wslpath": "/mnt/c/Users/José Muñoz\n"},
			want:    "/mnt/c/Users/José Muñoz",
			wantWin: "C:\\Users\\José Muñoz",
		},
		{
			name:    "plain bytes output is still accepted",
			proc:    "microsoft-standard-WSL2",
			outputs: map[string]string{"cmd.exe": "C:\\Users\\ana\r\n", "wslpath": "/mnt/c/Users/ana\n"},
			want:    "/mnt/c/Users/ana",
			wantWin: "C:\\Users\\ana",
		},
		{
			name:    "variable not expanded",
			proc:    "microsoft-standard-WSL2",
			outputs: map[string]string{"cmd.exe": utf16le("%USERPROFILE%\r\n"), "wslpath": "/x"},
			anyErr:  true,
		},
		{
			name:    "not wsl",
			proc:    "Linux version 6.8.0",
			wantErr: ErrNotWSL,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := fakeEnv("linux", tt.proc, map[string]string{"HOME": "/home/ana"})
			var calls []call
			env.Run = func(_ context.Context, dir, name string, args ...string) ([]byte, error) {
				calls = append(calls, call{dir, name + " " + strings.Join(args, " ")})
				out, ok := tt.outputs[name]
				if !ok {
					return nil, errors.New("not found")
				}
				return []byte(out), nil
			}
			p, err := Detect(env)
			if err != nil {
				t.Fatal(err)
			}
			got, err := p.WindowsHome(context.Background())
			switch {
			case tt.wantErr != nil:
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("err = %v, want %v", err, tt.wantErr)
				}
				return
			case tt.anyErr:
				if err == nil {
					t.Fatalf("got %q, want an error", got)
				}
				return
			case err != nil:
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("WindowsHome = %q, want %q", got, tt.want)
			}
			if len(calls) != 2 || calls[0].dir != "/mnt/c" || calls[0].cmd != "cmd.exe /u /c echo %USERPROFILE%" || calls[1].cmd != "wslpath -u "+tt.wantWin {
				t.Fatalf("unexpected commands: %+v", calls)
			}
		})
	}
}

// TestWindowsHomeRealWSL runs only inside a real WSL distribution.
func TestWindowsHomeRealWSL(t *testing.T) {
	p, err := Current()
	if err != nil {
		t.Fatal(err)
	}
	if p.Kind() != WSL {
		t.Skip("not running under WSL")
	}
	home, err := p.WindowsHome(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(home); err != nil || !fi.IsDir() {
		t.Fatalf("Windows home %q is not a folder: %v", home, err)
	}
}
