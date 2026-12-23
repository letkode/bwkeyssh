package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"lock.profile_s_w": "profile %s: %w",
	})
	register(i18n.Es, map[string]string{
		"lock.profile_s_w": "perfil %s: %w",
	})
}
