package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_list.agent":   "(agent)",
		"host_list.profile": "\tPROFILE",
	})
	register(i18n.Es, map[string]string{
		"host_list.agent":   "(agente)",
		"host_list.profile": "\tPERFIL",
	})
}
