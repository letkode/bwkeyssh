package update

import (
	"os"

	kit "go.letkode.cl/cli-kit/update"
)

// Replace puts staged in place of dest and drops the old executable an earlier update may have left next to it
// (on Windows it is renamed to dest+".old" while it runs and cannot be deleted then).
func Replace(dest, staged string) error {
	if err := kit.Replace(dest, staged); err != nil {
		return err
	}
	_ = os.Remove(dest + ".old") // best effort: it may still be running
	return nil
}
