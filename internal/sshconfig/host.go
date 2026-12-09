package sshconfig

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// Host is one Host section of the hosts file.
type Host struct {
	Alias          string
	HostName       string
	User           string
	Port           int // 0 = not set
	IdentityFile   string
	IdentitiesOnly bool
	PubkeyUnbound  bool // PubkeyAuthentication unbound
	IdentityAgent  string
	// Extra holds the other option lines, kept as written. Replacing a host
	// keeps the extras the user added by hand.
	Extra []string

	// Output only, set by List and Get.
	Managed bool   // the block has this tool's header comment
	Updated string // date of the header comment (YYYY-MM-DD)
}

var headerRE = regexp.MustCompile(`^#\s*(\S+) - administrado por (\S+) \((\d{4}-\d{2}-\d{2})\)\s*$`)

func headerLine(alias string, now time.Time) string {
	return fmt.Sprintf("# %s - administrado por %s (%s)", alias, buildinfo.Name, now.Format("2006-01-02"))
}

// parseHost reads a block back into a Host.
func (d *doc) parseHost(b block) Host {
	_, alias := keyword(d.lines[b.host])
	h := Host{Alias: alias}
	for _, line := range d.lines[b.start:b.host] {
		if m := headerRE.FindStringSubmatch(strings.TrimSpace(line)); m != nil && m[2] == buildinfo.Name {
			h.Managed, h.Updated = true, m[3]
		}
	}
	for _, line := range d.lines[b.host+1 : b.end] {
		kw, arg := keyword(line)
		switch kw {
		case "":
			continue
		case "hostname":
			h.HostName = arg
		case "user":
			h.User = arg
		case "port":
			h.Port, _ = strconv.Atoi(arg)
		case "identityfile":
			h.IdentityFile = arg
		case "identitiesonly":
			h.IdentitiesOnly = strings.EqualFold(arg, "yes")
		case "pubkeyauthentication":
			h.PubkeyUnbound = strings.EqualFold(arg, "unbound")
		case "identityagent":
			h.IdentityAgent = arg
		default:
			h.Extra = append(h.Extra, strings.TrimSpace(line))
		}
	}
	return h
}

// render writes the block of h; header is the comment line above it.
func (h Host) render(header string) []string {
	lines := []string{header, "Host " + h.Alias}
	add := func(key, value string) {
		if value != "" {
			lines = append(lines, "    "+key+" "+value)
		}
	}
	add("HostName", h.HostName)
	add("User", h.User)
	if h.Port != 0 {
		add("Port", strconv.Itoa(h.Port))
	}
	add("IdentityFile", h.IdentityFile)
	if h.IdentitiesOnly {
		add("IdentitiesOnly", "yes")
	}
	add("IdentityAgent", h.IdentityAgent)
	if h.PubkeyUnbound {
		add("PubkeyAuthentication", "unbound")
	}
	for _, e := range h.Extra {
		lines = append(lines, "    "+e)
	}
	return lines
}

// sameSettings tells whether two hosts would render the same options.
func sameSettings(a, b Host) bool {
	a.Managed, b.Managed, a.Updated, b.Updated = false, false, "", ""
	return strings.Join(a.render(""), "\n") == strings.Join(b.render(""), "\n")
}
