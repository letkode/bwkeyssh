package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"setup_wsl.linger_turned_on": "linger turned on",
	})
	register(i18n.Es, map[string]string{
		"setup_wsl.linger_turned_on": "linger activado",
	})
}
