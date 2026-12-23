// Package config loads the configuration from defaults, the TOML file,
// environment variables and flags, in increasing order of precedence, and
// remembers where each effective value came from.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BurntSushi/toml"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
)

// FileName is the name of the configuration file inside the config folder.
const FileName = "config.toml"

// Config is the configuration of the command (PLAN.md, section 9.5).
type Config struct {
	Bitwarden Bitwarden       `toml:"bitwarden" json:"bitwarden"`
	Keys      Keys            `toml:"keys" json:"keys"`
	Export    Export          `toml:"export" json:"export"`
	Session   Session         `toml:"session" json:"session"`
	SSH       SSH             `toml:"ssh" json:"ssh"`
	Agent     Agent           `toml:"agent" json:"agent"`
	Profile   ProfileSettings `toml:"profile" json:"profile"`
	UI        UI              `toml:"ui" json:"ui"`
	// Profiles are the accounts besides the default one (see profiles.go).
	Profiles map[string]Profile `toml:"profiles" json:"profiles,omitempty"`
	// ActiveProfile is the profile applied to this configuration; empty (or
	// DefaultProfile) is the default account.
	ActiveProfile string `toml:"-" json:"-"`
}

// UI holds the settings of how the program talks to you.
type UI struct {
	// Language is "en" or "es"; empty follows the system.
	Language string `toml:"language" json:"language"`
}

// Languages are the values of ui.language.
var Languages = []string{"en", "es"}

// Bitwarden holds the vault settings.
type Bitwarden struct {
	Server       string `toml:"server" json:"server"`
	ItemPrefix   string `toml:"item_prefix" json:"item_prefix"`
	Scope        string `toml:"scope" json:"scope"`
	Organization string `toml:"organization" json:"organization"`
	Collection   string `toml:"collection" json:"collection"`
}

// Keys holds the key management settings.
type Keys struct {
	DefaultKey string   `toml:"default_key" json:"default_key"`
	PubDirs    []string `toml:"pub_dirs" json:"pub_dirs"`
	ImportDir  string   `toml:"import_dir" json:"import_dir"`
}

// Export holds the defaults of "keys export".
type Export struct {
	Format     string `toml:"format" json:"format"`
	PPKVersion int    `toml:"ppk_version" json:"ppk_version"`
}

// Session holds the bw session cache settings.
type Session struct {
	Cache bool `toml:"cache" json:"cache"`
}

// SSH holds the settings of the generated SSH config.
type SSH struct {
	PubkeyUnbound bool `toml:"pubkey_unbound" json:"pubkey_unbound"`
}

// Agent holds the SSH agent settings.
type Agent struct {
	Socket string `toml:"socket" json:"socket"`
}

// Defaults returns the built-in configuration.
func Defaults() Config {
	return Config{
		Bitwarden: Bitwarden{ItemPrefix: "SSH - ", Scope: "personal"},
		Keys:      Keys{DefaultKey: "id_ed25519", PubDirs: []string{"auto"}},
		Export:    Export{Format: "openssh", PPKVersion: 3},
		Session:   Session{Cache: true},
		SSH:       SSH{PubkeyUnbound: false},
		Agent:     Agent{Socket: "auto"},
	}
}

// scopes are the values of bitwarden.scope.
var scopes = []string{"personal", "org", "all"}

// Source tells where an effective value came from.
type Source string

// Sources, from lowest to highest precedence.
const (
	SourceDefault Source = "default"
	SourceFile    Source = "file"
	SourceEnv     Source = "env"
	SourceFlag    Source = "flag"
)

// Origin is the source of a value plus its detail: the file path, the
// environment variable or the flag.
type Origin struct {
	Source Source `json:"source"`
	Detail string `json:"detail,omitempty"`
}

// Override is a value given by a command-line flag.
type Override struct {
	Key   string // dotted key, e.g. "bitwarden.scope"
	Value string
	Flag  string // e.g. "--scope"
}

// Options controls Load.
type Options struct {
	// Path is the configuration file. A missing file means defaults.
	Path string
	// Getenv reads environment variables; nil means os.Getenv.
	Getenv func(string) string
	// Flags are the values given on the command line.
	Flags []Override
	// Profile is the profile named on the command line; empty selects the
	// one of the environment or the file.
	Profile string
}

// Loaded is the effective configuration and the origin of every key.
type Loaded struct {
	Config     Config
	Path       string
	FileExists bool
	Origins    map[string]Origin
	// Profile is the active profile, already applied to Config.
	Profile string
}

