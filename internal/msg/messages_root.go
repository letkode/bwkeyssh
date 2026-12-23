package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"root.assumes_yes_in_non_destructive":   "assumes \"yes\" in non-destructive confirmations",
		"root.invalid_option_v":                 "invalid option: %v",
		"root.json_output_in_the_commands":      "JSON output (in the commands that support it)",
		"root.never_asks_fails_if_something":    "never asks; fails if something is missing",
		"root.path_of_the_configuration_file":   "path of the configuration file",
		"root.profile_bitwarden_account_to_use": "profile (Bitwarden account) to use",
		"root.run_s_help":                       "run %s --help",
		"root.s_takes_no_arguments_got":         "%s takes no arguments (got %q)",
		"root.s_uses_bitwarden_as_the": `%s uses Bitwarden as the manager and agent of SSH keys on Windows, WSL, Linux and macOS.
Private keys live only in Bitwarden; %s sets the machine up, migrates keys,
generates the .pub files and manages the SSH configuration.`,
		"root.shows_more_detail":          "shows more detail",
		"root.shows_the_help":             "shows the help",
		"root.shows_the_help_of_a":        "Shows the help of a command",
		"root.ssh_keys_in_bitwarden_with": "SSH keys in Bitwarden, with no private keys on disk",
		"root.usage_if_runnable_useline_end": `Usage:{{if .Runnable}}
  {{useLine .}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [command]{{end}}{{if gt (len .Aliases) 0}}

Aliases:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Examples:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Commands:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Options:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Global options:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.{{end}}
`,
	})
	register(i18n.Es, map[string]string{
		"root.assumes_yes_in_non_destructive":   "asume \"sí\" en confirmaciones no destructivas",
		"root.invalid_option_v":                 "opción inválida: %v",
		"root.json_output_in_the_commands":      "salida en JSON (en los comandos que lo admiten)",
		"root.never_asks_fails_if_something":    "nunca pregunta; falla si falta un dato",
		"root.path_of_the_configuration_file":   "ruta del archivo de configuración",
		"root.profile_bitwarden_account_to_use": "perfil (cuenta de Bitwarden) a usar",
		"root.run_s_help":                       "ejecuta %s --help",
		"root.s_takes_no_arguments_got":         "%s no recibe argumentos (recibió %q)",
		"root.s_uses_bitwarden_as_the": `%s usa Bitwarden como gestor y agente de llaves SSH en Windows, WSL, Linux y macOS.
Las llaves privadas viven solo en Bitwarden; %s prepara el equipo, migra llaves,
genera los .pub y administra la configuración SSH.`,
		"root.shows_more_detail":          "muestra más detalle",
		"root.shows_the_help":             "muestra la ayuda",
		"root.shows_the_help_of_a":        "Muestra la ayuda de un comando",
		"root.ssh_keys_in_bitwarden_with": "Llaves SSH en Bitwarden, sin llaves privadas en el disco",
		"root.usage_if_runnable_useline_end": `Uso:{{if .Runnable}}
  {{useLine .}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [comando]{{end}}{{if gt (len .Aliases) 0}}

Alias:
  {{.NameAndAliases}}{{end}}{{if .HasExample}}

Ejemplos:
{{.Example}}{{end}}{{if .HasAvailableSubCommands}}

Comandos:{{range .Commands}}{{if .IsAvailableCommand}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Opciones:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Opciones globales:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Usa "{{.CommandPath}} [comando] --help" para más información sobre un comando.{{end}}
`,
	})
}
