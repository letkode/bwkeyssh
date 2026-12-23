package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"prompt.a_required_value_is_missing": "a required value is missing: %s",
		"prompt.give_it_with_s":              "give it with %s",
		"prompt.operation_cancelled":         "operation cancelled",
		"prompt.run_the_command_in_a":        "run the command in a terminal",
		"prompt.there_are_no_options_for":    "there are no options for: %s",
	})
	register(i18n.Es, map[string]string{
		"prompt.a_required_value_is_missing": "falta un dato obligatorio: %s",
		"prompt.give_it_with_s":              "indícalo con %s",
		"prompt.operation_cancelled":         "operación cancelada",
		"prompt.run_the_command_in_a":        "ejecuta el comando en una terminal",
		"prompt.there_are_no_options_for":    "no hay opciones para: %s",
	})
}
