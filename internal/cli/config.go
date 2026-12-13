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

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func newConfigCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "config",
		Short:   "Muestra la configuración y dónde está el archivo",
		Example: "  " + name + " config show\n  " + name + " config show --json\n  " + name + " config path",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	cmd.AddCommand(
		&cobra.Command{
			Use:   "show",
			Short: "Muestra el valor efectivo de cada clave y su origen",
			Long: "Muestra el valor efectivo de cada clave y de dónde sale: valor por defecto, archivo,\n" +
				"variable de entorno (" + buildinfo.EnvPrefix() + "<SECCIÓN>_<CLAVE>) u opción de la línea de comandos.\n" +
				"Precedencia: opciones > entorno > archivo > valores por defecto.",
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
		&cobra.Command{
			Use:     "path",
			Short:   "Muestra la ruta del archivo de configuración",
			Example: "  " + name + " config path\n  " + name + " --config ./otra.toml config path",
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
		Msg:  fmt.Sprintf("no hay un perfil llamado %q", unknown.Name),
		Hint: "perfiles: " + strings.Join(unknown.Known, ", "),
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
			where = fmt.Sprintf("%s, línea %d", pe.Path, pe.Line)
		}
		return &ui.UserError{
			Msg:  fmt.Sprintf("el archivo de configuración no es válido (%s): %s", where, pe.Msg),
			Hint: "corrígelo, o bórralo para usar los valores por defecto",
			Code: ui.ExitError,
		}
	case errors.As(err, &ue):
		return &ui.UserError{
			Msg:  fmt.Sprintf("clave de configuración desconocida %q (%s)", ue.Key, originText(ue.Origin)),
			Hint: "las claves válidas son: " + strings.Join(config.AllKeys(), ", "),
			Code: codeFor(ue.Origin),
		}
	case errors.As(err, &ie):
		msg := fmt.Sprintf("valor %q no válido para %s (%s)", ie.Value, ie.Key, originText(ie.Origin))
		hint := ""
		if len(ie.Allowed) > 0 {
			hint = "valores permitidos: " + strings.Join(ie.Allowed, ", ")
		} else {
			hint = map[string]string{
				"expected true or false": "usa true o false",
				"expected an integer":    "usa un número entero",
			}[ie.Msg]
		}
		return &ui.UserError{Msg: msg, Hint: hint, Code: codeFor(ie.Origin)}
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
		return "archivo " + o.Detail
	case config.SourceEnv:
		return "variable " + o.Detail
	case config.SourceFlag:
		return "opción " + o.Detail
	default:
		return "por defecto"
	}
}

func writeConfigText(w io.Writer, l *config.Loaded) error {
	state := ""
	if !l.FileExists {
		state = " (no existe: se usan los valores por defecto)"
	}
	if _, err := fmt.Fprintf(w, "Archivo: %s%s\nPerfil: %s\n\n", l.Path, state, l.Profile); err != nil {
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
