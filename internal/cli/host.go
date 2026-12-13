package cli

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func newHostCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:   "host",
		Short: "Administra los hosts SSH que usan las llaves de Bitwarden",
		Long: "Escribe y mantiene los bloques Host en " + sshconfig.IncludeTarget() + ", que ~/.ssh/config incluye\n" +
			"desde su primera línea. Todo lo que ya tenías en el config se conserva.",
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
		return nil, ui.UsageError("usa windows, local o both", "--target no válido: %q", mode)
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
				_, _ = fmt.Fprintf(a.stderr, "AVISO: no se pudo detectar la carpeta de Windows; solo se usa %s (%v)\n", local.sshDir, err)
				return []sshTarget{local}, nil
			}
			return nil, &ui.UserError{Msg: fmt.Sprintf("no se pudo detectar la carpeta de Windows: %v", err), Hint: "usa --target local", Code: ui.ExitError, Err: err}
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
			return nil, ui.UsageError("--target windows solo existe en WSL y Windows", "--target windows no aplica en este sistema")
		}
		return []sshTarget{{label: "local", sshDir: plat.SSHDir()}}, nil
	}
}
