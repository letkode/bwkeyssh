package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"update.updated_s": `UPDATED      %s
`,
	})
	register(i18n.Es, map[string]string{
		"update.updated_s": `ACTUALIZADO  %s
`,
	})
}
