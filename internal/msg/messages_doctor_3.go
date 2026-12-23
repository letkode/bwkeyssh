package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"doctor.cause": "Cause",
		"doctor.fix":   "Fix",
		"doctor.warn":  "WARN",
	})
	register(i18n.Es, map[string]string{
		"doctor.cause": "Causa",
		"doctor.fix":   "Arreglo",
		"doctor.warn":  "AVISO",
	})
}
