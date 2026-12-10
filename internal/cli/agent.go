package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// windowsBinary is where setup puts the Windows executable that the WSL
// bridge runs, under the Windows user folder.
func windowsBinary(winHome string) string {
	return filepath.Join(winHome, "AppData", "Local", buildinfo.Name, "bin", buildinfo.Name+".exe")
}

// newRelayCmd is run by the WSL bridge, never by hand.
func newRelayCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:    "relay",
		Short:  "Une la entrada y salida estándar con el agente SSH de Windows",
		Long:   "Lo ejecuta el puente de WSL (" + buildinfo.Name + " bridge): conecta stdin y stdout con el agente SSH de Windows.",
		Hidden: true,
		Args:   noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			if plat.Kind() != platform.Windows {
				return ui.UsageError("lo usa el puente de WSL con el ejecutable de Windows", "relay solo funciona en Windows")
			}
			// A broken config must not cut the agent off: fall back to the pipe.
			address := agent.WindowsPipe
			if l, err := a.loadConfig(nil); err == nil {
				address = agent.Candidates(platform.Windows, plat.HomeDir(), l.Config.Agent.Socket, "")[0]
			}
			conn, err := agent.Dial(cmd.Context(), address)
			if err != nil {
				return &ui.UserError{
					Msg:  "no se pudo conectar con el agente SSH de Windows",
					Hint: "abre Bitwarden y activa su agente SSH; el servicio ssh-agent de Windows debe estar deshabilitado",
					Code: ui.ExitNoAgent, Err: err,
				}
			}
			if err := agent.Relay(conn, a.stdin, a.stdout); err != nil {
				return &ui.UserError{Msg: "se cortó la conexión con el agente", Code: ui.ExitError, Err: err}
			}
			return nil
		},
	}
}

func newBridgeCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var socket, relay string
	cmd := &cobra.Command{
		Use:   "bridge",
		Short: "WSL: pone el agente de Bitwarden de Windows en un socket de Linux",
		Long: "Escucha en ~/.ssh/agent.sock y, por cada conexión, ejecuta el " + name + ".exe de Windows para llegar al agente\n" +
			"de Bitwarden. Normalmente lo arranca el servicio que instala «" + name + " setup»; termina con Ctrl+C o SIGTERM.",
		Example: "  " + name + " bridge\n  SSH_AUTH_SOCK=~/.ssh/agent.sock ssh-add -l",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			if plat.Kind() != platform.WSL {
				return ui.UsageError("en los demás sistemas se usa directamente el agente de Bitwarden", "bridge solo funciona en WSL")
			}
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			if socket == "" {
				socket = agent.Candidates(platform.WSL, plat.HomeDir(), l.Config.Agent.Socket, "")[0]
			}
			if relay == "" {
				winHome, err := plat.WindowsHome(cmd.Context())
				if err != nil {
					return &ui.UserError{Msg: "no se pudo detectar la carpeta de Windows", Hint: "indica el ejecutable con --relay", Code: ui.ExitError, Err: err}
				}
				relay = windowsBinary(winHome)
			}
			if _, err := os.Stat(relay); err != nil {
				return &ui.UserError{Msg: fmt.Sprintf("falta el ejecutable de Windows: %s", relay), Hint: "instálalo con: " + name + " setup", Code: ui.ExitError, Err: err}
			}
			listener, err := agent.Listen(socket)
			if err != nil {
				return &ui.UserError{Msg: fmt.Sprintf("no se pudo crear el socket: %v", err), Code: ui.ExitError, Err: err}
			}
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()
			_, _ = fmt.Fprintf(a.stderr, "Puente escuchando en %s\n", socket)
			if err := agent.Serve(ctx, listener, []string{relay, "relay"}, a.stderr); err != nil {
				return &ui.UserError{Msg: "el puente se detuvo por un error", Code: ui.ExitError, Err: err}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&socket, "socket", "", "socket donde escuchar (por defecto ~/.ssh/agent.sock)")
	cmd.Flags().StringVar(&relay, "relay", "", "ruta del ejecutable de Windows (por defecto, la que instala setup)")
	return cmd
}
