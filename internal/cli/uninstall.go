package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/profile"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

type uninstallOptions struct {
	purge       bool
	removeHosts bool
}

func newUninstallCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts uninstallOptions
	cmd := &cobra.Command{
		Use:     "uninstall",
		Short:   msg.T("uninstall.removes_what_setup_installed"),
		Long:    msg.T("uninstall.stops_and_removes_the_bridge"),
		Example: "  " + name + " uninstall\n  " + name + " uninstall --purge --remove-hosts",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// --profile removes only that account; the environment and the
			// default profile never narrow an uninstall.
			if a.opts.Profile != "" {
				ctx := cmd.Context()
				if ctx == nil {
					ctx = context.Background()
				}
				return a.removeProfile(ctx, a.opts.Profile, opts.removeHosts)
			}
			// setup and uninstall work on the default account and on every
			// profile, never on just the selected one.
			l, err := a.loadProfiles()
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			s := &setupRun{app: a, ctx: cmd.Context(), cfg: l.Config, plat: plat}
			if s.ctx == nil {
				s.ctx = context.Background()
			}
			s.uninstall(opts)
			if s.errors > 0 {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("uninstall.d_step_s_were_left"), s.errors), Code: ui.ExitError}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.purge, "purge", false, msg.T("uninstall.also_deletes_the_written_pub"))
	cmd.Flags().BoolVar(&opts.removeHosts, "remove-hosts", false, msg.T("uninstall.deletes_the_managed_hosts_without"))
	return cmd
}

func (s *setupRun) uninstall(opts uninstallOptions) {
	if s.plat.Kind() == platform.WSL {
		s.removeService()
		s.removeSocket(s.cfg)
	}
	s.removeProfileBlocks()
	targets, err := s.hostTargets(s.ctx, s.plat, "", "both")
	if err != nil {
		s.fail("%v", err)
		return
	}
	ed := profile.Editor{Now: s.now}
	for _, t := range targets {
		s.removeBlock(ed, t.configPath())
	}
	var every []sshTarget
	for _, t := range targets {
		for _, name := range s.cfg.ProfileNames() {
			every = append(every, t.inProfile(name))
		}
	}
	s.removeHostFiles(every, opts.removeHosts)
	if s.plat.Kind() == platform.WSL {
		s.removeWindowsBinary()
	}
	if opts.purge {
		s.purge()
	}
	if s.plat.Kind() == platform.WSL && fileExists(userUnitPath(s.plat.HomeDir(), legacyUnit)) {
		s.ok(msg.T("uninstall.the_previous_version_is_still"), legacyUnit)
	}
	s.ok("%s", msg.T("uninstall.bitwarden_this_program_and_its"))
}

func (s *setupRun) removeService() {
	path := userUnitPath(s.plat.HomeDir(), unitName())
	if !fileExists(path) {
		return
	}
	if _, err := s.runCommand(s.ctx, "systemctl", "--user", "disable", "--now", unitName()); err != nil {
		s.fail(msg.T("uninstall.could_not_stop_s_v"), unitName(), err)
		return
	}
	if err := os.Remove(path); err != nil {
		s.fail("%v", err)
		return
	}
	_, _ = s.runCommand(s.ctx, "systemctl", "--user", "daemon-reload")
	s.ok(msg.T("uninstall.bridge_service_removed_s"), unitName())
}

// removeSocket deletes the bridge socket, only if it is a socket.
func (s *setupRun) removeSocket(cfg config.Config) {
	path := agent.Candidates(platform.WSL, s.plat.HomeDir(), cfg.Agent.Socket, "")[0]
	if fi, err := os.Lstat(path); err != nil || fi.Mode()&os.ModeSocket == 0 {
		return
	}
	if err := os.Remove(path); err != nil {
		s.fail("%v", err)
		return
	}
	s.ok(msg.T("uninstall.socket_removed_s"), path)
}

