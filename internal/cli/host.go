package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/sshconfig"
	"go.letkode.cl/bwkeyssh/internal/ui"
)

func newHostCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "host",
		Short:   msg.T("host.manages_the_ssh_hosts_that"),
		Long:    fmt.Sprintf(msg.T("host.writes_and_maintains_the_host"), sshconfig.IncludeTarget()),
		Example: "  " + name + " host add mi-servidor servidor.ejemplo.com deploy\n  " + name + " host list\n  " + name + " host rm mi-servidor",
	}
	cmd.AddCommand(newHostAddCmd(a), newHostListCmd(a), newHostRmCmd(a), newHostAuthorizeCmd(a))
	return cmd
}

// sshTarget is one ssh_config the commands write: the user's .ssh folder in
// the system where they run, or the Windows one when running under WSL.
type sshTarget struct {
	label  string
	sshDir string
	// windows marks a Windows OpenSSH config: CRLF lines and the agent pipe.
	windows bool
	// profile selects the hosts file; "" is the default account.
	profile string
}

func (t sshTarget) configPath() string { return filepath.Join(t.sshDir, "config") }
func (t sshTarget) hostsPath() string {
	if t.profile != "" {
		return sshconfig.ProfileHostsPath(t.sshDir, t.profile)
	}
	return sshconfig.HostsPath(t.sshDir)
}

// pubPath is where the .pub of a key of the target's profile is.
func (t sshTarget) pubPath(key string) string {
	return filepath.Join(profileSSHDir(t.sshDir, t.profile), key+".pub")
}

func (t sshTarget) editor(a *app) sshconfig.Editor {
	return sshconfig.Editor{Now: a.now, CRLF: t.windows}
}

// hostTargets resolves --target. Under WSL there are two configs (the ssh of
// WSL reads its own, the Windows one is for Windows clients); everywhere else
// there is one. mode is "" for the default of the command.
func (a *app) hostTargets(ctx context.Context, plat platform.Platform, mode, def string) ([]sshTarget, error) {
	explicit := mode != ""
	switch mode {
	case "":
		mode = def
	case "local", "windows", "both":
	default:
		return nil, ui.UsageError(msg.T("host.use_windows_local_or_both"), msg.T("host.invalid_target_q"), mode)
	}
	switch plat.Kind() {
	case platform.WSL:
		local := sshTarget{label: "WSL", sshDir: plat.SSHDir()}
		if mode == "local" {
			return []sshTarget{local}, nil
		}
		home, err := plat.WindowsHome(ctx)
		if err != nil {
			if mode == "both" {
				_, _ = fmt.Fprintf(a.stderr, msg.T("host.warning_could_not_detect_the"), local.sshDir, err)
				return []sshTarget{local}, nil
			}
			return nil, &ui.UserError{Msg: fmt.Sprintf(msg.T("host.could_not_detect_the_windows"), err), Hint: msg.T("host.use_target_local"), Code: ui.ExitError, Err: err}
		}
		win := sshTarget{label: "Windows", sshDir: filepath.Join(home, ".ssh"), windows: true}
		if mode == "windows" {
			return []sshTarget{win}, nil
		}
		return []sshTarget{local, win}, nil
	case platform.Windows:
		return []sshTarget{{label: "Windows", sshDir: plat.SSHDir(), windows: true}}, nil
	default:
		if mode == "windows" && explicit {
			return nil, ui.UsageError(msg.T("host.target_windows_only_exists_on"), "%s", msg.T("host.target_windows_does_not_apply"))
		}
		return []sshTarget{{label: "local", sshDir: plat.SSHDir()}}, nil
	}
}
