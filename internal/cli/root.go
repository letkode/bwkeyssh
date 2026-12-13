// Package cli wires the commands: it parses flags, asks for missing data and
// calls the other packages. It is the only package, with ui, that writes to
// the terminal.
package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/update"
	"github.com/letkode/bwkeyssh/internal/vault"
)

// GlobalOptions holds the flags shared by every command.
type GlobalOptions struct {
	ConfigPath string
	NoInput    bool
	JSON       bool
	Verbose    bool
	Yes        bool
	Profile    string
}

// app carries the global options, the process streams and the system
// dependencies to the commands. Tests replace getenv and platform.
type app struct {
	opts     GlobalOptions
	stdin    io.Reader
	stdout   io.Writer
	stderr   io.Writer
	getenv   func(string) string
	platform func() (platform.Platform, error)
	// Tests replace these; nil means the real thing.
	prompter     func() ui.Prompter
	vaultFactory func() vault.Vault
	// accountFactory signs profiles in; nil means bw.
	accountFactory func(config.Config) account
	clock          func() time.Time
	// sshCapture runs ssh with the given stdin and returns its stdout.
	sshCapture func(ctx context.Context, args []string, stdin io.Reader) ([]byte, error)
	// sshRun runs ssh attached to the terminal and returns its exit code.
	sshRun func(ctx context.Context, args []string) (int, error)
	// command runs a system program and returns its standard output.
	command func(ctx context.Context, name string, args ...string) ([]byte, error)
	// executable is the path of this program; probe asks the SSH agent.
	executable func() (string, error)
	probe      func(ctx context.Context, addresses []string) agent.Result
	sleep      func(time.Duration)
	// releases reads the published versions.
	releases func() (update.Client, error)
	// bwReleases reads the releases of the Bitwarden CLI.
	bwReleases func() update.Client
}

// Execute runs the command line and returns the process exit code.
func Execute(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return newApp(stdin, stdout, stderr).run(args)
}

func newApp(stdin io.Reader, stdout, stderr io.Writer) *app {
	return &app{
		stdin: stdin, stdout: stdout, stderr: stderr,
		getenv:   os.Getenv,
		platform: platform.Current,
	}
}

func (a *app) run(args []string) int {
	root := newRootCmd(a)
	root.SetArgs(args)
	if err := root.Execute(); err != nil {
		if a.opts.Verbose {
			ui.PrintErrorVerbose(a.stderr, err)
		} else {
			ui.PrintError(a.stderr, err)
		}
		return ui.ExitCode(err)
	}
	return ui.ExitOK
}

func newRootCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	root := &cobra.Command{
		Use:   name,
		Short: "Llaves SSH en Bitwarden, sin llaves privadas en el disco",
		Long: name + " usa Bitwarden como gestor y agente de llaves SSH en Windows, WSL, Linux y macOS.\n" +
			"Las llaves privadas viven solo en Bitwarden; " + name + " prepara el equipo, migra llaves,\n" +
			"genera los .pub y administra la configuración SSH.",
		Example:       "  " + name + " version\n  " + name + " config show --json",
		SilenceErrors: true,
		SilenceUsage:  true,
		Args:          noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.SetIn(a.stdin)
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)

	pf := root.PersistentFlags()
	pf.StringVar(&a.opts.ConfigPath, "config", "", "ruta del archivo de configuración")
	pf.StringVar(&a.opts.Profile, "profile", "", "perfil (cuenta de Bitwarden) a usar")
	pf.BoolVar(&a.opts.NoInput, "no-input", false, "nunca pregunta; falla si falta un dato")
	pf.BoolVar(&a.opts.JSON, "json", false, "salida en JSON (en los comandos que lo admiten)")
	pf.BoolVarP(&a.opts.Verbose, "verbose", "v", false, "muestra más detalle")
	pf.BoolVarP(&a.opts.Yes, "yes", "y", false, "asume \"sí\" en confirmaciones no destructivas")

	localize(root)
	root.AddCommand(newVersionCmd(a), newConfigCmd(a), newKeysCmd(a), newProfileCmd(a), newHostCmd(a), newConnectCmd(a), newSetupCmd(a), newDoctorCmd(a), newUninstallCmd(a), newUpdateCmd(a), newBridgeCmd(a), newRelayCmd(a), newLockCmd(a))
	return root
}

// noArgs rejects positional arguments with a usage error, which also covers
// unknown subcommands.
func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	if cmd.HasSubCommands() {
		return ui.UsageError(helpHint(cmd), "comando desconocido %q", args[0])
	}
	return ui.UsageError(helpHint(cmd), "%s no recibe argumentos (recibió %q)", cmd.CommandPath(), args[0])
}

func helpHint(cmd *cobra.Command) string {
	return fmt.Sprintf("ejecuta %s --help", cmd.CommandPath())
}

// localize translates cobra's built-in help texts and turns flag parsing
// errors into usage errors.
func localize(root *cobra.Command) {
	cobra.AddTemplateFunc("useLine", func(c *cobra.Command) string {
		return strings.Replace(c.UseLine(), "[flags]", "[opciones]", 1)
	})
	root.SetUsageTemplate(usageTemplate)
	root.PersistentFlags().BoolP("help", "h", false, "muestra la ayuda")
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{
		Use:    "help [comando]",
		Short:  "Muestra la ayuda de un comando",
		Hidden: true,
		RunE: func(c *cobra.Command, args []string) error {
			target, _, err := c.Root().Find(args)
			if err != nil || target == nil {
				return ui.UsageError(helpHint(c.Root()), "comando desconocido %q", strings.Join(args, " "))
			}
			return target.Help()
		},
	})
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return ui.UsageError(helpHint(c), "opción inválida: %v", err)
	})
}

const usageTemplate = `Uso:{{if .Runnable}}
  {{useLine .}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [comando]{{end}}{{if gt (len .Aliases) 0}}

Alias:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Ejemplos:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Comandos:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Opciones:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Opciones globales:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Usa "{{.CommandPath}} [comando] --help" para más información sobre un comando.{{end}}
`
