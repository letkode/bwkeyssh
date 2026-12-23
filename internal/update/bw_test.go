package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipWith(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	w, err := z.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = w.Write([]byte(content))
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBWAsset(t *testing.T) {
	for in, want := range map[[2]string]string{
		{"linux", "amd64"}:   "bw-bit-linux-1.zip",
		{"linux", "arm64"}:   "bw-bit-linux-arm64-1.zip",
		{"darwin", "arm64"}:  "bw-bit-macos-arm64-1.zip",
		{"windows", "arm64"}: "bw-bit-windows-1.zip",
	} {
		if got := bwAsset(in[0], in[1], "1"); got != want {
			t.Errorf("bwAsset(%v) = %s", in, got)
		}
	}
}

func TestFetchBW(t *testing.T) {
	archive := zipWith(t, "bw", "the bw program")
	good := fmt.Sprintf("sha256:%x", sha256.Sum256(archive))
	tests := []struct {
		name, digest, file, wantErr string
	}{
		{"verified", good, "bw-bit-linux-2026.1.0.zip", ""},
		{"altered", "sha256:00", "bw-bit-linux-2026.1.0.zip", "checksum"},
		{"no checksum", "", "bw-bit-linux-2026.1.0.zip", "checksum"},
		{"no file for the system", good, "bw-bit-macos-2026.1.0.zip", "no file"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var s *httptest.Server
			s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/zip" {
					_, _ = w.Write(archive)
					return
				}
				_ = json.NewEncoder(w).Encode([]map[string]any{
					{"tag_name": "desktop-v9.9.9"},
					{"tag_name": "cli-v2027.1.0", "prerelease": true},
					{"tag_name": "cli-v2026.1.0", "assets": []map[string]string{{"name": tt.file, "url": s.URL + "/zip", "digest": tt.digest}}},
				})
			}))
			t.Cleanup(s.Close)
			dest := filepath.Join(t.TempDir(), "bin", "bw")
			version, err := BWClient{Repo: "o/r", API: s.URL}.FetchBW(context.Background(), "linux", "amd64", dest)
			if tt.wantErr == "" {
				got, rerr := os.ReadFile(dest)
				if err != nil || rerr != nil || version != "2026.1.0" || string(got) != "the bw program" {
					t.Fatalf("FetchBW = %q, %v; file %q %v", version, err, got, rerr)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want %q", err, tt.wantErr)
			}
			if _, serr := os.Stat(dest); serr == nil {
				t.Fatal("a rejected program was installed")
			}
		})
	}
}
