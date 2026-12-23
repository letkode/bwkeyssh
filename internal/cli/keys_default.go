package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/ui"
)

func newKeysDefaultCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:     msg.T("keys_default.default_name"),
		Short:   msg.T("keys_default.shows_or_changes_the_default"),
		Long:    msg.T("keys_default.without_a_name_it_shows"),
		Example: "  " + name + " keys default\n  " + name + " keys default id_ed25519",
		Args:    cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			if len(args) == 0 {
				_, err = fmt.Fprintf(a.stdout, "%s (%s)\n", l.Config.Keys.DefaultKey, originText(l.Origins["keys.default_key"]))
				return err
			}
			newName := strings.TrimSuffix(strings.TrimSpace(args[0]), ".pub")
			if !validKeyName(newName) {
				return ui.UsageError(msg.T("keys_default.give_only_the_name_of"), msg.T("keys_default.invalid_key_name_q"), args[0])
			}
			setting := "keys.default_key"
			if profile := otherProfile(l.Config); profile != "" {
				setting = "profiles." + profile + ".default_key"
			}
			changed, err := config.SetKey(l.Path, setting, newName, a.now())
			if err != nil {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_default.could_not_save_the_configuration"), err), Code: ui.ExitError, Err: err}
			}
			if changed {
				_, _ = fmt.Fprintf(a.stdout, msg.T("keys_default.default_key_s_saved_in"), newName, l.Path)
			} else {
				_, _ = fmt.Fprintf(a.stdout, msg.T("keys_default.default_key_s_it_was"), newName, l.Path)
			}
			// The file now holds the value; warn if something with more precedence hides it.
			after, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			if got := after.Config.Keys.DefaultKey; got != newName {
				return &ui.UserError{
					Msg:  fmt.Sprintf(msg.T("keys_default.saved_q_but_the_effective"), newName, got, originText(after.Origins["keys.default_key"])),
					Hint: msg.T("keys_default.remove_that_environment_variable_or"),
					Code: ui.ExitError,
				}
			}
			return nil
		},
	}
}
