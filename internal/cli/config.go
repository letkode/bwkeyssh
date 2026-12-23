package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/cli-kit/i18n"
)

func newConfigCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "config",
		Short:   msg.T("config.shows_the_configuration_and_where"),
		Example: "  " + name + " config show\n  " + name + " config show --json\n  " + name + " config path",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:     "show",
			Short:   msg.T("config.shows_the_effective_value_of_2"),
			Long:    fmt.Sprintf(msg.T("config.shows_the_effective_value_of"), buildinfo.EnvPrefix()),
			Example: "  " + name + " config show\n  " + config.EnvVar("bitwarden.scope") + "=org " + name + " config show --json",
			Args:    noArgs,
			RunE: func(_ *cobra.Command, _ []string) error {
				l, err := a.loadConfig(nil)
				if err != nil {
					return err
				}
				if a.opts.JSON {
					return writeConfigJSON(a.stdout, l)
				}
				return writeConfigText(a.stdout, l)
			},
		},
		a.newConfigSetCmd(),
		&cobra.Command{
			Use:     "path",
			Short:   msg.T("config.shows_the_path_of_the"),
			Example: fmt.Sprintf(msg.T("config.s_config_path_s_config"), name, name),
			Args:    noArgs,
			RunE: func(_ *cobra.Command, _ []string) error {
				path, err := a.configPath()
				if err != nil {
					return err
				}
				if a.opts.JSON {
					_, statErr := os.Stat(path)
					return writeJSON(a.stdout, map[string]any{"path": path, "exists": statErr == nil})
				}
				_, err = fmt.Fprintln(a.stdout, path)
				return err
			},
		},
	)
	return cmd
}

// configPath resolves the configuration file from --config, the
// environment or the platform's config folder.
func (a *app) configPath() (string, error) {
	if a.opts.ConfigPath != "" {
		return a.opts.ConfigPath, nil
	}
	p, err := a.platform()
	if err != nil {
		return "", fmt.Errorf("detect platform: %w", err)
	}
	return config.ResolvePath("", a.getenv, p.ConfigDir()), nil
}

// loadConfig loads the effective configuration and turns its errors into
// messages for the user.
func (a *app) loadConfig(flags []config.Override) (*config.Loaded, error) {
	path, err := a.configPath()
	if err != nil {
		return nil, err
	}
	l, err := config.Load(config.Options{Path: path, Getenv: a.getenv, Flags: flags, Profile: a.opts.Profile})
	if err != nil {
		return nil, a.profileError(configUserError(err), err)
	}
	return l, nil
}

// profileError explains a profile that does not exist; other errors keep the
// message already built.
func (a *app) profileError(fallback, err error) error {
	var unknown *config.UnknownProfileError
	if !errors.As(err, &unknown) {
		return fallback
	}
	code := ui.ExitError
	if a.opts.Profile != "" {
		code = ui.ExitUsage
	}
	return &ui.UserError{
		Msg:  fmt.Sprintf(msg.T("config.there_is_no_profile_called"), unknown.Name),
		Hint: fmt.Sprintf(msg.T("config.profiles_s"), strings.Join(unknown.Known, ", ")),
		Code: code, Err: err,
	}
}

func configUserError(err error) error {
	var (
		pe *config.ParseError
		ue *config.UnknownKeyError
		ie *config.InvalidValueError
	)
	switch {
	case errors.As(err, &pe):
		where := pe.Path
		if pe.Line > 0 {
			where = fmt.Sprintf(msg.T("config.s_line_d"), pe.Path, pe.Line)
		}
		return &ui.UserError{
			Msg:  fmt.Sprintf(msg.T("config.the_configuration_file_is_not"), where, pe.Msg),
			Hint: msg.T("config.fix_it_or_delete_it"),
			Code: ui.ExitError,
		}
	case errors.As(err, &ue):
		return &ui.UserError{
			Msg:  fmt.Sprintf(msg.T("config.unknown_configuration_key_q_s"), ue.Key, originText(ue.Origin)),
			Hint: fmt.Sprintf(msg.T("config.the_valid_keys_are_s"), strings.Join(config.AllKeys(), ", ")),
			Code: codeFor(ue.Origin),
		}
	case errors.As(err, &ie):
		text := fmt.Sprintf(msg.T("config.invalid_value_q_for_s"), ie.Value, ie.Key, originText(ie.Origin))
		hint := ""
		if len(ie.Allowed) > 0 {
			hint = fmt.Sprintf(msg.T("config.allowed_values_s"), strings.Join(ie.Allowed, ", "))
		} else {
			hint = map[string]string{
				"expected true or false": msg.T("config.use_true_or_false"),
				"expected an integer":    msg.T("config.use_a_whole_number"),
			}[ie.Msg]
		}
		return &ui.UserError{Msg: text, Hint: hint, Code: codeFor(ie.Origin)}
	default:
		return fmt.Errorf("load config: %w", err)
	}
}

