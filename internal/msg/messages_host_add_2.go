package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_add.add_alias_host_user_port": "add [alias] [host] [user] [port]",
		"host_add.s_host_add_my_server": `  %s host add my-server server.example.com deploy 2222 --key my-server
  %s host add production prod.example.com ubuntu --new-key
  %s host add my-server-gw server.example.com deploy --agent`,
	})
	register(i18n.Es, map[string]string{
		"host_add.add_alias_host_user_port": "add [alias] [host] [usuario] [puerto]",
		"host_add.s_host_add_my_server": `  %s host add mi-servidor servidor.ejemplo.com deploy 2222 --key mi-servidor
  %s host add produccion prod.ejemplo.com ubuntu --new-key
  %s host add mi-servidor-gw servidor.ejemplo.com deploy --agent`,
	})
}
