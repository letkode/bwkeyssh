package cli

import (
	"fmt"
	"path"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/sshconfig"
	"go.letkode.cl/bwkeyssh/internal/ui"
)

type hostRow struct {
	Alias    string `json:"alias"`
	HostName string `json:"host"`
	User     string `json:"user,omitempty"`
	Port     int    `json:"port"`
	Key      string `json:"key,omitempty"` // name of the key, from IdentityFile
	Agent    bool   `json:"agent"`         // no IdentityFile: the client uses the agent
	Managed  bool   `json:"managed"`       // written by this tool
	Target   string `json:"target"`
	File     string `json:"file"`
	Profile  string `json:"profile"`
}

// keyOf is the key name an IdentityFile line refers to: ~/.ssh/<name>.pub.
func keyOf(identityFile string) string {
	base := path.Base(strings.ReplaceAll(identityFile, `\`, "/"))
	return strings.TrimSuffix(base, ".pub")
}

func newHostListCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "list",
		Short:   msg.T("host_list.lists_the_hosts_of_the"),
		Long:    fmt.Sprintf(msg.T("host_list.lists_the_host_blocks_of"), sshconfig.IncludeTarget()),
		Example: "  " + name + " host list\n  " + name + " host list --target windows --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			target, _ := cmd.Flags().GetString("target")
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			targets, err := a.hostTargets(cmd.Context(), plat, target, "both")
			if err != nil {
				return err
			}
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			profiles := l.Config.ProfileNames()
			if a.opts.Profile != "" {
				profiles = []string{l.Profile}
			}
			var scoped []sshTarget
			for _, t := range targets {
				for _, profile := range profiles {
					scoped = append(scoped, t.inProfile(profile))
				}
			}
			rows := []hostRow{}
			for _, t := range scoped {
				hosts, err := sshconfig.List(t.hostsPath())
				if err != nil {
					return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
				}
				for _, h := range hosts {
					r := hostRow{Alias: h.Alias, HostName: h.HostName, User: h.User, Port: h.Port, Managed: h.Managed,
						Agent: h.IdentityFile == "", Target: t.label, File: t.hostsPath(), Profile: orDash(t.profile, config.DefaultProfile)}
					if r.Port == 0 {
						r.Port = 22
					}
					if h.IdentityFile != "" {
						r.Key = keyOf(h.IdentityFile)
					}
					rows = append(rows, r)
				}
			}
			if a.opts.JSON {
				return writeJSON(a.stdout, rows)
			}
			if len(rows) == 0 {
				_, err = fmt.Fprintf(a.stdout, msg.T("host_list.there_are_no_managed_hosts"), buildinfo.Name)
				return err
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			header := msg.T("host_list.alias_server_user_port_key")
			withProfiles := len(l.Config.Profiles) > 0
			if withProfiles {
				header += msg.T("host_list.profile")
			}
			_, _ = fmt.Fprintln(tw, header)
			for _, r := range rows {
				key := r.Key
				if r.Agent {
					key = msg.T("host_list.agent")
				}
				line := fmt.Sprintf("%s\t%s\t%s\t%d\t%s\t%s", r.Alias, r.HostName, r.User, r.Port, key, r.Target)
				if withProfiles {
					line += "\t" + r.Profile
				}
				_, _ = fmt.Fprintln(tw, line)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().String("target", "", msg.T("host_list.on_wsl_windows_local_or"))
	return cmd
}

func newHostRmCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "rm <alias>",
		Short:   msg.T("host_list.removes_a_host_from_the"),
		Long:    msg.T("host_list.deletes_the_host_block_of"),
		Example: fmt.Sprintf(msg.T("host_list.s_host_rm_my_server"), name),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, _ := cmd.Flags().GetString("target")
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			targets, err := a.hostTargets(cmd.Context(), plat, target, "both")
			if err != nil {
				return err
			}
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			alias := strings.TrimSpace(args[0])
			var removed int
			var key string
			for _, t := range targets {
				_, owner, found, err := findHost(t, l.Config, alias)
				if err != nil {
					return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
				}
				if found {
					t = t.inProfile(owner)
				}
				if h, ok, err := sshconfig.Get(t.hostsPath(), alias); err == nil && ok && h.IdentityFile != "" {
					key = keyOf(h.IdentityFile)
				}
				change, err := t.editor(a).Remove(t.hostsPath(), alias)
				if err != nil {
					return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
				}
				if change == sshconfig.Removed {
					removed++
					_, _ = fmt.Fprintf(a.stdout, msg.T("host_list.removed_s_s_s"), t.hostsPath(), alias, t.label)
				}
			}
			if removed == 0 {
				return &ui.UserError{
					Msg:  fmt.Sprintf(msg.T("host_list.there_is_no_host_called"), alias),
					Hint: fmt.Sprintf(msg.T("host_list.see_the_existing_ones_with"), buildinfo.Name),
					Code: ui.ExitError,
				}
			}
			if key != "" {
				_, _ = fmt.Fprintf(a.stdout, msg.T("host_list.the_key_s_was_not"), key)
			}
			return nil
		},
	}
	cmd.Flags().String("target", "", msg.T("host_list.on_wsl_windows_local_or"))
	return cmd
}
