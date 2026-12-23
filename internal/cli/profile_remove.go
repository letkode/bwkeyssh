package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/profile"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

const flagRemoveHosts = "remove-hosts"

func newProfileRmCmd(a *app) *cobra.Command {
	var agreed bool
	cmd := &cobra.Command{
		Use:     msg.T("profile_remove.rm_name"),
		Short:   msg.T("profile_remove.removes_a_profile_with_its"),
		Long:    msg.T("profile_remove.deletes_from_the_machine_what"),
		Example: fmt.Sprintf(msg.T("profile_remove.s_profile_rm_company_a"), buildinfo.Name),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.removeProfile(cmd.Context(), args[0], agreed)
		},
	}
	cmd.Flags().BoolVar(&agreed, flagRemoveHosts, false, msg.T("profile_remove.deletes_without_asking"))
	return cmd
}

// removeProfile deletes from this machine what belongs to one profile.
func (a *app) removeProfile(ctx context.Context, name string, agreed bool) error {
	l, err := a.loadProfiles()
	if err != nil {
		return err
	}
	if name == config.DefaultProfile {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("profile_remove.s_is_the_main_account"), config.DefaultProfile),
			Hint: fmt.Sprintf(msg.T("profile_remove.to_remove_everything_s_uninstall"), buildinfo.Name), Code: ui.ExitError}
	}
	if !slices.Contains(l.Config.ProfileNames(), name) {
		_, err := a.profileConfig(name) // the error that lists them
		return err
	}
	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	if !agreed {
		prompt := a.askPrompter()
		if !prompt.Interactive() {
			return ui.UsageError(fmt.Sprintf(msg.T("profile_remove.repeat_with_s"), flagRemoveHosts), msg.T("profile_remove.removing_the_profile_s_deletes"), name)
		}
		ok, err := prompt.Confirm(ui.ConfirmQuestion{
			Question:    ui.Question{Title: fmt.Sprintf(msg.T("profile_remove.remove_the_profile_s_with"), name), Flag: "--" + flagRemoveHosts},
			Destructive: true,
		})
		if err != nil {
			return err
		}
		if !ok {
			_, _ = fmt.Fprintln(a.stdout, msg.T("profile_remove.nothing_was_removed"))
			return nil
		}
	}
	targets, err := a.hostTargets(ctx, plat, "", "both")
	if err != nil {
		return err
	}

	s := &setupRun{app: a, ctx: ctx, cfg: l.Config, plat: plat}
	for _, t := range targets {
		s.removeFile(t.inProfile(name).hostsPath(), msg.T("profile_remove.hosts_deleted_s"))
	}
	s.removeProfilePubs(targets, name)
	s.removeProfileData(name)

	if _, err := config.RemoveSection(l.Path, "profiles."+name, a.now()); err != nil {
		s.fail(msg.T("profile_remove.could_not_remove_the_profile"), err)
	} else {
		s.ok(msg.T("profile_remove.profile_s_removed_from_s"), name, l.Path)
	}
	if l.Config.Profile.Default == name {
		if _, err := config.SetKey(l.Path, "profile.default", config.DefaultProfile, a.now()); err != nil {
			s.fail("%v", err)
		} else {
			s.ok(msg.T("profile_remove.the_default_profile_is_s"), config.DefaultProfile)
		}
	}
	// Rewrite the Include: without other profiles it no longer needs theirs.
	delete(l.Config.Profiles, name)
	for _, t := range targets {
		if _, ok, err := profile.Block(t.configPath(), buildinfo.Name); err != nil || !ok {
			continue
		}
		if _, err := t.editor(a).EnsureInclude(t.configPath(), includeTargets(l.Config)...); err != nil {
			s.fail("%v", err)
		}
	}
	if s.errors > 0 {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("profile_remove.d_step_s_were_left"), s.errors), Code: ui.ExitError}
	}
	s.ok("%s", msg.T("profile_remove.the_account_in_bitwarden_was"))
	return nil
}

// removeFile deletes a file of this tool, if it is there.
func (s *setupRun) removeFile(path, message string) {
	switch err := os.Remove(path); {
	case err == nil:
		s.ok(message, path)
	case !errors.Is(err, fs.ErrNotExist):
		s.fail("%v", err)
	}
}

// removeProfilePubs deletes the .pub files this tool wrote in the folders of
// a profile; anything else there stays.
func (s *setupRun) removeProfilePubs(targets []sshTarget, name string) {
	pubs, err := s.generatedPubs()
	if err != nil {
		s.fail("%v", err)
		return
	}
	for _, t := range targets {
		dir, err := filepath.Abs(profileSSHDir(t.sshDir, name))
		if err != nil {
			s.fail("%v", err)
			continue
		}
		for _, path := range pubs {
			if filepath.Ext(path) == ".pub" && strings.HasPrefix(path, dir+string(filepath.Separator)) {
				s.removeFile(path, msg.T("profile_remove.deleted_s"))
			}
		}
		_ = os.Remove(dir) // only if empty
	}
}

// removeProfileData deletes the cached session and the bw login of a
// profile. name is a validated profile name, so it cannot leave the folder.
func (s *setupRun) removeProfileData(name string) {
	if dir, err := s.plat.CacheDir(); err == nil {
		cache := profileCacheDir(dir, name)
		if err := (vault.FileStore{Dir: cache}).Clear(); err != nil {
			s.fail(msg.T("profile_remove.could_not_delete_the_saved"), err)
		}
		_ = os.Remove(cache)
	}
	data := profileDataDir(s.plat, name)
	if _, err := os.Stat(data); err != nil {
		return
	}
	if err := os.RemoveAll(data); err != nil {
		s.fail(msg.T("profile_remove.could_not_delete_the_data"), name, err)
		return
	}
	s.ok(msg.T("profile_remove.bw_session_of_the_profile"), data)
}
