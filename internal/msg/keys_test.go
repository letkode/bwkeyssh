package msg

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"go.letkode.cl/cli-kit/i18n"
)

// sources are the production Go files of the module (not the tables, not the tests).
func sources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() && (name == ".git" || name == ".idea" || name == "dist" || name == "docs" || name == ".superpowers" || name == "testdata") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") || strings.HasPrefix(name, "messages_") {
			return nil
		}
		b, err := os.ReadFile(path)
		out[path] = string(b)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

var used = regexp.MustCompile(`msg\.T\("([^"]+)"\)`)

func TestEveryKeyUsedInTheCodeExists(t *testing.T) {
	for path, src := range sources(t) {
		for _, m := range used.FindAllStringSubmatch(src, -1) {
			if _, ok := tables[i18n.En][m[1]]; !ok {
				t.Errorf("%s uses the key %q, which has no text", path, m[1])
			}
		}
	}
}

func TestEveryKeyIsUsedInTheCode(t *testing.T) {
	var all strings.Builder
	for _, src := range sources(t) {
		all.WriteString(src)
	}
	for key := range tables[i18n.En] {
		if !strings.Contains(all.String(), `"`+key+`"`) {
			t.Errorf("the key %q is not used anywhere", key)
		}
	}
}
