package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"config.default": "default",
		"config.file_s":  "file %s",
		"config.file_s_s_profile_s": `File: %s%s
Profile: %s

`,
		"config.fix_it_or_delete_it":               "fix it, or delete it to use the default values",
		"config.invalid_value_q_for_s":             "invalid value %q for %s (%s)",
		"config.it_does_not_exist_the":             " (it does not exist: the default values are used)",
		"config.option_s":                          "option %s",
		"config.s_line_d":                          "%s, line %d",
		"config.shows_the_configuration_and_where": "Shows the configuration and where the file is",
		"config.shows_the_effective_value_of": `Shows the effective value of each key and where it comes from: default value, file,
environment variable (%s<SECTION>_<KEY>) or command line option.
Precedence: options > environment > file > default values.`,
		"config.shows_the_effective_value_of_2": "Shows the effective value of each key and its origin",
		"config.shows_the_path_of_the":          "Shows the path of the configuration file",
		"config.the_configuration_file_is_not":  "the configuration file is not valid (%s): %s",
		"config.the_valid_keys_are_s":           "the valid keys are: %s",
		"config.there_is_no_profile_called":     "there is no profile called %q",
		"config.unknown_configuration_key_q_s":  "unknown configuration key %q (%s)",
		"config.use_a_whole_number":             "use a whole number",
		"config.use_true_or_false":              "use true or false",
		"config.variable_s":                     "variable %s",
	})
	register(i18n.Es, map[string]string{
		"config.default": "por defecto",
		"config.file_s":  "archivo %s",
		"config.file_s_s_profile_s": `Archivo: %s%s
Perfil: %s

`,
		"config.fix_it_or_delete_it":               "corrígelo, o bórralo para usar los valores por defecto",
		"config.invalid_value_q_for_s":             "valor %q no válido para %s (%s)",
		"config.it_does_not_exist_the":             " (no existe: se usan los valores por defecto)",
		"config.option_s":                          "opción %s",
		"config.s_line_d":                          "%s, línea %d",
		"config.shows_the_configuration_and_where": "Muestra la configuración y dónde está el archivo",
		"config.shows_the_effective_value_of": `Muestra el valor efectivo de cada clave y de dónde sale: valor por defecto, archivo,
variable de entorno (%s<SECCIÓN>_<CLAVE>) u opción de la línea de comandos.
Precedencia: opciones > entorno > archivo > valores por defecto.`,
		"config.shows_the_effective_value_of_2": "Muestra el valor efectivo de cada clave y su origen",
		"config.shows_the_path_of_the":          "Muestra la ruta del archivo de configuración",
		"config.the_configuration_file_is_not":  "el archivo de configuración no es válido (%s): %s",
		"config.the_valid_keys_are_s":           "las claves válidas son: %s",
		"config.there_is_no_profile_called":     "no hay un perfil llamado %q",
		"config.unknown_configuration_key_q_s":  "clave de configuración desconocida %q (%s)",
		"config.use_a_whole_number":             "usa un número entero",
		"config.use_true_or_false":              "usa true o false",
		"config.variable_s":                     "variable %s",
	})
}
