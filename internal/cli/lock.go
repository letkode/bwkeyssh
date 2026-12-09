package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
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
			// Lock never asks for anything: it only needs the cache and bw.
			v := a.newBW(l.Config, plat, a.askPrompter())
			if err := v.Lock(cmd.Context()); err != nil {
				return vaultUserError(err)
			}
			_, err = fmt.Fprintln(a.stdout, "Bitwarden bloqueado y sesión borrada.")
			return err
		},
	}
}
