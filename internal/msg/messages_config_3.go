package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"config.allowed_values_s": "allowed values: %s",
		"config.profiles_s":       "profiles: %s",
	})
	register(i18n.Es, map[string]string{
		"config.allowed_values_s": "valores permitidos: %s",
		"config.profiles_s":       "perfiles: %s",
	})
}