// codeFor makes a bad flag value a usage error (exit code 2).
func codeFor(o config.Origin) int {
	if o.Source == config.SourceFlag {
		return ui.ExitUsage
	}
	return ui.ExitError
}

func originText(o config.Origin) string {
	switch o.Source {
	case config.SourceFile:
		return fmt.Sprintf(msg.T("config.file_s"), o.Detail)
	case config.SourceEnv:
		return fmt.Sprintf(msg.T("config.variable_s"), o.Detail)
	case config.SourceFlag:
		return fmt.Sprintf(msg.T("config.option_s"), o.Detail)
	default:
		return msg.T("config.default")
	}
}

func writeConfigText(w io.Writer, l *config.Loaded) error {
	state := ""
	if !l.FileExists {
		state = msg.T("config.it_does_not_exist_the")
	}
	if _, err := fmt.Fprintf(w, msg.T("config.file_s_s_profile_s"), l.Path, state, l.Profile); err != nil {
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, key := range config.AllKeys() {
		v, _ := l.Value(key)
		if _, err := fmt.Fprintf(tw, "%s\t= %s\t%s\n", key, formatValue(v), originText(l.Origins[key])); err != nil {
			return err
		}
	}
	return tw.Flush()
}

// formatValue writes a value as it would appear in config.toml.
func formatValue(v any) string {
	switch x := v.(type) {
	case string:
		return fmt.Sprintf("%q", x)
	case []string:
		quoted := make([]string, len(x))
		for i, s := range x {
			quoted[i] = fmt.Sprintf("%q", s)
		}
		return "[" + strings.Join(quoted, ", ") + "]"
	default:
		return fmt.Sprint(x)
	}
}

type configValueJSON struct {
	Key    string `json:"key"`
	Value  any    `json:"value"`
	Source string `json:"source"`
	Detail string `json:"detail,omitempty"`
}

func writeConfigJSON(w io.Writer, l *config.Loaded) error {
	values := make([]configValueJSON, 0, len(config.AllKeys()))
	for _, key := range config.AllKeys() {
		v, _ := l.Value(key)
		o := l.Origins[key]
		values = append(values, configValueJSON{Key: key, Value: v, Source: string(o.Source), Detail: o.Detail})
	}
	return writeJSON(w, map[string]any{"path": l.Path, "exists": l.FileExists, "profile": l.Profile, "values": values})
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// newConfigSetCmd changes ui.language, the only key that can be set from the command line for now.
func (a *app) newConfigSetCmd() *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:     "set <key> <value>",
		Short:   msg.T("config.set_short"),
		Long:    msg.T("config.set_long"),
		Example: fmt.Sprintf(msg.T("config.set_example"), name, name),
		Args:    cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 2 {
				return ui.UsageError(helpHint(cmd), "%s", msg.T("config.set_needs_two"))
			}
			if args[0] != "ui.language" {
				return ui.UsageError(msg.T("config.set_only_language"), msg.T("config.set_unsupported_key"), args[0])
			}
			lang, ok := i18n.Parse(args[1])
			if !ok {
				return ui.UsageError(msg.T("config.set_use_en_or_es"), msg.T("config.set_invalid_language"), args[1])
			}
			path, err := a.configPath()
			if err != nil {
				return err
			}
			changed, err := config.SetKey(path, args[0], string(lang), a.now())
			if err != nil {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("config.could_not_save_the_configuration"), err), Code: ui.ExitError, Err: err}
			}
			text := msg.T("config.set_saved")
			if !changed {
				text = msg.T("config.set_unchanged")
			}
			_, err = fmt.Fprintf(a.stdout, text, lang, path)
			return err
		},
	}
}
