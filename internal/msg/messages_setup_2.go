package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"setup.detail_v": `Detail: %v
`,
		"setup.downloading_bw": "Downloading bw…",
		"setup.warn":           "WARN",
	})
	register(i18n.Es, map[string]string{
		"setup.detail_v": `Detalle: %v
`,
		"setup.downloading_bw": "Descargando bw…",
		"setup.warn":           "AVISO",
	})
}
