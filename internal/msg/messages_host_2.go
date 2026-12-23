package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host.s_host_add_my_server": `  %s host add my-server server.example.com deploy
  %s host list
  %s host rm my-server`,
	})
	register(i18n.Es, map[string]string{
		"host.s_host_add_my_server": `  %s host add mi-servidor servidor.ejemplo.com deploy
  %s host list
  %s host rm mi-servidor`,
	})
}
