package sshconfig

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// n puts the command name in a text written with the NAME placeholder.
func n(s string) string { return strings.ReplaceAll(s, "NAME", buildinfo.Name) }

var (
	day1 = time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	day2 = time.Date(2026, 12, 9, 11, 30, 0, 0, time.UTC)
)

func editorAt(now time.Time) Editor { return Editor{Now: func() time.Time { return now }} }

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func backups(t *testing.T, path string) []string {
	t.Helper()
	m, err := filepath.Glob(path + ".bak-*")
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func hostA() Host {
	return Host{Alias: "alpha", HostName: "alpha.example.com", User: "deploy", Port: 2222,
		IdentityFile: "~/.ssh/alpha.pub", IdentitiesOnly: true, PubkeyUnbound: true}
}

func hostB() Host { return Host{Alias: "beta", HostName: "beta.example.com", User: "root"} }

func TestUpsertCreatesFileWithTheDocumentedBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".ssh", n("NAME"), "hosts.conf")
	change, err := editorAt(day1).Upsert(path, hostA())
	if err != nil || change != Added {
		t.Fatalf("Upsert = %v, %v", change, err)
	}
	want := n("# alpha - administrado por NAME (2026-12-08)\n") +
		"Host alpha\n" +
		"    HostName alpha.example.com\n" +
		"    User deploy\n" +
		"    Port 2222\n" +
		"    IdentityFile ~/.ssh/alpha.pub\n" +
		"    IdentitiesOnly yes\n" +
		"    PubkeyAuthentication unbound\n"
	if got := read(t, path); got != want {
		t.Fatalf("file:\n%s\nwant:\n%s", got, want)
	}
	if runtime.GOOS != "windows" {
		if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
			t.Fatalf("mode %v, want 0600", fi.Mode().Perm())
		}
	}
}

func TestUpsertAgentBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	h := Host{Alias: "gw", HostName: "s.example.com", User: "u", IdentityAgent: `\\.\pipe\openssh-ssh-agent`, PubkeyUnbound: true}
	if _, err := editorAt(day1).Upsert(path, h); err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if !strings.Contains(got, "    IdentityAgent \\\\.\\pipe\\openssh-ssh-agent\n") || strings.Contains(got, "IdentityFile") {
		t.Fatalf("agent block wrong:\n%s", got)
	}
}

func TestUpsertAppendsWithOneBlankLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	for _, h := range []Host{hostA(), hostB()} {
		if _, err := ed.Upsert(path, h); err != nil {
			t.Fatal(err)
		}
	}
	got := read(t, path)
	if strings.Contains(got, "\n\n\n") || !strings.Contains(got, "PubkeyAuthentication unbound\n\n# beta - administrado") {
		t.Fatalf("blank lines wrong:\n%s", got)
	}
}

func TestUpsertIsIdempotentAcrossDays(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	if _, err := editorAt(day1).Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	before := read(t, path)
	change, err := editorAt(day2).Upsert(path, hostA())
	if err != nil || change != Unchanged {
		t.Fatalf("repeat = %v, %v; want Unchanged", change, err)
	}
	if read(t, path) != before {
		t.Fatal("an unchanged upsert rewrote the file")
	}
	if len(backups(t, path)) != 0 {
		t.Fatal("an unchanged upsert made a backup")
	}
}

const handWritten = `# my notes at the top

Host foreign
    HostName foreign.example.com
    ProxyJump bastion

# a note about the next host, written by the user
Host zeta
    HostName zeta.example.com
`

