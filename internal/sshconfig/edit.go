// Package sshconfig edits the SSH client configuration without disturbing
// what the user wrote: it owns one file of Host blocks and keeps a single
// marked Include of that file at the top of ~/.ssh/config.
package sshconfig

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/fileutil"
)

// Change says what an edit did.
type Change int

// The possible results of an edit.
const (
	Unchanged Change = iota
	Added
	Replaced
	Removed
)

func (c Change) String() string {
	return [...]string{"unchanged", "added", "replaced", "removed"}[c]
}

// IncludeTarget is the path written in the Include line, relative to the
// user's home so the same text works in WSL and in Windows.
func IncludeTarget() string { return "~/.ssh/" + buildinfo.Name + "/hosts.conf" }

// ProfileIncludeTarget matches the hosts files of the other profiles.
func ProfileIncludeTarget() string { return "~/.ssh/" + buildinfo.Name + "/hosts.*.conf" }

// ProfileHostsPath is the hosts file of a profile other than the default one.
func ProfileHostsPath(sshDir, profile string) string {
	return filepath.Join(sshDir, buildinfo.Name, "hosts."+profile+".conf")
}

// HostsPath is the file that holds the managed Host blocks.
func HostsPath(sshDir string) string { return filepath.Join(sshDir, buildinfo.Name, "hosts.conf") }

// Editor edits ssh_config files. The zero value works.
type Editor struct {
	// Now stamps backups and headers; time.Now when nil.
	Now func() time.Time
	// CRLF is the line ending of files that do not exist yet or have no line
	// ending to imitate (Windows).
	CRLF bool
}

func (e Editor) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}

func (e Editor) defaultEOL() string {
	if e.CRLF {
		return "\r\n"
	}
	return "\n"
}

// load reads path ("" content when missing) and resolves a symlink, so an
// edit keeps the link and changes its target.
func (e Editor) load(path string) (*doc, string, bool, error) {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	data, err := os.ReadFile(path) //nolint:gosec // the ssh_config file the user asked us to manage
	if errors.Is(err, fs.ErrNotExist) {
		return parseDoc(nil, e.defaultEOL()), path, false, nil
	}
	if err != nil {
		return nil, "", false, fmt.Errorf("read %s: %w", path, err)
	}
	return parseDoc(data, e.defaultEOL()), path, true, nil
}

// save writes d with a backup of the previous file; files are 0600 on Unix.
func (e Editor) save(d *doc, path string, existed bool) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if existed {
		if _, err := fileutil.Backup(path, e.now()); err != nil {
			return err
		}
	}
	return fileutil.WriteAtomic(path, d.bytes(), 0o600)
}

func markers() (begin, end string) {
	return "# >>> " + buildinfo.Name + " >>>", "# <<< " + buildinfo.Name + " <<<"
}

// EnsureInclude makes the first lines of configPath the marked block
//
//	# >>> name >>>
//	Include <includePath>...
//	# <<< name <<<
//
// It goes first because ssh_config uses the first value it finds. A block
// that exists elsewhere is moved; one that is already right changes nothing.
func (e Editor) EnsureInclude(configPath string, includePaths ...string) (Change, error) {
	d, path, existed, err := e.load(configPath)
	if err != nil {
		return Unchanged, err
	}
	begin, end := markers()
	want := []string{begin}
	for _, include := range includePaths {
		want = append(want, "Include "+include)
	}
	want = append(want, end)

	from, to := -1, -1
	for i, line := range d.lines {
		switch strings.TrimSpace(line) {
		case begin:
			if from < 0 {
				from = i
			}
		case end:
			if from >= 0 && to < 0 {
				to = i + 1
			}
		}
	}
	if from >= 0 && to < 0 {
		return Unchanged, fmt.Errorf("%s: block %q has no closing mark; fix it by hand", path, begin)
	}
	if from == 0 && strings.Join(d.lines[:to], "\n") == strings.Join(want, "\n") {
		return Unchanged, nil
	}
	change := Added
	if from >= 0 {
		change = Replaced
		if to < len(d.lines) && isBlank(d.lines[to]) {
			to++
		}
		d.splice(from, to, nil)
	}
	if len(d.lines) > 0 {
		want = append(want, "")
	}
	d.splice(0, 0, want)
	if err := e.save(d, path, existed); err != nil {
		return Unchanged, err
	}
	return change, nil
}

// Upsert adds the host block, or replaces the one with the same alias.
// Options the user added to the old block by hand survive.
func (e Editor) Upsert(hostsPath string, h Host) (Change, error) {
	if h.Alias == "" || strings.ContainsAny(h.Alias, " \t*?!,") {
		return Unchanged, fmt.Errorf("invalid host alias %q", h.Alias)
	}
	d, path, existed, err := e.load(hostsPath)
	if err != nil {
		return Unchanged, err
	}
	header := headerLine(h.Alias, e.now())
	var found *block
	for _, b := range d.blocks() {
		if b.isHost && strings.EqualFold(b.alias, h.Alias) {
			found = &b
			break
		}
	}
	if found == nil {
		repl := h.render(header)
		if len(d.lines) > 0 {
			repl = append([]string{""}, repl...)
		}
		d.splice(len(d.lines), len(d.lines), repl)
		if err := e.save(d, path, existed); err != nil {
			return Unchanged, err
		}
		return Added, nil
	}

	old := d.parseHost(*found)
	h.Extra = append([]string(nil), h.Extra...)
	for _, line := range old.Extra {
		if !slices.Contains(h.Extra, line) {
			h.Extra = append(h.Extra, line)
		}
	}
	if sameSettings(old, h) && old.Managed {
		return Unchanged, nil
	}
	// Keep the user's own comments above the block; only our header changes.
	var notes []string
	for _, line := range d.lines[found.start:found.host] {
		if m := headerRE.FindStringSubmatch(strings.TrimSpace(line)); m == nil || m[2] != buildinfo.Name {
			notes = append(notes, line)
		}
	}
	d.splice(found.start, found.end, append(notes, h.render(header)...))
	if err := e.save(d, path, existed); err != nil {
		return Unchanged, err
	}
	return Replaced, nil
}

// Remove deletes the block of alias, with the comments directly above it.
func (e Editor) Remove(hostsPath, alias string) (Change, error) {
	d, path, existed, err := e.load(hostsPath)
	if err != nil {
		return Unchanged, err
	}
	for _, b := range d.blocks() {
		if b.isHost && strings.EqualFold(b.alias, alias) {
			d.splice(b.start, b.end, nil)
			d.tidy(b.start)
			if err := e.save(d, path, existed); err != nil {
				return Unchanged, err
			}
			return Removed, nil
		}
	}
	return Unchanged, nil
}

// List returns the Host blocks of the file, in order. A missing file has none.
func List(hostsPath string) ([]Host, error) {
	data, err := os.ReadFile(hostsPath) //nolint:gosec // the managed hosts file
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", hostsPath, err)
	}
	d := parseDoc(data, "\n")
	var hosts []Host
	for _, b := range d.blocks() {
		if b.isHost && !strings.ContainsAny(b.alias, " \t*?") {
			hosts = append(hosts, d.parseHost(b))
		}
	}
	return hosts, nil
}

// Get returns the block of alias, if it is there.
func Get(hostsPath, alias string) (Host, bool, error) {
	hosts, err := List(hostsPath)
	if err != nil {
		return Host{}, false, err
	}
	for _, h := range hosts {
		if strings.EqualFold(h.Alias, alias) {
			return h, true, nil
		}
	}
	return Host{}, false, nil
}