func (s *setupRun) removeBlock(ed profile.Editor, path string) {
	removed, err := ed.Remove(path, buildinfo.Name)
	switch {
	case err != nil:
		s.fail("%v", err)
	case removed:
		s.ok(msg.T("uninstall.block_removed_from_s"), path)
	}
}

func (s *setupRun) removeProfileBlocks() {
	ed := profile.Editor{Now: s.now}
	if s.plat.Kind() != platform.Windows {
		for _, file := range []string{".bashrc", ".zshrc", ".profile", ".bash_profile"} {
			s.removeBlock(ed, filepath.Join(s.plat.HomeDir(), file))
		}
		return
	}
	for _, shell := range []string{"powershell.exe", "pwsh.exe"} {
		out, err := s.runCommand(s.ctx, shell, "-NoProfile", "-NonInteractive", "-Command",
			"[Console]::OutputEncoding=[Text.Encoding]::UTF8; $PROFILE.CurrentUserAllHosts")
		if path := strings.TrimSpace(string(out)); err == nil && path != "" {
			s.removeBlock(ed, path)
		}
	}
}

// removeHostFiles deletes the managed hosts files after the user agrees.
func (s *setupRun) removeHostFiles(targets []sshTarget, agreed bool) {
	var present []string
	for _, t := range targets {
		if fileExists(t.hostsPath()) {
			present = append(present, t.hostsPath())
		}
	}
	if len(present) == 0 {
		return
	}
	if prompt := s.askPrompter(); !agreed && prompt.Interactive() {
		answer, err := prompt.Confirm(ui.ConfirmQuestion{
			Question:    ui.Question{Title: fmt.Sprintf(msg.T("uninstall.also_delete_your_managed_hosts"), strings.Join(present, ", ")), Flag: "--remove-hosts"},
			Destructive: true,
		})
		agreed = err == nil && answer
	}
	if !agreed {
		s.ok(msg.T("uninstall.hosts_kept_they_are_no"), strings.Join(present, ", "))
		return
	}
	for _, path := range present {
		if err := os.Remove(path); err != nil {
			s.fail("%v", err)
			continue
		}
		_ = os.Remove(filepath.Dir(path)) // only if empty: backups stay
		s.ok(msg.T("uninstall.hosts_deleted_s"), path)
	}
}

func (s *setupRun) removeWindowsBinary() {
	winHome, err := s.plat.WindowsHome(s.ctx)
	if err != nil {
		s.fail(msg.T("uninstall.could_not_detect_the_windows"), err)
		return
	}
	path := windowsBinary(winHome)
	switch err := os.Remove(path); {
	case errors.Is(err, fs.ErrNotExist):
		return
	case err != nil:
		s.fail(msg.T("uninstall.could_not_delete_s_in"), path, err)
		return
	}
	// The folders go only if empty.
	_ = os.Remove(filepath.Dir(path))
	_ = os.Remove(filepath.Dir(filepath.Dir(path)))
	s.ok(msg.T("uninstall.windows_executable_deleted_s"), path)
}

func (s *setupRun) purge() {
	pubs, err := s.generatedPubs()
	if err != nil {
		s.fail("%v", err)
	}
	var removed int
	for _, path := range pubs {
		if filepath.Ext(path) != ".pub" {
			continue
		}
		switch err := os.Remove(path); {
		case err == nil:
			removed++
		case !errors.Is(err, fs.ErrNotExist):
			s.fail("%v", err)
		}
	}
	if manifest, err := s.pubManifestPath(); err == nil && s.errors == 0 {
		_ = os.Remove(manifest)
	}
	s.ok(msg.T("uninstall.d_pub_file_s_deleted"), removed)
	if dir, err := s.plat.CacheDir(); err == nil {
		if err := (vault.FileStore{Dir: dir}).Clear(); err != nil {
			s.fail(msg.T("uninstall.could_not_delete_the_saved"), err)
		} else {
			s.ok("%s", msg.T("uninstall.saved_session_deleted"))
		}
	}
	for _, name := range s.cfg.ProfileNames()[1:] {
		s.removeProfileData(name)
	}
}
