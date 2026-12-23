package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"root.help_command":      "help [command]",
		"root.unknown_command_q": "unknown command %q",
	})
	register(i18n.Es, map[string]string{
		"root.help_command":      "help [comando]",
		"root.unknown_command_q": "comando desconocido %q",
	})
}
