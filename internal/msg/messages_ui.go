package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"ui.error_label":  "Error: %s\n",
		"ui.detail_label": "Detail: %s\n",
		"ui.hint_label":   "Hint: %s\n",
		"ui.yes":          "Yes",
	})
	register(i18n.Es, map[string]string{
		"ui.error_label":  "Error: %s\n",
		"ui.detail_label": "Detalle: %s\n",
		"ui.hint_label":   "Sugerencia: %s\n",
		"ui.yes":          "Sí",
	})
}
