package cli

import (
	"fmt"
	"path"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
	"github.com/letkode/bwkeyssh/internal/ui"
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
		Use:   "list",
		Short: "Lista los hosts de la configuración SSH administrada",
		Long: "Lista los bloques Host de " + sshconfig.IncludeTarget() + ": alias, servidor, usuario, puerto y la llave\n" +
			"(o «agente» si el host no tiene IdentityFile). En WSL muestra también los de Windows.",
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
				_, err = fmt.Fprintf(a.stdout, "No hay hosts administrados. Agrega uno con: %s host add\n", buildinfo.Name)
				return err
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			header := "ALIAS\tSERVIDOR\tUSUARIO\tPUERTO\tLLAVE\tDESTINO"
			withProfiles := len(l.Config.Profiles) > 0
			if withProfiles {
				header += "\tPERFIL"
			}
			_, _ = fmt.Fprintln(tw, header)
			for _, r := range rows {
				key := r.Key
				if r.Agent {
					key = "(agente)"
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
	cmd.Flags().String("target", "", "en WSL: windows, local o both (por defecto both)")
	return cmd
}

func newHostRmCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:   "rm <alias>",
		Short: "Quita un host de la configuración SSH administrada",
		Long: "Borra el bloque Host de <alias> y los comentarios pegados encima de él; el resto del archivo queda como estaba\n" +
			"y se deja un respaldo .bak-<fecha>. No toca la llave: sigue en Bitwarden y su .pub en ~/.ssh.",
		Example: "  " + name + " host rm mi-servidor",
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
					_, _ = fmt.Fprintf(a.stdout, "QUITADO      %s (%s, %s)\n", t.hostsPath(), alias, t.label)
				}
			}
			if removed == 0 {
				return &ui.UserError{
					Msg:  fmt.Sprintf("no hay un host llamado %q en la configuración administrada", alias),
					Hint: "mira los que hay con: " + buildinfo.Name + " host list",
					Code: ui.ExitError,
				}
			}
			if key != "" {
				_, _ = fmt.Fprintf(a.stdout, "La llave %s no se tocó: sigue en Bitwarden y su .pub en ~/.ssh.\n", key)
			}
			return nil
		},
	}
	cmd.Flags().String("target", "", "en WSL: windows, local o both (por defecto both)")
	return cmd
}
