package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_default.could_not_save_the_configuration": "could not save the configuration: %v",
		"keys_default.default_key_s_it_was": `Default key: %s (it was already like that in %s)
`,
		"keys_default.default_key_s_saved_in": `Default key: %s (saved in %s)
`,
		"keys_default.give_only_the_name_of":               "give only the name of the key, without a path",
		"keys_default.invalid_key_name_q":                  "invalid key name: %q",
		"keys_default.remove_that_environment_variable_or": "remove that environment variable or edit the file by hand",
		"keys_default.saved_q_but_the_effective":           "saved %q, but the effective value is still %q (%s)",
		"keys_default.shows_or_changes_the_default":        "Shows or changes the default key (keys.default_key)",
		"keys_default.without_a_name_it_shows": `Without a name it shows the default key and where it comes from. With a name it saves it in the
configuration file, changing only that line (comments and the rest are kept; a .bak-<date> backup is left).`,
	})
	register(i18n.Es, map[string]string{
		"keys_default.could_not_save_the_configuration": "no se pudo guardar la configuración: %v",
		"keys_default.default_key_s_it_was": `Llave por defecto: %s (ya estaba así en %s)
`,
		"keys_default.default_key_s_saved_in": `Llave por defecto: %s (guardada en %s)
`,
		"keys_default.give_only_the_name_of":               "indica solo el nombre de la llave, sin ruta",
		"keys_default.invalid_key_name_q":                  "nombre de llave no válido: %q",
		"keys_default.remove_that_environment_variable_or": "quita esa variable de entorno o edita el archivo a mano",
		"keys_default.saved_q_but_the_effective":           "se guardó %q, pero el valor efectivo sigue siendo %q (%s)",
		"keys_default.shows_or_changes_the_default":        "Muestra o cambia la llave por defecto (keys.default_key)",
		"keys_default.without_a_name_it_shows": `Sin nombre muestra la llave por defecto y de dónde sale. Con un nombre la guarda en el archivo de
configuración, cambiando solo esa línea (se conservan comentarios y el resto; queda un respaldo .bak-<fecha>).`,
	})
}
