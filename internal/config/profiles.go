package config

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

// DefaultProfile is the account described by [bitwarden]: the one that
// exists without creating any profile.
const DefaultProfile = "personal"

// Profile is another Bitwarden account, [profiles.<name>]. It does not
// inherit the vault settings of [bitwarden]: what is left out takes the
// built-in default.
type Profile struct {
	Server       string `toml:"server" json:"server"`
	ItemPrefix   string `toml:"item_prefix" json:"item_prefix"`
	Scope        string `toml:"scope" json:"scope"`
	Organization string `toml:"organization" json:"organization"`
	Collection   string `toml:"collection" json:"collection"`
	DefaultKey   string `toml:"default_key" json:"default_key"` // empty = keys.default_key
}

// ProfileSettings selects the profile used when none is named.
type ProfileSettings struct {
	Default string `toml:"default" json:"default"`
}

// EnvProfile is the environment variable that selects the profile.
func EnvProfile() string { return buildinfo.EnvPrefix() + "PROFILE" }

// profileNameRe keeps names usable as folder and file names everywhere.
var profileNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)

// ValidProfileName reports whether name can be a new profile.
func ValidProfileName(name string) bool {
	return name != DefaultProfile && profileNameRe.MatchString(name)
}

// ProfileNames lists every profile: the default one first, then the rest in
// alphabetical order.
func (c Config) ProfileNames() []string {
	return append([]string{DefaultProfile}, slices.Sorted(maps.Keys(c.Profiles))...)
}

// UnknownProfileError reports a selected profile that is not configured.
type UnknownProfileError struct {
	Name  string
	Known []string
}

func (e *UnknownProfileError) Error() string {
	return fmt.Sprintf("unknown profile %q (known: %s)", e.Name, strings.Join(e.Known, ", "))
}

// prepareProfiles checks the profiles read from the file and fills what they
// leave out.
func (l *Loaded) prepareProfiles(defined func(key ...string) bool) error {
	origin := Origin{Source: SourceFile, Detail: l.Path}
	for name, p := range l.Config.Profiles {
		if !ValidProfileName(name) {
			return &InvalidValueError{Key: "profiles", Value: name, Origin: origin,
				Msg: "a profile name is lowercase letters, digits and dashes, and not " + DefaultProfile}
		}
		if !defined("profiles", name, "item_prefix") {
			p.ItemPrefix = Defaults().Bitwarden.ItemPrefix
		}
		if p.Scope == "" {
			p.Scope = Defaults().Bitwarden.Scope
		}
		if !slices.Contains(scopes, p.Scope) {
			return &InvalidValueError{Key: "profiles." + name + ".scope", Value: p.Scope, Origin: origin, Allowed: scopes}
		}
		l.Config.Profiles[name] = p
	}
	return nil
}

// selectProfile picks the active profile and puts its settings where the
// commands read them, so environment variables and flags still override it.
func (l *Loaded) selectProfile(flag string, getenv func(string) string) error {
	name := flag
	for _, candidate := range []string{getenv(EnvProfile()), l.Config.Profile.Default} {
		if name == "" {
			name = candidate
		}
	}
	if name == "" {
		name = DefaultProfile
	}
	l.Profile = name
	if name == DefaultProfile {
		return nil
	}
	p, ok := l.Config.Profiles[name]
	if !ok {
		return &UnknownProfileError{Name: name, Known: l.Config.ProfileNames()}
	}
	l.Config.ActiveProfile = name
	origin := Origin{Source: SourceFile, Detail: l.Path}
	l.Config.Bitwarden = Bitwarden{Server: p.Server, ItemPrefix: p.ItemPrefix, Scope: p.Scope,
		Organization: p.Organization, Collection: p.Collection}
	for _, key := range []string{"server", "item_prefix", "scope", "organization", "collection"} {
		l.Origins["bitwarden."+key] = origin
	}
	if p.DefaultKey != "" {
		l.Config.Keys.DefaultKey = p.DefaultKey
		l.Origins["keys.default_key"] = origin
	}
	return nil
}
