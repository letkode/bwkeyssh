package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/fileutil"
)

var (
	sectionRe = regexp.MustCompile(`^\s*\[([^\[\]]+)\]\s*(#.*)?$`)
	// valueRe splits `key = "value"  # comment` keeping the comment.
	valueRe = regexp.MustCompile(`^(\s*[A-Za-z0-9_-]+\s*=\s*)("(?:[^"\\]|\\.)*"|'[^']*')(\s*(?:#.*)?)$`)
)

// SetKey sets a string key of the config file ("section.key") by editing
// only that line: comments, other keys, CRLF line ends and a BOM are kept.
// It creates the file and its folder when missing, and backs the file up
// before changing it. It reports whether the file changed (writing the
// value it already has is a no-op).
func SetKey(path, key, value string, now time.Time) (bool, error) {
	at := strings.LastIndex(key, ".") // "profiles.acme.server" is in [profiles.acme]
	if at <= 0 || at == len(key)-1 {
		return false, fmt.Errorf("invalid config key %q", key)
	}
	section, name := key[:at], key[at+1:]
	return edit(path, now, func(lines []string) []string {
		return setLine(lines, section, name, quoteTOML(value))
	})
}

// RemoveSection deletes [section] with its keys, editing the file as SetKey
// does. It reports whether the file changed.
func RemoveSection(path, section string, now time.Time) (bool, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return edit(path, now, func(lines []string) []string { return removeSection(lines, section) })
}

// edit rewrites the lines of the config file with change.
func edit(path string, now time.Time, change func([]string) []string) (bool, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the user's config file
	exists := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("read config: %w", err)
	}
	text := string(data)
	bom := ""
	if strings.HasPrefix(text, "\ufeff") {
		bom, text = "\ufeff", strings.TrimPrefix(text, "\ufeff")
	}
	eol := "\n"
	if strings.Contains(text, "\r\n") {
		eol = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 1 && lines[0] == "" {
		lines = nil
	}
	if n := len(lines); n > 0 && lines[n-1] == "" {
		lines = lines[:n-1] // the final line end
	}

	lines = change(lines)
	out := bom
	if len(lines) > 0 {
		out += strings.Join(lines, eol) + eol
	}

	if exists && out == string(data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, fmt.Errorf("create config folder: %w", err)
	}
	mode := fs.FileMode(0o600)
	if exists {
		if fi, err := os.Stat(path); err == nil {
			mode = fi.Mode().Perm()
		}
		if _, err := fileutil.Backup(path, now); err != nil {
			return false, err
		}
	}
	if err := fileutil.WriteAtomic(path, []byte(out), mode); err != nil {
		return false, err
	}
	return true, nil
}

// removeSection drops the header of section and the lines that follow it, up
// to the next header, with the blank line that separated it.
func removeSection(lines []string, section string) []string {
	start, end := -1, len(lines)
	for i, l := range lines {
		m := sectionRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		if start >= 0 {
			end = i
			break
		}
		if strings.TrimSpace(m[1]) == section {
			start = i
		}
	}
	if start < 0 {
		return lines
	}
	if end == len(lines) {
		for start > 0 && strings.TrimSpace(lines[start-1]) == "" {
			start--
		}
	}
	return append(lines[:start:start], lines[end:]...)
}

// setLine replaces, inserts or appends `name = quoted` inside [section].
func setLine(lines []string, section, name, quoted string) []string {
	keyRe := regexp.MustCompile(`^\s*` + regexp.QuoteMeta(name) + `\s*=`)
	start, end := -1, len(lines) // section body is lines[start+1:end]
	for i, l := range lines {
		if m := sectionRe.FindStringSubmatch(l); m != nil {
			switch {
			case start >= 0:
				end = i
			case strings.TrimSpace(m[1]) == section:
				start = i
			}
			if start >= 0 && end != len(lines) {
				break
			}
		}
	}
	if start < 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		return append(lines, "["+section+"]", name+" = "+quoted)
	}
	for i := start + 1; i < end; i++ {
		if !keyRe.MatchString(lines[i]) {
			continue
		}
		if m := valueRe.FindStringSubmatch(lines[i]); m != nil {
			lines[i] = m[1] + quoted + m[3]
		} else {
			lines[i] = name + " = " + quoted
		}
		return lines
	}
	// Insert after the last non-blank line of the section.
	at := end
	for at > start+1 && strings.TrimSpace(lines[at-1]) == "" {
		at--
	}
	lines = append(lines, "")
	copy(lines[at+1:], lines[at:])
	lines[at] = name + " = " + quoted
	return lines
}

// quoteTOML writes s as a TOML basic string.
func quoteTOML(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"':
			b.WriteString(`\"`)
		case r == '\\':
			b.WriteString(`\\`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}
