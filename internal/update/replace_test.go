package update

import (
	"os"
	"path/filepath"
	"testing"
)

// A leftover of an earlier update (the old executable that could not be deleted while it ran) must not stay for ever
// when a later replacement works on the first try.
func TestReplaceRemovesAStaleOldFile(t *testing.T) {
	dir := t.TempDir()
	dest, staged := filepath.Join(dir, "prog"), filepath.Join(dir, "prog.new")
	for path, content := range map[string]string{dest: "v1", dest + ".old": "v0", staged: "v2"} {
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := Replace(dest, staged); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(dest); string(got) != "v2" {
		t.Errorf("dest = %q", got)
	}
	if _, err := os.Stat(dest + ".old"); !os.IsNotExist(err) {
		t.Errorf("the stale .old file is still there (%v)", err)
	}
}
