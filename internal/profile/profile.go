// Package profile edits blocks between "# >>> name >>>" and "# <<< name <<<"
// marks in shell profiles, leaving the rest of the file as it was.
package profile

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/fileutil"
)

const utf8BOM = "\xef\xbb\xbf"

type file struct {
	path    string // symlinks resolved
	lines   []string
	bom     string
	eol     string
	mode    fs.FileMode
	existed bool
}

// Editor edits profiles. The zero value works.
type Editor struct {
	// Now stamps backups; time.Now when nil.
	Now func() time.Time
	// CRLF is the line ending of new files (Windows).
	CRLF bool
}

func (e Editor) load(path string) (*file, error) {
	f := &file{path: path, eol: "\n", mode: 0o644}
	if e.CRLF {
		f.eol = "\r\n"
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		f.path = resolved
	}
	data, err := os.ReadFile(f.path) //nolint:gosec // a profile of the user
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	info, err := os.Stat(f.path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	f.existed, f.mode = true, info.Mode().Perm()
	if bytes.HasPrefix(data, []byte(utf8BOM)) {
		f.bom, data = utf8BOM, data[len(utf8BOM):]
	}
	text := string(data)
	if lf := strings.Count(text, "\n"); lf > 0 {
		f.eol = "\n"
		if strings.Count(text, "\r\n")*2 >= lf {
			f.eol = "\r\n"
		}
	}
	if text = strings.TrimSuffix(text, "\n"); text != "" || len(data) > 0 {
		for line := range strings.SplitSeq(text, "\n") {
			f.lines = append(f.lines, strings.TrimSuffix(line, "\r"))
		}
	}
	return f, nil
}

func (e Editor) save(f *file) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(f.path), err)
	}
	if f.existed {
		now := time.Now
		if e.Now != nil {
			now = e.Now
		}
		if _, err := fileutil.Backup(f.path, now()); err != nil {
			return err
		}
	}
	content := f.bom
	if len(f.lines) > 0 {
		content += strings.Join(f.lines, f.eol) + f.eol
	}
	return fileutil.WriteAtomic(f.path, []byte(content), f.mode)
}

func marks(name string) (begin, end string) {
	return "# >>> " + name + " >>>", "# <<< " + name + " <<<"
}

// find returns the span lines[from:to] of the block, marks included, or
// from = -1 when there is none.
func (f *file) find(name string) (from, to int, err error) {
	begin, end := marks(name)
	from = slices.IndexFunc(f.lines, func(l string) bool { return strings.TrimSpace(l) == begin })
	if from < 0 {
		return -1, -1, nil
	}
	n := slices.IndexFunc(f.lines[from:], func(l string) bool { return strings.TrimSpace(l) == end })
	if n < 0 {
		return -1, -1, fmt.Errorf("%s: block %q has no closing mark; fix it by hand", f.path, begin)
	}
	return from, from + n + 1, nil
}

// Upsert leaves one block name with body in path: replaced where it is, or
// added at the end. It reports whether the file changed.
func (e Editor) Upsert(path, name string, body []string) (bool, error) {
	f, err := e.load(path)
	if err != nil {
		return false, err
	}
	from, to, err := f.find(name)
	if err != nil {
		return false, err
	}
	begin, end := marks(name)
	block := slices.Concat([]string{begin}, body, []string{end})
	if from >= 0 {
		if slices.Equal(f.lines[from:to], block) {
			return false, nil
		}
		f.lines = slices.Concat(f.lines[:from], block, f.lines[to:])
	} else {
		if len(f.lines) > 0 && strings.TrimSpace(f.lines[len(f.lines)-1]) != "" {
			f.lines = append(f.lines, "")
		}
		f.lines = append(f.lines, block...)
	}
	return true, e.save(f)
}

// Remove deletes the block name, with the blank line before it. It reports
// whether there was one.
func (e Editor) Remove(path, name string) (bool, error) {
	f, err := e.load(path)
	if err != nil {
		return false, err
	}
	from, to, err := f.find(name)
	if err != nil || from < 0 {
		return false, err
	}
	switch {
	case from > 0 && strings.TrimSpace(f.lines[from-1]) == "":
		from--
	case from == 0 && to < len(f.lines) && strings.TrimSpace(f.lines[to]) == "":
		to++
	}
	f.lines = slices.Concat(f.lines[:from], f.lines[to:])
	return true, e.save(f)
}

// Block returns the lines inside the block name of path.
func Block(path, name string) ([]string, bool, error) {
	f, err := Editor{}.load(path)
	if err != nil {
		return nil, false, err
	}
	from, to, err := f.find(name)
	if err != nil || from < 0 {
		return nil, false, err
	}
	return slices.Clone(f.lines[from+1 : to-1]), true, nil
}
