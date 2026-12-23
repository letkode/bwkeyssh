package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"uninstall.hosts_deleted_s": "hosts deleted: %s",
	})
	register(i18n.Es, map[string]string{
		"uninstall.hosts_deleted_s": "hosts borrados: %s",
	})
}
