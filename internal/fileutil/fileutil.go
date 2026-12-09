// Package fileutil holds the file operations every command that touches user
// files shares: timestamped backups and atomic writes.
package fileutil

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// BackupSuffixFormat is the timestamp of backup names: <file>.bak-YYYYMMDD-HHMMSS.
const BackupSuffixFormat = "20060102-150405"

// Backup copies path to <path>.bak-<timestamp> before it is modified and
// returns the backup path. A missing file needs no backup and returns "".
func Backup(path string, now time.Time) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // path is the file the caller is about to modify
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("backup %s: %w", path, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("backup %s: %w", path, err)
	}
	backup := path + ".bak-" + now.Format(BackupSuffixFormat)
	if err := WriteAtomic(backup, data, info.Mode().Perm()); err != nil {
		return "", fmt.Errorf("backup %s: %w", path, err)
	}
	return backup, nil
}

// WriteAtomic writes data to path through a temporary file in the same
// folder, so a crash never leaves a half-written file, and sets perm on the
// result. The folder must exist.
func WriteAtomic(path string, data []byte, perm fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }() // no-op once renamed
	if err := tmp.Chmod(perm); err != nil && !errors.Is(err, errors.ErrUnsupported) {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
