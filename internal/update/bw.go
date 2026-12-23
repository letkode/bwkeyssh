package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	kit "go.letkode.cl/cli-kit/update"
)

// BitwardenRepo is where Bitwarden publishes its command line client.
const BitwardenRepo = "bitwarden/clients"

const (
	maxExtracted = 500 << 20
	maxBinary    = 200 << 20
)

// BWClient reads the releases of the Bitwarden CLI.
type BWClient struct {
	Repo  string // owner/name, normally BitwardenRepo
	API   string // https://api.github.com when empty
	Token string
	HTTP  *http.Client
}

// get downloads a url, at most limit bytes.
func (c BWClient) get(ctx context.Context, url, accept string, limit int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "release-updater")
	if c.Token != "" {
		// Dropped by net/http on a redirect to another host.
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	res, err := client.Do(req) //nolint:gosec // the release server
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download %s: %s", url, res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("download: %w", err)
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("download %s: too large", url)
	}
	return data, nil
}

// bwAsset is the file of the CLI version for a system: the same one the
// download link of bitwarden.com serves. There is no Windows build for ARM,
// which runs the x64 one.
func bwAsset(goos, goarch, version string) string {
	name := map[string]string{"linux": "linux", "darwin": "macos", "windows": "windows"}[goos]
	if goarch == "arm64" && goos != "windows" {
		name += "-arm64"
	}
	return "bw-bit-" + name + "-" + version + ".zip"
}

// FetchBW downloads the latest Bitwarden CLI into dest, checking the SHA-256
// published with it, and returns its version.
func (c BWClient) FetchBW(ctx context.Context, goos, goarch, dest string) (string, error) {
	api := c.API
	if api == "" {
		api = "https://api.github.com"
	}
	// The repository also publishes the other Bitwarden apps.
	body, err := c.get(ctx, api+"/repos/"+c.Repo+"/releases?per_page=60", "application/vnd.github+json", 20<<20)
	if err != nil {
		return "", err
	}
	var releases []struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name   string `json:"name"`
			URL    string `json:"url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &releases); err != nil {
		return "", errors.New("unexpected answer from the release server")
	}
	for _, r := range releases {
		version, ok := strings.CutPrefix(r.Tag, "cli-v")
		if !ok || r.Draft || r.Prerelease {
			continue
		}
		want := bwAsset(goos, goarch, version)
		for _, a := range r.Assets {
			if a.Name != want {
				continue
			}
			sum, ok := strings.CutPrefix(a.Digest, "sha256:")
			if !ok {
				return "", fmt.Errorf("%s has no published checksum", want)
			}
			data, err := c.get(ctx, a.URL, "application/octet-stream", maxBinary)
			if err != nil {
				return "", err
			}
			if got := sha256.Sum256(data); hex.EncodeToString(got[:]) != sum {
				return "", fmt.Errorf("%s does not match its checksum", want)
			}
			return version, unzipOne(data, bwName(goos), dest)
		}
		return "", fmt.Errorf("the Bitwarden CLI %s has no file %s", version, want)
	}
	return "", errors.New("no Bitwarden CLI release found")
}

func bwName(goos string) string {
	if goos == "windows" {
		return "bw.exe"
	}
	return "bw"
}

// unzipOne writes the file called name of the archive to dest, executable.
func unzipOne(archive []byte, name, dest string) error {
	z, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return fmt.Errorf("open the archive: %w", err)
	}
	for _, f := range z.File {
		if f.Name != name {
			continue
		}
		in, err := f.Open()
		if err != nil {
			return fmt.Errorf("open %s: %w", name, err)
		}
		defer func() { _ = in.Close() }()
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil { //nolint:gosec // a program folder
			return err
		}
		staged := dest + ".new"
		out, err := os.OpenFile(staged, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755) //nolint:gosec // an executable
		if err != nil {
			return err
		}
		defer func() { _ = os.Remove(staged) }() // no-op once renamed
		n, err := io.Copy(out, io.LimitReader(in, maxExtracted+1))
		if cerr := out.Close(); err == nil {
			err = cerr
		}
		if err != nil || n > maxExtracted {
			return fmt.Errorf("extract %s: %w", name, errors.Join(err, errors.New("bad or oversized file")))
		}
		return kit.Replace(dest, staged)
	}
	return fmt.Errorf("the archive has no %s", name)
}
