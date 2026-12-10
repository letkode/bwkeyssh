// Package update downloads releases from GitHub, checks that they are signed
// and replaces executables.
package update

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	checksumsName = "checksums.txt"
	signatureName = checksumsName + ".sig"
	maxText       = 1 << 20
	maxBinary     = 200 << 20
)

// ErrUnsigned means the release has no signature to check.
var ErrUnsigned = errors.New("the release is not signed")

// Client reads the releases of one repository.
type Client struct {
	Repo      string // owner/name
	API       string // https://api.github.com when empty
	Token     string // only needed while the repository is private
	PublicKey ed25519.PublicKey
	HTTP      *http.Client
}

// Release is a published version.
type Release struct {
	Version string // without the leading v
	assets  map[string]string
}

// Latest returns the newest release.
func (c Client) Latest(ctx context.Context) (Release, error) { return c.release(ctx, "latest") }

// Version returns the release of a version.
func (c Client) Version(ctx context.Context, version string) (Release, error) {
	return c.release(ctx, "tags/v"+strings.TrimPrefix(version, "v"))
}

func (c Client) release(ctx context.Context, which string) (Release, error) {
	api := c.API
	if api == "" {
		api = "https://api.github.com"
	}
	body, err := c.get(ctx, api+"/repos/"+c.Repo+"/releases/"+which, "application/vnd.github+json", maxText)
	if err != nil {
		return Release{}, err
	}
	var doc struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &doc); err != nil || doc.Tag == "" {
		return Release{}, errors.New("unexpected answer from the release server")
	}
	r := Release{Version: strings.TrimPrefix(doc.Tag, "v"), assets: map[string]string{}}
	for _, a := range doc.Assets {
		r.assets[a.Name] = a.URL
	}
	return r, nil
}

func (c Client) get(ctx context.Context, url, accept string, limit int64) ([]byte, error) {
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

func (c Client) asset(ctx context.Context, r Release, name string, limit int64) ([]byte, error) {
	url, ok := r.assets[name]
	if !ok {
		return nil, fmt.Errorf("the release %s has no file %s", r.Version, name)
	}
	return c.get(ctx, url, "application/octet-stream", limit)
}

// Fetch downloads the file name of r into dest, executable, only if the
// release is signed and the file matches its signed checksum.
func (c Client) Fetch(ctx context.Context, r Release, name, dest string) error {
	if _, ok := r.assets[signatureName]; !ok {
		return fmt.Errorf("%w: %s", ErrUnsigned, r.Version)
	}
	sums, err := c.asset(ctx, r, checksumsName, maxText)
	if err != nil {
		return err
	}
	sig, err := c.asset(ctx, r, signatureName, maxText)
	if err != nil {
		return err
	}
	if err := Verify(r.Version, sums, sig, c.PublicKey); err != nil {
		return err
	}
	want := ""
	for line := range strings.SplitSeq(string(sums), "\n") {
		if f := strings.Fields(line); len(f) == 2 && f[1] == name {
			want = f[0]
		}
	}
	if want == "" {
		return fmt.Errorf("the release %s has no checksum of %s", r.Version, name)
	}
	data, err := c.asset(ctx, r, name, maxBinary)
	if err != nil {
		return err
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != want {
		return fmt.Errorf("%s does not match its checksum", name)
	}
	if err := os.WriteFile(dest, data, 0o755); err != nil { //nolint:gosec // an executable
		return fmt.Errorf("write %s: %w", dest, err)
	}
	return os.Chmod(dest, 0o755) //nolint:gosec // an executable
}

// Replace puts staged in place of dest. The old file is renamed first
// because Windows cannot overwrite a running executable.
func Replace(dest, staged string) error {
	old := dest + ".old"
	_ = os.Remove(old)
	if err := os.Rename(dest, old); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("replace %s: %w", dest, err)
	}
	if err := os.Rename(staged, dest); err != nil {
		_ = os.Rename(old, dest)
		return fmt.Errorf("replace %s: %w", dest, err)
	}
	_ = os.Remove(old) // fails while it runs; the next update removes it
	return nil
}

// parse splits "v1.2.3-rest" into its numbers and whether it is a final
// version.
func parse(v string) (n [3]int, final, ok bool) {
	core, rest, _ := strings.Cut(strings.TrimPrefix(v, "v"), "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return n, false, false
	}
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil || x < 0 {
			return n, false, false
		}
		n[i] = x
	}
	return n, rest == "", true
}

// IsRelease reports whether v looks like a version number.
func IsRelease(v string) bool {
	_, _, ok := parse(v)
	return ok
}

// Newer reports whether candidate is a later version than current. A final
// version is later than a pre-release of the same numbers.
func Newer(candidate, current string) bool {
	a, aFinal, aok := parse(candidate)
	b, bFinal, bok := parse(current)
	if !aok || !bok {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return aFinal && !bFinal
}
