package cli

import (
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
)

// profileSSHDir is where the .pub files of a profile live inside an .ssh
// folder; the default account ("") keeps them in the folder itself.
func profileSSHDir(sshDir, profile string) string {
	if profile == "" {
		return sshDir
	}
	return filepath.Join(sshDir, buildinfo.Name, profile)
}

// identityFor is the IdentityFile of a key, relative to the user's home so
// the same text works in WSL and in Windows.
func identityFor(profile, key string) string {
	if profile == "" {
		return "~/.ssh/" + key + ".pub"
	}
	return "~/.ssh/" + buildinfo.Name + "/" + profile + "/" + key + ".pub"
}

// identityPath is the file an IdentityFile line refers to inside sshDir.
func identityPath(sshDir, identityFile string) string {
	if rest, ok := strings.CutPrefix(strings.ReplaceAll(identityFile, `\`, "/"), "~/.ssh/"); ok {
		return filepath.Join(sshDir, filepath.FromSlash(rest))
	}
	return filepath.Join(sshDir, keyOf(identityFile)+".pub")
}

// agentOffers reports whether the agent holds the key of a .pub file. A file
// that cannot be read counts as offered: that problem is reported elsewhere.
func agentOffers(r agent.Result, pubPath string) bool {
	data, err := os.ReadFile(pubPath) //nolint:gosec // a .pub in the user's .ssh folder
	if err != nil {
		return true
	}
	pub, _, _, _, err := ssh.ParseAuthorizedKey(data)
	if err != nil {
		return true
	}
	want := ssh.FingerprintSHA256(pub)
	return slices.ContainsFunc(r.Keys, func(k agent.Key) bool { return k.Fingerprint == want })
}

// includeTargets are the Include lines the config needs.
func includeTargets(cfg config.Config) []string {
	targets := []string{sshconfig.IncludeTarget()}
	if len(cfg.Profiles) > 0 {
		targets = append(targets, sshconfig.ProfileIncludeTarget())
	}
	return targets
}

// inProfile is the same ssh folder, pointed at the hosts of a profile.
func (t sshTarget) inProfile(name string) sshTarget {
	if name == config.DefaultProfile {
		name = ""
	}
	t.profile = name
	return t
}

// findHost looks for alias in the hosts of every profile. profile is the
// name of the one that has it, DefaultProfile included.
func findHost(t sshTarget, cfg config.Config, alias string) (h sshconfig.Host, profile string, found bool, err error) {
	if alias == "" {
		return h, "", false, nil
	}
	for _, name := range cfg.ProfileNames() {
		h, found, err = sshconfig.Get(t.inProfile(name).hostsPath(), alias)
		if err != nil || found {
			return h, name, found, err
		}
	}
	return h, "", false, nil
}
