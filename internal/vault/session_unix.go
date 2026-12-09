//go:build !windows

package vault

import (
	"fmt"
	"os"
	"syscall"
)

// secureDir requires the folder to belong to the current user and to be
// closed to everyone else, tightening the mode when the user owns it.
func secureDir(dir string, fi os.FileInfo, _ bool) error {
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fmt.Errorf("session cache folder %q: cannot read its owner", dir)
	}
	if int(st.Uid) != os.Getuid() {
		return fmt.Errorf("session cache folder %q belongs to another user", dir)
	}
	if fi.Mode().Perm()&0o077 != 0 {
		if err := os.Chmod(dir, 0o700); err != nil { //nolint:gosec // 0700 is a folder mode: owner-only access
			return fmt.Errorf("restrict session cache folder: %w", err)
		}
	}
	return nil
}
