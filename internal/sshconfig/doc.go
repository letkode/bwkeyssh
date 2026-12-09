package sshconfig

import (
	"bytes"
	"strings"
)

// doc is an ssh_config file as lines, remembering how to write it back
// byte-compatible with what was read: BOM and line ending.
type doc struct {
	bom   string
	eol   string
	lines []string
}

const utf8BOM = "\xef\xbb\xbf"

// parseDoc splits data into lines. CRLF is kept when most line endings are
// CRLF; defaultEOL is used when the file has none.
func parseDoc(data []byte, defaultEOL string) *doc {
	d := &doc{eol: defaultEOL}
	if bytes.HasPrefix(data, []byte(utf8BOM)) {
		d.bom = utf8BOM
		data = data[len(utf8BOM):]
	}
	text := string(data)
	if crlf, lf := strings.Count(text, "\r\n"), strings.Count(text, "\n"); lf > 0 {
		d.eol = "\n"
		if crlf*2 >= lf {
			d.eol = "\r\n"
		}
	}
	if text == "" {
		return d
	}
	text = strings.TrimSuffix(text, "\n")
	for line := range strings.SplitSeq(text, "\n") {
		d.lines = append(d.lines, strings.TrimSuffix(line, "\r"))
	}
	return d
}

func (d *doc) bytes() []byte {
	if len(d.lines) == 0 {
		return []byte(d.bom)
	}
	return []byte(d.bom + strings.Join(d.lines, d.eol) + d.eol)
}

func isBlank(line string) bool   { return strings.TrimSpace(line) == "" }
func isComment(line string) bool { return strings.HasPrefix(strings.TrimSpace(line), "#") }

// keyword returns the lowercased directive and its argument text of an
// ssh_config line ("Key value" or "Key=value"). Blank lines and comments
// have no keyword.
func keyword(line string) (kw, arg string) {
	t := strings.TrimSpace(line)
	if t == "" || t[0] == '#' {
		return "", ""
	}
	i := strings.IndexAny(t, " \t=")
	if i < 0 {
		return strings.ToLower(t), ""
	}
	kw = strings.ToLower(t[:i])
	arg = strings.TrimSpace(strings.TrimLeft(t[i:], " \t"))
	arg = strings.TrimSpace(strings.TrimPrefix(arg, "="))
	return kw, arg
}

// block is the span lines[start:end] of one Host or Match section: the
// comment lines directly above it, the Host line, and its options.
type block struct {
	start, host, end int
	alias            string
	isHost           bool
}

// blocks finds every Host/Match section. Comments directly above a section
// belong to it; blank lines and loose comments between sections belong to no
// block, so editing one block never touches its neighbours.
func (d *doc) blocks() []block {
	var hostLines []int
	for i, line := range d.lines {
		if kw, _ := keyword(line); kw == "host" || kw == "match" {
			hostLines = append(hostLines, i)
		}
	}
	out := make([]block, 0, len(hostLines))
	prevHost := -1
	for _, h := range hostLines {
		start := h
		for start-1 > prevHost && isComment(d.lines[start-1]) {
			start--
		}
		kw, arg := keyword(d.lines[h])
		b := block{start: start, host: h, isHost: kw == "host"}
		if b.isHost {
			b.alias = arg
		}
		out = append(out, b)
		prevHost = h
	}
	for i := range out {
		limit := len(d.lines)
		if i+1 < len(out) {
			limit = out[i+1].start
		}
		// The body ends at its last option: blank lines and comments after
		// it belong to no block and are never edited.
		end := out[i].host + 1
		for j := end; j < limit; j++ {
			if kw, _ := keyword(d.lines[j]); kw != "" {
				end = j + 1
			}
		}
		out[i].end = end
	}
	return out
}

// splice replaces lines[from:to] with repl.
func (d *doc) splice(from, to int, repl []string) {
	lines := make([]string, 0, len(d.lines)-(to-from)+len(repl))
	lines = append(lines, d.lines[:from]...)
	lines = append(lines, repl...)
	lines = append(lines, d.lines[to:]...)
	d.lines = lines
}

// tidy removes the blank lines that an edit left doubled or at the edges of
// the file, only around the position of the edit.
func (d *doc) tidy(at int) {
	at = max(0, min(at, len(d.lines)))
	for at < len(d.lines) && at > 0 && isBlank(d.lines[at]) && isBlank(d.lines[at-1]) {
		d.splice(at, at+1, nil)
	}
	for len(d.lines) > 0 && isBlank(d.lines[0]) {
		d.splice(0, 1, nil)
	}
	for len(d.lines) > 0 && isBlank(d.lines[len(d.lines)-1]) {
		d.splice(len(d.lines)-1, len(d.lines), nil)
	}
}
