package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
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
		Short:  msg.T("agent.connects_standard_input_and_output"),
		Long:   fmt.Sprintf(msg.T("agent.run_by_the_wsl_bridge"), buildinfo.Name),
		Hidden: true,
		Args:   noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			if plat.Kind() != platform.Windows {
				return ui.UsageError(msg.T("agent.used_by_the_wsl_bridge"), "%s", msg.T("agent.relay_only_works_on_windows"))
			}
			// A broken config must not cut the agent off: fall back to the pipe.
			address := agent.WindowsPipe
			if l, err := a.loadConfig(nil); err == nil {
				address = agent.Candidates(platform.Windows, plat.HomeDir(), l.Config.Agent.Socket, "")[0]
			}
			conn, err := agent.Dial(cmd.Context(), address)
			if err != nil {
				return &ui.UserError{
					Msg:  msg.T("agent.could_not_connect_to_the"),
					Hint: msg.T("agent.open_bitwarden_and_turn_on"),
					Code: ui.ExitNoAgent, Err: err,
				}
			}
			if err := agent.Relay(conn, a.stdin, a.stdout); err != nil {
				return &ui.UserError{Msg: msg.T("agent.the_connection_to_the_agent"), Code: ui.ExitError, Err: err}
			}
			return nil
		},
	}
}

func newBridgeCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var socket, relay string
	cmd := &cobra.Command{
		Use:     "bridge",
		Short:   msg.T("agent.wsl_puts_the_windows_bitwarden"),
		Long:    fmt.Sprintf(msg.T("agent.listens_on_ssh_agent_sock"), name, name),
		Example: "  " + name + " bridge\n  SSH_AUTH_SOCK=~/.ssh/agent.sock ssh-add -l",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			if plat.Kind() != platform.WSL {
				return ui.UsageError(msg.T("agent.on_other_systems_the_bitwarden"), "%s", msg.T("agent.bridge_only_works_on_wsl"))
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
					return &ui.UserError{Msg: msg.T("agent.could_not_detect_the_windows"), Hint: msg.T("agent.give_the_executable_with_relay"), Code: ui.ExitError, Err: err}
				}
				relay = windowsBinary(winHome)
			}
			if _, err := os.Stat(relay); err != nil {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("agent.the_windows_executable_is_missing"), relay), Hint: fmt.Sprintf(msg.T("agent.install_it_with_s_setup"), name), Code: ui.ExitError, Err: err}
			}
			listener, err := agent.Listen(socket)
			if err != nil {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("agent.could_not_create_the_socket"), err), Code: ui.ExitError, Err: err}
			}
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()
			_, _ = fmt.Fprintf(a.stderr, msg.T("agent.bridge_listening_on_s"), socket)
			if err := agent.Serve(ctx, listener, []string{relay, "relay"}, a.stderr); err != nil {
				return &ui.UserError{Msg: msg.T("agent.the_bridge_stopped_because_of"), Code: ui.ExitError, Err: err}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&socket, "socket", "", msg.T("agent.socket_to_listen_on_default"))
	cmd.Flags().StringVar(&relay, "relay", "", msg.T("agent.path_of_the_windows_executable"))
	return cmd
}
