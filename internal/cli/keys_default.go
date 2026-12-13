package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func newKeysDefaultCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:   "default [nombre]",
		Short: "Muestra o cambia la llave por defecto (keys.default_key)",
		Long: "Sin nombre muestra la llave por defecto y de dónde sale. Con un nombre la guarda en el archivo de\n" +
			"configuración, cambiando solo esa línea (se conservan comentarios y el resto; queda un respaldo .bak-<fecha>).",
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
				return ui.UsageError("indica solo el nombre de la llave, sin ruta", "nombre de llave no válido: %q", args[0])
			}
			setting := "keys.default_key"
			if profile := otherProfile(l.Config); profile != "" {
				setting = "profiles." + profile + ".default_key"
			}
			changed, err := config.SetKey(l.Path, setting, newName, a.now())
			if err != nil {
				return &ui.UserError{Msg: fmt.Sprintf("no se pudo guardar la configuración: %v", err), Code: ui.ExitError, Err: err}
			}
			if changed {
				_, _ = fmt.Fprintf(a.stdout, "Llave por defecto: %s (guardada en %s)\n", newName, l.Path)
			} else {
				_, _ = fmt.Fprintf(a.stdout, "Llave por defecto: %s (ya estaba así en %s)\n", newName, l.Path)
			}
			// The file now holds the value; warn if something with more precedence hides it.
			after, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			if got := after.Config.Keys.DefaultKey; got != newName {
				return &ui.UserError{
					Msg:  fmt.Sprintf("se guardó %q, pero el valor efectivo sigue siendo %q (%s)", newName, got, originText(after.Origins["keys.default_key"])),
					Hint: "quita esa variable de entorno o edita el archivo a mano",
					Code: ui.ExitError,
				}
			}
			return nil
		},
	}
}
