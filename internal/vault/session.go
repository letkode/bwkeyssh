package vault

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// SessionStore keeps the bw session between commands. It must live in
// memory-backed or per-user temporary storage, never in a shell profile or
// any persistent file.
type SessionStore interface {
	// Load returns the cached session, or "" when there is none.
	Load() (string, error)
	Save(session string) error
	Clear() error
}

// FileStore is a SessionStore backed by a 0600 file inside a 0700 folder
// that only the current user can read.
type FileStore struct {
	// Dir is the folder holding the session file (the platform cache folder).
	Dir string
}

const sessionFile = "session"

func (s FileStore) path() string { return filepath.Join(s.Dir, sessionFile) }

// Load reads the cached session. A missing file is not an error.
func (s FileStore) Load() (string, error) {
	if err := s.checkDir(false); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", nil
		}
		return "", err
	}
	data, err := os.ReadFile(s.path())
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read session cache: %w", err)
	}
	defer clear(data)
	return strings.TrimSpace(string(data)), nil
}

// Save writes the session, creating the folder with owner-only access.
func (s FileStore) Save(session string) error {
	if err := s.checkDir(true); err != nil {
		return err
	}
	// Write through a temporary 0600 file so the session is never readable by others.
	tmp, err := os.CreateTemp(s.Dir, ".session-*")
	if err != nil {
		return fmt.Errorf("write session cache: %w", err)
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }() // no-op after a successful rename
	if err := tmp.Chmod(0o600); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = tmp.Close()
		return fmt.Errorf("write session cache: %w", err)
	}
	if _, err := tmp.WriteString(session); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write session cache: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write session cache: %w", err)
	}
	if err := os.Rename(name, s.path()); err != nil {
		return fmt.Errorf("write session cache: %w", err)
	}
	return nil
}

// Clear deletes the cached session. A missing file is not an error.
func (s FileStore) Clear() error {
	if err := os.Remove(s.path()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("clear session cache: %w", err)
	}
	return nil
}

// checkDir makes sure Dir is an absolute, real (not a symlink) folder owned
// by the current user with owner-only access, creating it when create is set.
func (s FileStore) checkDir(create bool) error {
	if !filepath.IsAbs(s.Dir) {
		return fmt.Errorf("session cache folder %q is not an absolute path", s.Dir)
	}
	if create {
		if err := os.MkdirAll(s.Dir, 0o700); err != nil {
			return fmt.Errorf("create session cache folder: %w", err)
		}
	}
	fi, err := os.Lstat(s.Dir)
	if err != nil {
		return fmt.Errorf("session cache folder: %w", err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("session cache folder %q is not a folder (or is a symbolic link)", s.Dir)
	}
	return secureDir(s.Dir, fi, create)
}
