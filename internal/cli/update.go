package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/update"
)

// assetName is the release file of an operating system on this processor.
func assetName(goos string) string {
	name := buildinfo.Name + "_" + goos + "_" + runtime.GOARCH
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

func goosOf(kind platform.Kind) string {
	switch kind {
	case platform.Windows:
		return "windows"
	case platform.MacOS:
		return "darwin"
	default:
		return "linux"
	}
}

// releaseClient reads the releases and verifies them with the built-in key.
func (a *app) releaseClient() (update.Client, error) {
	if a.releases != nil {
		return a.releases()
	}
	key, err := update.PublicKey()
	if err != nil {
		return update.Client{}, err
	}
	return update.Client{Repo: buildinfo.Repo, PublicKey: key, Token: a.getenv(buildinfo.EnvPrefix() + "GITHUB_TOKEN")}, nil
}

// downloadWindowsBinary gets the Windows executable of this same release.
func (s *setupRun) downloadWindowsBinary(dest string) error {
	if !update.IsRelease(buildinfo.Version) {
		return errors.New("este programa no es de un release")
	}
	client, err := s.releaseClient()
	if err != nil {
		return err
	}
	release, err := client.Version(s.ctx, buildinfo.Version)
	if err != nil {
		return err
	}
	return client.Fetch(s.ctx, release, assetName("windows"), dest)
}

func newUpdateCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var check, force bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Actualiza este programa a la última versión publicada",
		Long: "Descarga la última versión de https://github.com/" + buildinfo.Repo + ", comprueba su firma y su checksum y\n" +
			"reemplaza este programa. En WSL actualiza también el ejecutable de Windows y reinicia el puente.\n" +
			"Sin una firma válida no instala nada.",
		Example: "  " + name + " update --check\n  " + name + " update",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			return a.runUpdate(ctx, check, force)
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "solo dice si hay una versión nueva")
	cmd.Flags().BoolVar(&force, "force", false, "instala la última versión aunque no sea más nueva")
	return cmd
}

func updateError(err error) error {
	hint := "inténtalo más tarde o descarga el programa desde https://github.com/" + buildinfo.Repo + "/releases"
	switch {
	case errors.Is(err, update.ErrNoPublicKey):
		return &ui.UserError{Msg: "este programa no trae la clave para verificar versiones", Hint: hint, Code: ui.ExitError, Err: err}
	case errors.Is(err, update.ErrUnsigned):
		return &ui.UserError{Msg: "la versión publicada no está firmada: no se instala", Hint: hint, Code: ui.ExitError, Err: err}
	}
	return &ui.UserError{Msg: fmt.Sprintf("no se pudo actualizar: %v", err), Hint: hint, Code: ui.ExitError, Err: err}
}

func (a *app) runUpdate(ctx context.Context, check, force bool) error {
	client, err := a.releaseClient()
	if err != nil {
		return updateError(err)
	}
	release, err := client.Latest(ctx)
	if err != nil {
		return updateError(err)
	}
	current := buildinfo.Version
	if !force {
		if !update.IsRelease(current) {
			return &ui.UserError{Msg: fmt.Sprintf("este programa es una compilación de desarrollo (%s)", current), Hint: "usa --force para instalar la " + release.Version, Code: ui.ExitError}
		}
		if !update.Newer(release.Version, current) {
			_, err = fmt.Fprintf(a.stdout, "Ya tienes la última versión (%s).\n", current)
			return err
		}
	}
	if check {
		_, err = fmt.Fprintf(a.stdout, "Hay una versión nueva: %s (tienes %s). Instálala con: %s update\n", release.Version, current, buildinfo.Name)
		return err
	}

	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	self, err := a.executablePath()
	if err != nil {
		return updateError(err)
	}
	if resolved, err := filepath.EvalSymlinks(self); err == nil {
		self = resolved
	}
	// Everything is downloaded and verified before anything is replaced.
	type file struct{ dest, staged, asset string }
	files := []file{{dest: self, staged: self + ".new", asset: assetName(goosOf(plat.Kind()))}}
	if plat.Kind() == platform.WSL {
		if winHome, err := plat.WindowsHome(ctx); err == nil && fileExists(windowsBinary(winHome)) {
			dest := windowsBinary(winHome)
			files = append(files, file{dest: dest, staged: strings.TrimSuffix(dest, ".exe") + ".new.exe", asset: assetName("windows")})
		}
	}
	defer func() {
		for _, f := range files {
			_ = os.Remove(f.staged) // no-op once renamed
		}
	}()
	for _, f := range files {
		if err := client.Fetch(ctx, release, f.asset, f.staged); err != nil {
			return updateError(err)
		}
	}
	for _, f := range files {
		if err := update.Replace(f.dest, f.staged); err != nil {
			return updateError(err)
		}
		_, _ = fmt.Fprintf(a.stdout, "ACTUALIZADO  %s\n", f.dest)
	}
	if plat.Kind() == platform.WSL && fileExists(userUnitPath(plat.HomeDir(), unitName())) {
		if _, err := a.runCommand(ctx, "systemctl", "--user", "restart", unitName()); err != nil {
			_, _ = fmt.Fprintf(a.stderr, "AVISO: no se pudo reiniciar el puente: %v\n", err)
		}
	}
	_, err = fmt.Fprintf(a.stdout, "Actualizado de %s a %s.\n", current, release.Version)
	return err
}