// ParseError reports an invalid configuration file.
type ParseError struct {
	Path string
	Line int // 0 when unknown
	Msg  string
}

func (e *ParseError) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("%s, line %d: %s", e.Path, e.Line, e.Msg)
	}
	return fmt.Sprintf("%s: %s", e.Path, e.Msg)
}

// InvalidValueError reports a value that cannot be used for its key.
type InvalidValueError struct {
	Key     string
	Value   string
	Origin  Origin
	Allowed []string // empty when the problem is the type
	Msg     string
}

func (e *InvalidValueError) Error() string {
	if len(e.Allowed) > 0 {
		return fmt.Sprintf("invalid value %q for %s (%s): allowed %s", e.Value, e.Key, e.Origin.Source, strings.Join(e.Allowed, ", "))
	}
	return fmt.Sprintf("invalid value %q for %s (%s): %s", e.Value, e.Key, e.Origin.Source, e.Msg)
}

// UnknownKeyError reports a key that does not exist.
type UnknownKeyError struct {
	Key    string
	Origin Origin
}

func (e *UnknownKeyError) Error() string {
	return fmt.Sprintf("unknown configuration key %q (%s %s)", e.Key, e.Origin.Source, e.Origin.Detail)
}

// EnvVar is the environment variable that sets key,
// e.g. "bitwarden.scope" -> "BWKEYSSH_BITWARDEN_SCOPE".
func EnvVar(key string) string {
	return buildinfo.EnvPrefix() + strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
}

// EnvConfigPath is the environment variable that points to the config file.
func EnvConfigPath() string { return buildinfo.EnvPrefix() + "CONFIG" }

// EnvNoSessionCache disables the session cache when set to a true value.
func EnvNoSessionCache() string { return buildinfo.EnvPrefix() + "NO_SESSION_CACHE" }

// ResolvePath picks the config file: the --config flag, then the
// environment variable, then config.toml inside configDir.
func ResolvePath(flag string, getenv func(string) string, configDir string) string {
	if flag != "" {
		return flag
	}
	if getenv == nil {
		getenv = os.Getenv
	}
	if p := getenv(EnvConfigPath()); p != "" {
		return p
	}
	return filepath.Join(configDir, FileName)
}

// AllKeys returns every configuration key in file order.
func AllKeys() []string {
	fields := leaves(reflect.ValueOf(&Config{}).Elem())
	keys := make([]string, len(fields))
	for i, f := range fields {
		keys[i] = f.key
	}
	return keys
}

// Load builds the effective configuration.
func Load(opts Options) (*Loaded, error) {
	getenv := opts.Getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	l := &Loaded{Config: Defaults(), Path: opts.Path, Origins: map[string]Origin{}}
	fields := leaves(reflect.ValueOf(&l.Config).Elem())
	byKey := map[string]leaf{}
	for _, f := range fields {
		l.Origins[f.key] = Origin{Source: SourceDefault}
		byKey[f.key] = f
	}

	if err := l.loadFile(fields); err != nil {
		return nil, err
	}
	if err := l.selectProfile(opts.Profile, getenv); err != nil {
		return nil, err
	}

	for _, f := range fields {
		name := EnvVar(f.key)
		if raw, ok := lookup(getenv, name); ok {
			if err := l.set(f, raw, Origin{Source: SourceEnv, Detail: name}); err != nil {
				return nil, err
			}
		}
	}
	if raw, ok := lookup(getenv, EnvNoSessionCache()); ok {
		off, err := strconv.ParseBool(raw)
		origin := Origin{Source: SourceEnv, Detail: EnvNoSessionCache()}
		if err != nil {
			return nil, &InvalidValueError{Key: "session.cache", Value: raw, Origin: origin, Msg: "expected true or false"}
		}
		if off {
			l.Config.Session.Cache = false
			l.Origins["session.cache"] = origin
		}
	}

	for _, o := range opts.Flags {
		f, ok := byKey[o.Key]
		if !ok {
			return nil, &UnknownKeyError{Key: o.Key, Origin: Origin{Source: SourceFlag, Detail: o.Flag}}
		}
		if err := l.set(f, o.Value, Origin{Source: SourceFlag, Detail: o.Flag}); err != nil {
			return nil, err
		}
	}

	if err := l.validate(); err != nil {
		return nil, err
	}
	return l, nil
}

func lookup(getenv func(string) string, name string) (string, bool) {
	v := getenv(name)
	return v, v != ""
}

var decodeErrRe = regexp.MustCompile(`^toml: line (\d+) \(last key "[^"]*"\): (.*)$`)

