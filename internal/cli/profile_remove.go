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

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/profile"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

const flagRemoveHosts = "remove-hosts"

func newProfileRmCmd(a *app) *cobra.Command {
	var agreed bool
	cmd := &cobra.Command{
		Use:   "rm <nombre>",
		Short: "Quita un perfil con sus hosts, sus .pub y sus datos en este equipo",
		Long: "Borra del equipo lo que es de ese perfil: sus hosts, los .pub que escribió, su sesión guardada, su inicio\n" +
			"de sesión de bw y su bloque en la configuración. Los demás perfiles quedan igual y Bitwarden no se toca.",
		Example: "  " + buildinfo.Name + " profile rm empresa-a",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.removeProfile(cmd.Context(), args[0], agreed)
		},
	}
	cmd.Flags().BoolVar(&agreed, flagRemoveHosts, false, "borra sin preguntar")
	return cmd
}

// removeProfile deletes from this machine what belongs to one profile.
func (a *app) removeProfile(ctx context.Context, name string, agreed bool) error {
	l, err := a.loadProfiles()
	if err != nil {
		return err
	}
	if name == config.DefaultProfile {
		return &ui.UserError{Msg: config.DefaultProfile + " es la cuenta principal y no se quita sola",
			Hint: "para quitar todo: " + buildinfo.Name + " uninstall", Code: ui.ExitError}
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
			return ui.UsageError("repite con --"+flagRemoveHosts, "quitar el perfil %s borra sus hosts y sus datos: confírmalo", name)
		}
		ok, err := prompt.Confirm(ui.ConfirmQuestion{
			Question:    ui.Question{Title: "¿Quitar el perfil " + name + " con sus hosts, sus .pub y su sesión en este equipo?", Flag: "--" + flagRemoveHosts},
			Destructive: true,
		})
		if err != nil {
			return err
		}
		if !ok {
			_, _ = fmt.Fprintln(a.stdout, "No se quitó nada.")
			return nil
		}
	}
	targets, err := a.hostTargets(ctx, plat, "", "both")
	if err != nil {
		return err
	}

	s := &setupRun{app: a, ctx: ctx, cfg: l.Config, plat: plat}
	for _, t := range targets {
		s.removeFile(t.inProfile(name).hostsPath(), "hosts borrados: %s")
	}
	s.removeProfilePubs(targets, name)
	s.removeProfileData(name)

	if _, err := config.RemoveSection(l.Path, "profiles."+name, a.now()); err != nil {
		s.fail("no se pudo quitar el perfil de la configuración: %v", err)
	} else {
		s.ok("perfil %s quitado de %s", name, l.Path)
	}
	if l.Config.Profile.Default == name {
		if _, err := config.SetKey(l.Path, "profile.default", config.DefaultProfile, a.now()); err != nil {
			s.fail("%v", err)
		} else {
			s.ok("el perfil por defecto vuelve a ser %s", config.DefaultProfile)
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
		return &ui.UserError{Msg: fmt.Sprintf("quedaron %d paso(s) sin completar", s.errors), Code: ui.ExitError}
	}
	s.ok("la cuenta en Bitwarden no se tocó")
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
				s.removeFile(path, "borrado: %s")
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
			s.fail("no se pudo borrar la sesión guardada: %v", err)
		}
		_ = os.Remove(cache)
	}
	data := profileDataDir(s.plat, name)
	if _, err := os.Stat(data); err != nil {
		return
	}
	if err := os.RemoveAll(data); err != nil {
		s.fail("no se pudieron borrar los datos de %s: %v", name, err)
		return
	}
	s.ok("sesión de bw del perfil borrada: %s", data)
}
