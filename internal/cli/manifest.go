package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/letkode/bwkeyssh/internal/fileutil"
)

// pubManifest lists the .pub files this tool wrote, one path per line, so
// that "uninstall --purge" never removes one the user made.
const pubManifest = "generated-pubs.txt"

func (a *app) pubManifestPath() (string, error) {
	plat, err := a.platform()
	if err != nil {
		return "", err
	}
	return filepath.Join(plat.ConfigDir(), pubManifest), nil
}

func (a *app) generatedPubs() ([]string, error) {
	path, err := a.pubManifestPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // our own state file
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for line := range strings.SplitSeq(string(data), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			out = append(out, line)
		}
	}
	return out, nil
}

// recordPub notes a written .pub. Failing only means purge will leave it.
func (a *app) recordPub(pub string) {
	if abs, err := filepath.Abs(pub); err == nil {
		pub = abs
	}
	list, err := a.generatedPubs()
	if err != nil || slices.Contains(list, pub) {
		return
	}
	path, err := a.pubManifestPath()
	if err != nil || os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	_ = fileutil.WriteAtomic(path, []byte(strings.Join(append(list, pub), "\n")+"\n"), 0o600)
}
