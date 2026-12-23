package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"uninstall.socket_removed_s": "socket removed: %s",
	})
	register(i18n.Es, map[string]string{
		"uninstall.socket_removed_s": "socket eliminado: %s",
	})
}
