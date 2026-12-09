//go:build windows

package vault

import (
	"fmt"
	"os"
	"os/exec"
)

// secureDir limits the folder to the current user with icacls: it removes
// inherited permissions and grants full control to the user only. It runs
// when the folder is created or used for writing.
func secureDir(dir string, _ os.FileInfo, apply bool) error {
	if !apply {
		return nil
	}
	user := os.Getenv("USERNAME")
	if user == "" {
		return fmt.Errorf("session cache folder %q: USERNAME is not set", dir)
	}
	out, err := exec.Command("icacls", dir, "/inheritance:r", "/grant:r", user+":(OI)(CI)F").CombinedOutput() //nolint:gosec // fixed program; arguments are the folder and the current user
	if err != nil {
		return fmt.Errorf("restrict session cache folder: %w: %s", err, out)
	}
	return nil
}
