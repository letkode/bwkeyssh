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

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/profile"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

type uninstallOptions struct {
	purge       bool
	removeHosts bool
}

func newUninstallCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts uninstallOptions
	cmd := &cobra.Command{
		Use:   "uninstall",
		Short: "Quita lo que instaló setup",
		Long: "Detiene y elimina el puente y su socket, quita los bloques marcados de los perfiles y de ~/.ssh/config (con\n" +
			"respaldo .bak-<fecha>) y borra el ejecutable de Windows. Pregunta antes de borrar los hosts administrados\n" +
			"(sin terminal los conserva, salvo --remove-hosts). No toca Bitwarden, ni este programa, ni su configuración.\n" +
			"Con --purge borra además los .pub que escribió, la sesión guardada y el inicio de sesión de bw de los perfiles.\n" +
			"Con --profile <nombre> quita solo lo de ese perfil, igual que profile rm.",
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
				return &ui.UserError{Msg: fmt.Sprintf("quedaron %d paso(s) sin completar", s.errors), Code: ui.ExitError}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.purge, "purge", false, "borra también los .pub escritos y la sesión guardada")
	cmd.Flags().BoolVar(&opts.removeHosts, "remove-hosts", false, "borra los hosts administrados sin preguntar")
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
		s.ok("la versión anterior sigue en disco; para volver a ella: restaura los respaldos .bak-<fecha> y ejecuta\n"+
			"       systemctl --user enable --now %s", legacyUnit)
	}
	s.ok("Bitwarden, este programa y su configuración no se tocaron")
}

func (s *setupRun) removeService() {
	path := userUnitPath(s.plat.HomeDir(), unitName())
	if !fileExists(path) {
		return
	}
	if _, err := s.runCommand(s.ctx, "systemctl", "--user", "disable", "--now", unitName()); err != nil {
		s.fail("no se pudo detener %s: %v", unitName(), err)
		return
	}
	if err := os.Remove(path); err != nil {
		s.fail("%v", err)
		return
	}
	_, _ = s.runCommand(s.ctx, "systemctl", "--user", "daemon-reload")
	s.ok("servicio del puente eliminado: %s", unitName())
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
	s.ok("socket eliminado: %s", path)
}

func (s *setupRun) removeBlock(ed profile.Editor, path string) {
	removed, err := ed.Remove(path, buildinfo.Name)
	switch {
	case err != nil:
		s.fail("%v", err)
	case removed:
		s.ok("bloque quitado de %s", path)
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
			Question:    ui.Question{Title: "¿Borrar también tus hosts administrados (" + strings.Join(present, ", ") + ")?", Flag: "--remove-hosts"},
			Destructive: true,
		})
		agreed = err == nil && answer
	}
	if !agreed {
		s.ok("hosts conservados (ya no se incluyen): %s", strings.Join(present, ", "))
		return
	}
	for _, path := range present {
		if err := os.Remove(path); err != nil {
			s.fail("%v", err)
			continue
		}
		_ = os.Remove(filepath.Dir(path)) // only if empty: backups stay
		s.ok("hosts borrados: %s", path)
	}
}

func (s *setupRun) removeWindowsBinary() {
	winHome, err := s.plat.WindowsHome(s.ctx)
	if err != nil {
		s.fail("no se pudo detectar la carpeta de Windows: %v", err)
		return
	}
	path := windowsBinary(winHome)
	switch err := os.Remove(path); {
	case errors.Is(err, fs.ErrNotExist):
		return
	case err != nil:
		s.fail("no se pudo borrar %s (¿en uso?): %v", path, err)
		return
	}
	// The folders go only if empty.
	_ = os.Remove(filepath.Dir(path))
	_ = os.Remove(filepath.Dir(filepath.Dir(path)))
	s.ok("ejecutable de Windows borrado: %s", path)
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
	s.ok("%d archivo(s) .pub borrados", removed)
	if dir, err := s.plat.CacheDir(); err == nil {
		if err := (vault.FileStore{Dir: dir}).Clear(); err != nil {
			s.fail("no se pudo borrar la sesión guardada: %v", err)
		} else {
			s.ok("sesión guardada borrada")
		}
	}
	for _, name := range s.cfg.ProfileNames()[1:] {
		s.removeProfileData(name)
	}
}
