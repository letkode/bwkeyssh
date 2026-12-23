package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_default.default_name": "default [name]",
	})
	register(i18n.Es, map[string]string{
		"keys_default.default_name": "default [nombre]",
	})
}
