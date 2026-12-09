package cli

import (
	"fmt"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

func newKeysCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:   "keys",
		Short: "Lista, genera .pub, importa y exporta llaves SSH de Bitwarden",
		Example: "  " + name + " keys list\n  " + name + " keys pub -a\n  " + name + " keys import ~/.ssh\n" +
			"  " + name + " keys export mi-servidor -f ppk",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newKeysListCmd(a), newKeysPubCmd(a), newKeysImportCmd(a), newKeysExportCmd(a), newKeysDefaultCmd(a))
	return cmd
}

// overridesFrom turns the flags the user set into configuration overrides.
// mapping goes from flag name to configuration key.
func overridesFrom(cmd *cobra.Command, mapping map[string]string) []config.Override {
	var out []config.Override
	for flag, key := range mapping {
		if f := cmd.Flags().Lookup(flag); f != nil && f.Changed {
			out = append(out, config.Override{Key: key, Value: f.Value.String(), Flag: "--" + flag})
		}
	}
	return out
}

type keyRow struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Type           string `json:"type"`
	Fingerprint    string `json:"fingerprint"`
	Scope          string `json:"scope"`
	OrganizationID string `json:"organizationId,omitempty"`
}

// fingerprintOf returns the item's fingerprint, computing it from the public
// key when Bitwarden did not store one.
func fingerprintOf(it vault.Item) string {
	if it.Fingerprint != "" {
		return it.Fingerprint
	}
	if pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(it.PublicKey)); err == nil {
		return keys.Fingerprint(pub)
	}
	return ""
}

func typeOf(it vault.Item) string {
	if pub, _, _, _, err := ssh.ParseAuthorizedKey([]byte(it.PublicKey)); err == nil {
		return keys.Algorithm(pub)
	}
	return "?"
}

func newKeysListCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:   "list",
		Short: "Lista las llaves SSH guardadas en Bitwarden",
		Long: "Lista las llaves SSH (elementos de tipo llave SSH) de la bóveda: nombre sin prefijo, tipo,\n" +
			"huella y alcance. Sincroniza antes; si no puede, avisa y usa los datos locales.",
		Example: "  " + name + " keys list\n  " + name + " keys list --scope all --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := cmd.Context()
			l, err := a.loadConfig(overridesFrom(cmd, map[string]string{"scope": "bitwarden.scope"}))
			if err != nil {
				return err
			}
			v, err := a.openVault(ctx, l.Config, syncBestEffort)
			if err != nil {
				return err
			}
			scope, err := scopeFor(ctx, v, l.Config)
			if err != nil {
				return err
			}
			items, err := v.ListSSHKeys(ctx, scope)
			if err != nil {
				return vaultUserError(err)
			}
			rows := make([]keyRow, 0, len(items))
			for _, it := range items {
				row := keyRow{
					ID: it.ID, Name: vault.DisplayName(it.Name, l.Config.Bitwarden.ItemPrefix),
					Type: typeOf(it), Fingerprint: fingerprintOf(it), Scope: "personal", OrganizationID: it.OrganizationID,
				}
				if it.OrganizationID != "" {
					row.Scope = "org"
				}
				rows = append(rows, row)
			}
			if a.opts.JSON {
				return writeJSON(a.stdout, rows)
			}
			if len(rows) == 0 {
				_, err = fmt.Fprintf(a.stdout, "No hay llaves SSH en Bitwarden (alcance: %s).\n", scope.Kind)
				return err
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, "NOMBRE\tTIPO\tHUELLA\tALCANCE")
			for _, r := range rows {
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.Name, r.Type, r.Fingerprint, r.Scope)
			}
			return tw.Flush()
		},
	}
	cmd.Flags().String("scope", "", "personal, org o all (por defecto: bitwarden.scope)")
	return cmd
}

// findItems matches names (case-insensitive, optional .pub suffix) against
// the listed items. It fails, listing the available names, if one is unknown
// or ambiguous.
func findItems(items []vault.Item, prefix string, names []string) ([]vault.Item, error) {
	var out []vault.Item
	for _, want := range names {
		norm := strings.TrimSuffix(strings.ToLower(want), ".pub")
		var matches []vault.Item
		for _, it := range items {
			if strings.EqualFold(vault.DisplayName(it.Name, prefix), norm) {
				matches = append(matches, it)
			}
		}
		switch len(matches) {
		case 1:
			out = append(out, matches[0])
		case 0:
			return nil, &ui.UserError{
				Msg:  fmt.Sprintf("no hay una llave llamada %q en Bitwarden", want),
				Hint: "disponibles: " + strings.Join(displayNames(items, prefix), ", "),
				Code: ui.ExitError,
			}
		default:
			return nil, &ui.UserError{
				Msg:  fmt.Sprintf("hay %d llaves llamadas %q en Bitwarden", len(matches), want),
				Hint: "renombra una de ellas en Bitwarden",
				Code: ui.ExitError,
			}
		}
	}
	return out, nil
}

func displayNames(items []vault.Item, prefix string) []string {
	names := make([]string, len(items))
	for i, it := range items {
		names[i] = vault.DisplayName(it.Name, prefix)
	}
	return names
}