func (l *Loaded) loadFile(fields []leaf) error {
	if l.Path == "" {
		return nil
	}
	data, err := os.ReadFile(l.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	l.FileExists = true

	fromFile := l.Config
	md, err := toml.Decode(strings.TrimPrefix(string(data), "\ufeff"), &fromFile)
	if err != nil {
		var pe toml.ParseError
		if errors.As(err, &pe) {
			return &ParseError{Path: l.Path, Line: pe.Position.Line, Msg: pe.Message}
		}
		// Type mismatches are plain errors that carry the line in the text.
		if m := decodeErrRe.FindStringSubmatch(err.Error()); m != nil {
			line, _ := strconv.Atoi(m[1])
			return &ParseError{Path: l.Path, Line: line, Msg: m[2]}
		}
		return &ParseError{Path: l.Path, Msg: err.Error()}
	}
	if undecoded := md.Undecoded(); len(undecoded) > 0 {
		return &UnknownKeyError{Key: undecoded[0].String(), Origin: Origin{Source: SourceFile, Detail: l.Path}}
	}
	l.Config = fromFile
	if err := l.prepareProfiles(md.IsDefined); err != nil {
		return err
	}
	for _, f := range fields {
		if md.IsDefined(strings.Split(f.key, ".")...) {
			l.Origins[f.key] = Origin{Source: SourceFile, Detail: l.Path}
		}
	}
	return nil
}

// set parses raw for the field's type and stores it with its origin.
func (l *Loaded) set(f leaf, raw string, origin Origin) error {
	switch f.value.Kind() { //nolint:exhaustive // only the kinds used by Config
	case reflect.String:
		f.value.SetString(raw)
	case reflect.Bool:
		b, err := strconv.ParseBool(raw)
		if err != nil {
			return &InvalidValueError{Key: f.key, Value: raw, Origin: origin, Msg: "expected true or false"}
		}
		f.value.SetBool(b)
	case reflect.Int:
		n, err := strconv.Atoi(raw)
		if err != nil {
			return &InvalidValueError{Key: f.key, Value: raw, Origin: origin, Msg: "expected an integer"}
		}
		f.value.SetInt(int64(n))
	case reflect.Slice:
		var items []string
		for _, s := range strings.Split(raw, ",") {
			if s = strings.TrimSpace(s); s != "" {
				items = append(items, s)
			}
		}
		f.value.Set(reflect.ValueOf(items))
	default:
		return fmt.Errorf("config key %s: unsupported kind %s", f.key, f.value.Kind())
	}
	l.Origins[f.key] = origin
	return nil
}

func (l *Loaded) validate() error {
	c := l.Config
	checks := []struct {
		key     string
		value   string
		allowed []string
	}{
		{"bitwarden.scope", c.Bitwarden.Scope, scopes},
		{"export.format", c.Export.Format, []string{"openssh", "pem", "ppk"}},
		{"export.ppk_version", strconv.Itoa(c.Export.PPKVersion), []string{"2", "3"}},
	}
	if c.UI.Language != "" { // empty follows the system
		checks = append(checks, struct {
			key     string
			value   string
			allowed []string
		}{"ui.language", c.UI.Language, Languages})
	}
	for _, ch := range checks {
		if !slices.Contains(ch.allowed, ch.value) {
			return &InvalidValueError{Key: ch.key, Value: ch.value, Origin: l.Origins[ch.key], Allowed: ch.allowed}
		}
	}
	return nil
}

// Value returns the effective value of key.
func (l *Loaded) Value(key string) (any, bool) {
	for _, f := range leaves(reflect.ValueOf(&l.Config).Elem()) {
		if f.key == key {
			return f.value.Interface(), true
		}
	}
	return nil, false
}

// leaf is one configuration key and its settable value.
type leaf struct {
	key   string
	value reflect.Value
}

// leaves lists the keys of a Config value, "section.key", from TOML tags.
func leaves(cfg reflect.Value) []leaf {
	var out []leaf
	t := cfg.Type()
	for i := range t.NumField() {
		section := t.Field(i).Tag.Get("toml")
		sv := cfg.Field(i)
		st := sv.Type()
		// The profile selection and the profiles are not plain keys: see
		// profiles.go.
		if st.Kind() != reflect.Struct || section == "profile" {
			continue
		}
		for j := range st.NumField() {
			out = append(out, leaf{key: section + "." + st.Field(j).Tag.Get("toml"), value: sv.Field(j)})
		}
	}
	return out
}
