package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_add.generated": "Generated",
		"host_add.port":      "Port",
		"host_add.updated":   "UPDATED",
	})
	register(i18n.Es, map[string]string{
		"host_add.generated": "Generada",
		"host_add.port":      "Puerto",
		"host_add.updated":   "ACTUALIZADO",
	})
}
