package cli

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/ui"
	kit "go.letkode.cl/cli-kit/update"
)

// publish serves a release of version, signed unless asked not to.
func publish(t *testing.T, w *world, version string, signed bool, files map[string]string) {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	served := map[string][]byte{}
	var sums []byte
	for name, content := range files {
		served[name] = []byte(content)
		sums = fmt.Appendf(sums, "%x  %s\n", sha256.Sum256([]byte(content)), name)
	}
	served["checksums.txt"] = sums
	if signed {
		served["checksums.txt.sig"] = kit.Sign(version, sums, priv)
	}
	var s *httptest.Server
	s = httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutPrefix(r.URL.Path, "/files/"); ok {
			_, _ = rw.Write(served[name])
			return
		}
		// Only what GitHub serves: the latest release and a tag, which has the "v" the releases are tagged with.
		if r.URL.Path != "/repos/o/r/releases/latest" && r.URL.Path != "/repos/o/r/releases/tags/v"+version {
			http.NotFound(rw, r)
			return
		}
		assets := []map[string]string{}
		for name := range served {
			assets = append(assets, map[string]string{"name": name, "url": s.URL + "/files/" + name})
		}
		_ = json.NewEncoder(rw).Encode(map[string]any{"tag_name": "v" + version, "assets": assets})
	}))
	t.Cleanup(s.Close)
	w.releases = func() (kit.Client, error) {
		c := newReleaseClient(pub, "")
		c.Repo, c.API = "o/r", s.URL
		return c, nil
	}
}

// asVersion makes this test run as the given build.
func asVersion(t *testing.T, version string) {
	t.Helper()
	old := buildinfo.Version
	buildinfo.Version = version
	t.Cleanup(func() { buildinfo.Version = old })
}

func TestUpdateUnderWSL(t *testing.T) {
	w, f := setupWorld(t)
	asVersion(t, "0.3.0")
	writeFile(t, w.executable, "old program")
	writeFile(t, windowsBinary(w.plat.WinHome), "old exe")
	writeFile(t, w.unitPath(), "[Service]\n")
	publish(t, w, "0.4.0", true, map[string]string{assetName("linux"): "new program", assetName("windows"): "new exe"})

	if code := w.run("update", "--check"); code != ui.ExitOK || !strings.Contains(w.out.String(), "0.4.0") || w.readFile(w.executable) != "old program" {
		t.Fatalf("check: exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
	}
	if code := w.run("update"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
	}
	if w.readFile(w.executable) != "new program" || w.readFile(windowsBinary(w.plat.WinHome)) != "new exe" {
		t.Fatal("not replaced")
	}
	if !slices.Contains(f.calls, "systemctl --user restart "+unitName()) {
		t.Fatalf("the bridge was not restarted: %q", f.calls)
	}
}

func TestUpdateInstallsNothingItCannotVerify(t *testing.T) {
	tests := []struct {
		name    string
		signed  bool
		files   map[string]string
		mention string
	}{
		{"unsigned", false, map[string]string{assetName("linux"): "x", assetName("windows"): "y"}, "firmada"},
		{"one platform missing", true, map[string]string{assetName("linux"): "x"}, "checksum"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, _ := setupWorld(t)
			asVersion(t, "0.3.0")
			writeFile(t, w.executable, "old program")
			writeFile(t, windowsBinary(w.plat.WinHome), "old exe")
			publish(t, w, "0.4.0", tt.signed, tt.files)
			if code := w.run("update"); code != ui.ExitError || !strings.Contains(w.errOut.String(), tt.mention) {
				t.Fatalf("exit %d:\n%s", code, w.errOut.String())
			}
			if w.readFile(w.executable) != "old program" || w.readFile(windowsBinary(w.plat.WinHome)) != "old exe" {
				t.Fatal("something was replaced")
			}
			if _, err := os.Stat(w.executable + ".new"); err == nil {
				t.Fatal("a staged file was left")
			}
		})
	}
}

func TestUpdateVersions(t *testing.T) {
	tests := []struct {
		name, current string
		args          []string
		code          int
		mention       string
	}{
		{"already latest", "0.4.0", []string{"update"}, ui.ExitOK, "última versión"},
		{"never downgrades", "0.5.0", []string{"update"}, ui.ExitOK, "última versión"},
		{"development build", "dev", []string{"update"}, ui.ExitError, "--force"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := newWorld(t)
			asVersion(t, tt.current)
			publish(t, w, "0.4.0", true, map[string]string{assetName("linux"): "x"})
			if code := w.run(tt.args...); code != tt.code || !strings.Contains(w.out.String()+w.errOut.String(), tt.mention) {
				t.Fatalf("exit %d:\n%s%s", code, w.out.String(), w.errOut.String())
			}
		})
	}
}

func TestSetupDownloadsTheWindowsExecutableOfItsRelease(t *testing.T) {
	w, _ := setupWorld(t)
	asVersion(t, "0.3.0")
	if err := os.Remove(w.executable + ".exe"); err != nil {
		t.Fatal(err)
	}
	publish(t, w, "0.3.0", true, map[string]string{assetName("windows"): thisVersion()})
	if code := w.run("setup"); code != ui.ExitOK {
		t.Fatalf("exit %d:\n%s", code, w.out.String())
	}
	if w.readFile(windowsBinary(w.plat.WinHome)) != thisVersion() {
		t.Fatal("not installed")
	}
}