func TestUpsertReplaceKeepsEverythingElse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	if _, err := ed.Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	// A hand-written block follows ours, with its own comment above it.
	write(t, path, read(t, path)+"\n"+handWritten)

	changed := hostA()
	changed.HostName = "new.example.com"
	changed.Port = 0
	change, err := editorAt(day2).Upsert(path, changed)
	if err != nil || change != Replaced {
		t.Fatalf("Upsert = %v, %v; want Replaced", change, err)
	}
	got := read(t, path)
	for _, must := range []string{
		n("# alpha - administrado por NAME (2026-12-09)\n"),
		"    HostName new.example.com\n",
		"# my notes at the top\n",
		"    ProxyJump bastion\n",
		"# a note about the next host, written by the user\nHost zeta\n",
	} {
		if !strings.Contains(got, must) {
			t.Fatalf("missing %q in:\n%s", must, got)
		}
	}
	if strings.Contains(got, "Port 2222") || strings.Contains(got, "alpha.example.com") || strings.Contains(got, "\n\n\n") {
		t.Fatalf("stale or doubled content:\n%s", got)
	}
	if len(backups(t, path)) != 1 {
		t.Fatalf("want one backup, got %v", backups(t, path))
	}
}

func TestUpsertKeepsOptionsAddedByHand(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	if _, err := editorAt(day1).Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	write(t, path, read(t, path)+"    ProxyJump bastion\n")
	changed := hostA()
	changed.User = "other"
	if _, err := editorAt(day1).Upsert(path, changed); err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if !strings.Contains(got, "    ProxyJump bastion\n") || !strings.Contains(got, "User other") || strings.Count(got, "ProxyJump") != 1 {
		t.Fatalf("hand-added option lost or duplicated:\n%s", got)
	}
	again, err := editorAt(day2).Upsert(path, changed)
	if err != nil || again != Unchanged {
		t.Fatalf("repeat = %v, %v; want Unchanged", again, err)
	}
}

func TestUpsertKeepsUserCommentAboveOwnBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	if _, err := editorAt(day1).Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	write(t, path, "# production, ask before touching\n"+read(t, path))
	changed := hostA()
	changed.User = "other"
	if _, err := editorAt(day2).Upsert(path, changed); err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if !strings.HasPrefix(got, n("# production, ask before touching\n# alpha - administrado por NAME (2026-12-09)\nHost alpha\n")) {
		t.Fatalf("comment lost:\n%s", got)
	}
}

func TestUpsertAliasIsCaseInsensitive(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	if _, err := ed.Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	upper := hostA()
	upper.Alias = "ALPHA"
	if _, err := ed.Upsert(path, upper); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); strings.Count(got, "\nHost ")+strings.Count(got[:5], "Host ") != 1 {
		t.Fatalf("two blocks for one alias:\n%s", got)
	}
}

func TestUpsertRejectsBadAliases(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	for _, alias := range []string{"", "two words", "wild*", "a,b", "!neg", "q?"} {
		if _, err := editorAt(day1).Upsert(path, Host{Alias: alias, HostName: "x"}); err == nil {
			t.Fatalf("alias %q accepted", alias)
		}
	}
	if _, err := os.Stat(path); err == nil {
		t.Fatal("a rejected alias created the file")
	}
}

func TestRemove(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	for _, h := range []Host{hostA(), hostB()} {
		if _, err := ed.Upsert(path, h); err != nil {
			t.Fatal(err)
		}
	}
	write(t, path, read(t, path)+"\n"+handWritten)

	if change, err := ed.Remove(path, "beta"); err != nil || change != Removed {
		t.Fatalf("Remove = %v, %v", change, err)
	}
	got := read(t, path)
	if strings.Contains(got, "beta") || strings.Contains(got, "\n\n\n") ||
		!strings.Contains(got, "Host alpha\n") || !strings.Contains(got, "# a note about the next host, written by the user\nHost zeta\n") {
		t.Fatalf("after remove:\n%s", got)
	}
	if change, err := ed.Remove(path, "beta"); err != nil || change != Unchanged {
		t.Fatalf("second Remove = %v, %v; want Unchanged", change, err)
	}
	if change, err := ed.Remove(filepath.Join(t.TempDir(), "none.conf"), "x"); err != nil || change != Unchanged {
		t.Fatalf("Remove on a missing file = %v, %v", change, err)
	}
}

func TestRemoveFirstAndOnlyBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	for _, h := range []Host{hostA(), hostB()} {
		if _, err := ed.Upsert(path, h); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := ed.Remove(path, "alpha"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); !strings.HasPrefix(got, "# beta - administrado") {
		t.Fatalf("leading blank line left:\n%q", got)
	}
	if _, err := ed.Remove(path, "beta"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != "" {
		t.Fatalf("an emptied file must be empty, got %q", got)
	}
}

func TestCRLFAndBOMArePreserved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	crlf := "\xef\xbb\xbf" + strings.ReplaceAll(handWritten, "\n", "\r\n")
	write(t, path, crlf)

	if _, err := editorAt(day1).Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	got := read(t, path)
	if !strings.HasPrefix(got, "\xef\xbb\xbf# my notes") {
		t.Fatalf("BOM lost: %q", got[:12])
	}
	if strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Fatalf("mixed line endings after the edit:\n%q", got)
	}
	if _, err := editorAt(day1).Remove(path, "alpha"); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); got != crlf {
		t.Fatalf("add then remove must give back the original bytes:\n%q\nwant\n%q", got, crlf)
	}
}

func TestNewFileUsesTheDefaultLineEnding(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := Editor{Now: func() time.Time { return day1 }, CRLF: true}
	if _, err := ed.Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	if got := read(t, path); strings.Count(got, "\n") != strings.Count(got, "\r\n") {
		t.Fatalf("a new file on Windows must be CRLF:\n%q", got)
	}
}

func TestList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hosts.conf")
	ed := editorAt(day1)
	if _, err := ed.Upsert(path, hostA()); err != nil {
		t.Fatal(err)
	}
	write(t, path, read(t, path)+"\n"+handWritten+"\nHost *\n    ServerAliveInterval 30\n")
	hosts, err := List(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(hosts) != 3 {
		t.Fatalf("hosts = %+v, want alpha, foreign and zeta (no wildcards)", hosts)
	}
	a := hosts[0]
	if a.Alias != "alpha" || a.HostName != "alpha.example.com" || a.User != "deploy" || a.Port != 2222 ||
		a.IdentityFile != "~/.ssh/alpha.pub" || !a.IdentitiesOnly || !a.PubkeyUnbound || !a.Managed || a.Updated != "2026-12-08" {
		t.Fatalf("alpha = %+v", a)
	}
	for _, h := range hosts {
		if h.Alias == "foreign" && (h.Managed || len(h.Extra) != 1 || h.Extra[0] != "ProxyJump bastion") {
			t.Fatalf("foreign = %+v", h)
		}
	}
	none, err := List(filepath.Join(t.TempDir(), "missing.conf"))
	if err != nil || none != nil {
		t.Fatalf("List of a missing file = %v, %v", none, err)
	}
	if h, ok, _ := Get(path, "ALPHA"); !ok || h.Alias != "alpha" {
		t.Fatalf("Get = %+v, %v", h, ok)
	}
}

var include = n("Include ~/.ssh/NAME/hosts.conf")

func TestEnsureIncludeOnANewFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".ssh", "config")
	change, err := editorAt(day1).EnsureInclude(path, IncludeTarget())
	if err != nil || change != Added {
		t.Fatalf("EnsureInclude = %v, %v", change, err)
	}
	want := n("# >>> NAME >>>\n") + include + n("\n# <<< NAME <<<\n")
	if got := read(t, path); got != want {
		t.Fatalf("config:\n%s\nwant:\n%s", got, want)
	}
}

func TestEnsureIncludeGoesFirstAndKeepsTheRest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	original := "Host old\n    HostName old.example.com\n\nHost *\n    ServerAliveInterval 30\n"
	write(t, path, original)

	change, err := editorAt(day1).EnsureInclude(path, IncludeTarget())
	if err != nil || change != Added {
		t.Fatalf("EnsureInclude = %v, %v", change, err)
	}
	got := read(t, path)
	if !strings.HasPrefix(got, n("# >>> NAME >>>\n")+include+n("\n# <<< NAME <<<\n\nHost old\n")) || !strings.HasSuffix(got, original) {
		t.Fatalf("config:\n%s", got)
	}
	if b := backups(t, path); len(b) != 1 || read(t, b[0]) != original {
		t.Fatalf("backup wrong: %v", b)
	}

	again, err := editorAt(day2).EnsureInclude(path, IncludeTarget())
	if err != nil || again != Unchanged {
		t.Fatalf("repeat = %v, %v; want Unchanged", again, err)
	}
	if read(t, path) != got || len(backups(t, path)) != 1 {
		t.Fatal("an unchanged EnsureInclude touched the file")
	}
}

func TestEnsureIncludeMovesAMisplacedBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	write(t, path, n("Host a\n    User x\n\n# >>> NAME >>>\nInclude /somewhere/else.conf\n# <<< NAME <<<\n\nHost b\n    User y\n"))
	change, err := editorAt(day1).EnsureInclude(path, IncludeTarget())
	if err != nil || change != Replaced {
		t.Fatalf("EnsureInclude = %v, %v; want Replaced", change, err)
	}
	want := n("# >>> NAME >>>\n") + include + n("\n# <<< NAME <<<\n\nHost a\n    User x\n\nHost b\n    User y\n")
	if got := read(t, path); got != want {
		t.Fatalf("config:\n%s\nwant:\n%s", got, want)
	}
}

func TestEnsureIncludeRefusesAnUnclosedBlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	original := n("# >>> NAME >>>\nInclude x\nHost a\n")
	write(t, path, original)
	if _, err := editorAt(day1).EnsureInclude(path, IncludeTarget()); err == nil {
		t.Fatal("an unclosed block must be an error")
	}
	if read(t, path) != original {
		t.Fatal("the file was modified despite the error")
	}
}

func TestEnsureIncludeCRLFAndBOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config")
	write(t, path, "\xef\xbb\xbfHost a\r\n    User x\r\n")
	if _, err := editorAt(day1).EnsureInclude(path, IncludeTarget()); err != nil {
		t.Fatal(err)
	}
	want := n("\xef\xbb\xbf# >>> NAME >>>\r\n") + include + n("\r\n# <<< NAME <<<\r\n\r\nHost a\r\n    User x\r\n")
	if got := read(t, path); got != want {
		t.Fatalf("config:\n%q\nwant:\n%q", got, want)
	}
}

func TestEditsFollowASymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", "ssh_config")
	write(t, target, "Host a\n    User x\n")
	link := filepath.Join(dir, ".ssh", "config")
	if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := editorAt(day1).EnsureInclude(link, IncludeTarget()); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the symlink was replaced by a file: %v %v", fi, err)
	}
	if !strings.HasPrefix(read(t, target), n("# >>> NAME >>>")) {
		t.Fatal("the target of the link was not edited")
	}
}

// TestSSHReadsTheResult checks the generated config with the real ssh: -G
// prints the values it would use for the alias.
func TestSSHReadsTheResult(t *testing.T) {
	ssh, err := exec.LookPath("ssh")
	if err != nil {
		t.Skip("ssh not installed")
	}
	dir := t.TempDir()
	hosts := filepath.Join(dir, n("NAME"), "hosts.conf")
	config := filepath.Join(dir, "config")
	ed := editorAt(day1)
	// ssh expands "~" from the passwd database, not $HOME: use a real path.
	if _, err := ed.EnsureInclude(config, hosts); err != nil {
		t.Fatal(err)
	}
	if _, err := ed.Upsert(hosts, hostA()); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command(ssh, "-G", "-F", config, "alpha").CombinedOutput() //nolint:gosec // test: ssh and a temp config
	if err != nil {
		t.Fatalf("ssh -G: %v\n%s", err, out)
	}
	got := strings.ReplaceAll(string(out), "\r\n", "\n") // ssh.exe prints CRLF
	for _, want := range []string{"hostname alpha.example.com\n", "user deploy\n", "port 2222\n", "identitiesonly yes\n", "pubkeyauthentication unbound\n", "alpha.pub"} {
		if !strings.Contains(got, want) {
			t.Fatalf("ssh -G alpha lacks %q:\n%s", want, got)
		}
	}
}
