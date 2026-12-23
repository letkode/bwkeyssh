package cli

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/update"
	kit "go.letkode.cl/cli-kit/update"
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
func (a *app) releaseClient() (kit.Client, error) {
	if a.releases != nil {
		return a.releases()
	}
	key, err := update.PublicKey()
	if err != nil {
		return kit.Client{}, err
	}
	return newReleaseClient(key, a.getenv(buildinfo.EnvPrefix()+"GITHUB_TOKEN")), nil
}

// newReleaseClient reads the releases of this program.
func newReleaseClient(key ed25519.PublicKey, token string) kit.Client {
	// Releases are tagged v<version>, and Version builds the tag from this prefix.
	return kit.Client{Repo: buildinfo.Repo, PublicKey: key, Token: token, TagPrefix: "v"}
}

// downloadWindowsBinary gets the Windows executable of this same release.
func (s *setupRun) downloadWindowsBinary(dest string) error {
	if !kit.IsRelease(buildinfo.Version) {
		return errors.New(msg.T("update.this_program_is_not_from"))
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
		Use:     "update",
		Short:   msg.T("update.updates_this_program_to_the"),
		Long:    fmt.Sprintf(msg.T("update.downloads_the_latest_version_from"), buildinfo.Repo),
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
	cmd.Flags().BoolVar(&check, "check", false, msg.T("update.only_says_whether_there_is"))
	cmd.Flags().BoolVar(&force, "force", false, msg.T("update.installs_the_latest_version_even"))
	return cmd
}

func updateError(err error) error {
	hint := fmt.Sprintf(msg.T("update.try_again_later_or_download"), buildinfo.Repo)
	switch {
	case errors.Is(err, kit.ErrNoPublicKey):
		return &ui.UserError{Msg: msg.T("update.this_program_does_not_carry"), Hint: hint, Code: ui.ExitError, Err: err}
	case errors.Is(err, kit.ErrUnsigned):
		return &ui.UserError{Msg: msg.T("update.the_published_version_is_not"), Hint: hint, Code: ui.ExitError, Err: err}
	}
	return &ui.UserError{Msg: fmt.Sprintf(msg.T("update.could_not_update_v"), err), Hint: hint, Code: ui.ExitError, Err: err}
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
		if !kit.IsRelease(current) {
			return &ui.UserError{Msg: fmt.Sprintf(msg.T("update.this_program_is_a_development"), current), Hint: fmt.Sprintf(msg.T("update.use_force_to_install_s"), release.Version), Code: ui.ExitError}
		}
		if !kit.Newer(release.Version, current) {
			_, err = fmt.Fprintf(a.stdout, msg.T("update.you_already_have_the_latest"), current)
			return err
		}
	}
	if check {
		_, err = fmt.Fprintf(a.stdout, msg.T("update.a_new_version_is_available"), release.Version, current, buildinfo.Name)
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
		_, _ = fmt.Fprintf(a.stdout, msg.T("update.updated_s"), f.dest)
	}
	if plat.Kind() == platform.WSL && fileExists(userUnitPath(plat.HomeDir(), unitName())) {
		if _, err := a.runCommand(ctx, "systemctl", "--user", "restart", unitName()); err != nil {
			_, _ = fmt.Fprintf(a.stderr, msg.T("update.warning_could_not_restart_the"), err)
		}
	}
	_, err = fmt.Fprintf(a.stdout, msg.T("update.updated_from_s_to_s"), current, release.Version)
	return err
}
