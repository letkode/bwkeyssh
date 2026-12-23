package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_import.as_s":   "as %s",
		"keys_import.as_s_s": "as %s%s",
		"keys_import.deleted_s": `DELETED    %s
`,
		"keys_import.import_paths": "import [paths...]",
		"keys_import.totals_d_s_d_s": `
Totals: %d %s, %d %s, %d %s, %d %s, %d %s
`,
		"keys_import.wrong_passphrase": "wrong passphrase",
	})
	register(i18n.Es, map[string]string{
		"keys_import.as_s":   "como %s",
		"keys_import.as_s_s": "como %s%s",
		"keys_import.deleted_s": `BORRADA    %s
`,
		"keys_import.import_paths": "import [rutas...]",
		"keys_import.totals_d_s_d_s": `
Totales: %d %s, %d %s, %d %s, %d %s, %d %s
`,
		"keys_import.wrong_passphrase": "passphrase incorrecta",
	})
}
