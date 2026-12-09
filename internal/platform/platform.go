// Package platform detects the operating system (Windows, WSL, Linux or
// macOS) and resolves the per-user paths the command works with.
package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// Kind is the kind of system the command runs on.
type Kind string

// Supported systems.
const (
	Linux   Kind = "linux"
	WSL     Kind = "wsl"
	MacOS   Kind = "macos"
	Windows Kind = "windows"
)

// ErrNotWSL is returned by WindowsHome outside WSL.
var ErrNotWSL = errors.New("not running under WSL")

// Platform describes the system and its per-user paths.
type Platform interface {
	Kind() Kind
	// HomeDir is the user's home folder.
	HomeDir() string
	// SSHDir is the user's ~/.ssh folder.
	SSHDir() string
	// ConfigDir is the folder holding config.toml.
	ConfigDir() string
	// CacheDir is a memory-backed, per-user folder for the session cache.
	CacheDir() (string, error)
	// WindowsHome is the Windows user folder seen from WSL
	// (e.g. /mnt/c/Users/ana). It returns ErrNotWSL elsewhere.
	WindowsHome(ctx context.Context) (string, error)
}

// Runner runs a program in dir and returns its standard output.
type Runner func(ctx context.Context, dir, name string, args ...string) ([]byte, error)

// Env is what detection reads from the system; tests replace it.
type Env struct {
	GOOS     string
	Getenv   func(string) string
	ReadFile func(string) ([]byte, error)
	Stat     func(string) (os.FileInfo, error)
	Run      Runner
	UID      int
}

// SystemEnv returns the Env of the running process.
func SystemEnv(goos string) Env {
	return Env{
		GOOS:     goos,
		Getenv:   os.Getenv,
		ReadFile: os.ReadFile,
		Stat:     os.Stat,
		Run:      runCommand,
		UID:      os.Getuid(),
	}
}

func runCommand(ctx context.Context, dir, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // fixed programs chosen by this package
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Detect identifies the system described by env.
func Detect(env Env) (Platform, error) {
	s := &system{env: env}
	switch env.GOOS {
	case "windows":
		s.kind = Windows
	case "darwin":
		s.kind = MacOS
	case "linux":
		s.kind = Linux
		if v, err := env.ReadFile("/proc/version"); err == nil && bytes.Contains(bytes.ToLower(v), []byte("microsoft")) {
			s.kind = WSL
		}
	default:
		return nil, fmt.Errorf("unsupported operating system %q", env.GOOS)
	}
	if s.kind == Windows {
		s.home = env.Getenv("USERPROFILE")
	} else {
		s.home = env.Getenv("HOME")
	}
	if s.home == "" {
		return nil, errors.New("cannot determine the home folder (HOME/USERPROFILE is empty)")
	}
	return s, nil
}

type system struct {
	env  Env
	kind Kind
	home string

	winOnce sync.Once
	winHome string
	winErr  error
}

func (s *system) Kind() Kind      { return s.kind }
func (s *system) HomeDir() string { return s.home }
func (s *system) SSHDir() string  { return filepath.Join(s.home, ".ssh") }

func (s *system) ConfigDir() string {
	if s.kind == Windows {
		if appData := s.env.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, buildinfo.Name)
		}
		return filepath.Join(s.home, "AppData", "Roaming", buildinfo.Name)
	}
	if xdg := s.env.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, buildinfo.Name)
	}
	return filepath.Join(s.home, ".config", buildinfo.Name)
}

func (s *system) CacheDir() (string, error) {
	switch s.kind {
	case Windows:
		local := s.env.Getenv("LOCALAPPDATA")
		if local == "" {
			local = filepath.Join(s.home, "AppData", "Local")
		}
		return filepath.Join(local, "Temp", buildinfo.Name), nil
	case MacOS:
		tmp := s.env.Getenv("TMPDIR")
		if tmp == "" {
			return "", errors.New("TMPDIR is not set")
		}
		return filepath.Join(tmp, buildinfo.Name), nil
	default:
		if rt := s.env.Getenv("XDG_RUNTIME_DIR"); rt != "" {
			return filepath.Join(rt, buildinfo.Name), nil
		}
		// Unix-only path: keep forward slashes whatever the host separator.
		rt := "/run/user/" + strconv.Itoa(s.env.UID)
		if fi, err := s.env.Stat(rt); err == nil && fi.IsDir() {
			return filepath.Join(rt, buildinfo.Name), nil
		}
		return "", errors.New("no per-user runtime folder: XDG_RUNTIME_DIR is not set and " + rt + " does not exist")
	}
}

func (s *system) WindowsHome(ctx context.Context) (string, error) {
	if s.kind != WSL {
		return "", ErrNotWSL
	}
	s.winOnce.Do(func() { s.winHome, s.winErr = s.windowsHome(ctx) })
	return s.winHome, s.winErr
}

// windowsHome asks cmd.exe for %USERPROFILE% and converts it with wslpath.
// cmd.exe runs from /mnt/c because it refuses a WSL (UNC) working folder.
// /u makes cmd.exe write UTF-16LE instead of the console code page
// (CP850/437), which would garble names such as "José" or "Muñoz".
func (s *system) windowsHome(ctx context.Context) (string, error) {
	out, err := s.env.Run(ctx, "/mnt/c", "cmd.exe", "/u", "/c", "echo %USERPROFILE%")
	if err != nil {
		return "", fmt.Errorf("windows user folder: %w", err)
	}
	winPath := strings.TrimSpace(decodeCmdOutput(out))
	if winPath == "" || strings.Contains(winPath, "%") {
		return "", fmt.Errorf("windows user folder: unexpected cmd.exe output %q", winPath)
	}
	out, err = s.env.Run(ctx, "", "wslpath", "-u", winPath)
	if err != nil {
		return "", fmt.Errorf("windows user folder: %w", err)
	}
	unixPath := strings.TrimSpace(string(out))
	if unixPath == "" {
		return "", fmt.Errorf("windows user folder: wslpath returned nothing for %q", winPath)
	}
	return unixPath, nil
}

// decodeCmdOutput decodes the UTF-16LE text written by "cmd.exe /u". Output
// without NUL bytes is taken as is, in case /u had no effect.
func decodeCmdOutput(b []byte) string {
	if len(b)%2 != 0 || !bytes.Contains(b, []byte{0}) {
		return string(b)
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = uint16(b[2*i]) | uint16(b[2*i+1])<<8
	}
	return string(utf16.Decode(units))
}
