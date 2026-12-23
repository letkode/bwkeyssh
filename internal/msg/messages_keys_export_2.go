package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_export.exported_s_s_s": `Exported %s (%s, %s)
`,
	})
	register(i18n.Es, map[string]string{
		"keys_export.exported_s_s_s": `Exportada %s (%s, %s)
`,
	})
}
