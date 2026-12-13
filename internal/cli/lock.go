package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/vault"
)

func newLockCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "lock",
		Short: "Bloquea Bitwarden y borra la sesión guardada",
		Long: "Borra la caché de sesión de " + buildinfo.Name + " y ejecuta bw lock. Úsalo al terminar de trabajar\n" +
			"con las llaves; la próxima vez se pedirá la contraseña maestra.",
		Example: "  " + buildinfo.Name + " lock",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			// Without --profile every account is locked: leaving one open is
			// not what "I am done" means.
			configs := []config.Config{l.Config}
			if a.opts.Profile == "" {
				configs = configs[:0]
				for _, name := range l.Config.ProfileNames() {
					cfg := l.Config
					cfg.ActiveProfile = name
					configs = append(configs, cfg)
				}
			}
			var failed error
			for _, cfg := range configs {
				// Lock never asks for anything: it only needs the cache and bw.
				v := a.newBW(cfg, plat, a.askPrompter())
				err := v.Lock(cmd.Context())
				// Locking everything: an account that never signed in has
				// nothing to lock.
				if errors.Is(err, vault.ErrNotLoggedIn) && len(configs) > 1 {
					continue
				}
				if err != nil {
					failed = errors.Join(failed, fmt.Errorf("perfil %s: %w", cfg.ActiveProfile, err))
				}
			}
			if failed != nil {
				return vaultUserError(failed)
			}
			_, err = fmt.Fprintln(a.stdout, "Bitwarden bloqueado y sesión borrada.")
			return err
		},
	}
}
