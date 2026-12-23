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
	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/update"
	"go.letkode.cl/bwkeyssh/internal/vault"
	kit "go.letkode.cl/cli-kit/update"
	"go.letkode.cl/cli-kit/userconfig"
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
	releases func() (kit.Client, error)
	// bwReleases reads the releases of the Bitwarden CLI.
	bwReleases func() update.BWClient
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
	a.initLanguage(args)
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
		Use:           name,
		Short:         msg.T("root.ssh_keys_in_bitwarden_with"),
		Long:          fmt.Sprintf(msg.T("root.s_uses_bitwarden_as_the"), name, name),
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
	pf.StringVar(&a.opts.ConfigPath, "config", "", msg.T("root.path_of_the_configuration_file"))
	pf.StringVar(&a.opts.Profile, "profile", "", msg.T("root.profile_bitwarden_account_to_use"))
	pf.BoolVar(&a.opts.NoInput, "no-input", false, msg.T("root.never_asks_fails_if_something"))
	pf.BoolVar(&a.opts.JSON, "json", false, msg.T("root.json_output_in_the_commands"))
	pf.BoolVarP(&a.opts.Verbose, "verbose", "v", false, msg.T("root.shows_more_detail"))
	pf.BoolVarP(&a.opts.Yes, "yes", "y", false, msg.T("root.assumes_yes_in_non_destructive"))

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
		return ui.UsageError(helpHint(cmd), msg.T("root.unknown_command_q"), args[0])
	}
	return ui.UsageError(helpHint(cmd), msg.T("root.s_takes_no_arguments_got"), cmd.CommandPath(), args[0])
}

func helpHint(cmd *cobra.Command) string {
	return fmt.Sprintf(msg.T("root.run_s_help"), cmd.CommandPath())
}

// localize translates cobra's built-in help texts and turns flag parsing
// errors into usage errors.
func localize(root *cobra.Command) {
	cobra.AddTemplateFunc("useLine", func(c *cobra.Command) string {
		return strings.Replace(c.UseLine(), "[flags]", msg.T("root.options_placeholder"), 1)
	})
	root.SetUsageTemplate(usageTemplate())
	root.PersistentFlags().BoolP("help", "h", false, msg.T("root.shows_the_help"))
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{
		Use:    msg.T("root.help_command"),
		Short:  msg.T("root.shows_the_help_of_a"),
		Hidden: true,
		RunE: func(c *cobra.Command, args []string) error {
			target, _, err := c.Root().Find(args)
			if err != nil || target == nil {
				return ui.UsageError(helpHint(c.Root()), msg.T("root.unknown_command_q"), strings.Join(args, " "))
			}
			return target.Help()
		},
	})
	root.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return ui.UsageError(helpHint(c), msg.T("root.invalid_option_v"), err)
	})
}

func usageTemplate() string {
	return msg.T("root.usage_if_runnable_useline_end")
}

// configFromArgs is the file named by --config, read from the arguments before they are parsed: the language has to be
// known before the commands (and their help) are built.
func configFromArgs(args []string) string {
	for i, arg := range args {
		switch {
		case arg == "--":
			return ""
		case arg == "--config" && i+1 < len(args):
			return args[i+1]
		case strings.HasPrefix(arg, "--config="):
			return strings.TrimPrefix(arg, "--config=")
		}
	}
	return ""
}

// initLanguage sets the language of every text: BWKEYSSH_LANG, then ui.language (its variable, then the configuration
// file), then the system language, then English. It runs before the commands are built, so their help comes out
// translated; the file is the one --config names, or the usual one.
func (a *app) initLanguage(args []string) {
	saved := ""
	path, err := configFromArgs(args), error(nil)
	if path == "" {
		path, err = a.configPath()
	}
	if err == nil {
		if s, err := userconfig.Load(path); err == nil {
			saved = s.Language
		}
	}
	if v := a.getenv(config.EnvVar("ui.language")); v != "" { // the general variable of the key, below BWKEYSSH_LANG
		saved = v
	}
	msg.Init(msg.Resolve(a.getenv, saved))
}
