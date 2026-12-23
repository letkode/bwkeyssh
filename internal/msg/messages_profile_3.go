package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"profile.prefix": "Prefix",
		"profile.scope":  "Scope",
		"profile.server": "Server",
	})
	register(i18n.Es, map[string]string{
		"profile.prefix": "Prefijo",
		"profile.scope":  "Alcance",
		"profile.server": "Servidor",
	})
}
