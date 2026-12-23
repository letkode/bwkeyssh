package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_list.alias_server_user_port_key": "ALIAS\tSERVER\tUSER\tPORT\tKEY\tTARGET",
		"host_list.removed_s_s_s": `REMOVED      %s (%s, %s)
`,
		"host_list.s_host_rm_my_server": "  %s host rm my-server",
	})
	register(i18n.Es, map[string]string{
		"host_list.alias_server_user_port_key": "ALIAS\tSERVIDOR\tUSUARIO\tPUERTO\tLLAVE\tDESTINO",
		"host_list.removed_s_s_s": `QUITADO      %s (%s, %s)
`,
		"host_list.s_host_rm_my_server": "  %s host rm mi-servidor",
	})
}
