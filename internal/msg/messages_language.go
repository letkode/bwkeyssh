package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"config.set_short":                        "Changes a configuration value (for now, ui.language)",
		"config.set_long":                         "Saves ui.language (en or es) in the configuration file, changing only that line (comments and the rest are\nkept; a .bak-<date> backup is left). It is the language of every text; BWKEYSSH_LANG overrides it.",
		"config.set_example":                      "  %s config set ui.language es\n  %s config set ui.language en",
		"config.set_needs_two":                    "config set needs a key and a value",
		"config.set_only_language":                "for now only ui.language can be changed with config set",
		"config.set_unsupported_key":              "%q cannot be changed with config set",
		"config.set_use_en_or_es":                 "use en or es",
		"config.set_invalid_language":             "invalid language: %q",
		"config.set_saved":                        "Language saved: %s (%s)\n",
		"config.set_unchanged":                    "The language was already %s (%s)\n",
		"setup.language_saved":                    "language: %s (saved in %s)",
		"root.options_placeholder":                "[options]",
		"config.could_not_save_the_configuration": "could not save the configuration: %v",
	})
	register(i18n.Es, map[string]string{
		"config.set_short":                        "Cambia un valor de la configuración (por ahora, ui.language)",
		"config.set_long":                         "Guarda ui.language (en o es) en el archivo de configuración, cambiando solo esa línea (se conservan comentarios\ny el resto; queda un respaldo .bak-<fecha>). Es el idioma de todos los textos; BWKEYSSH_LANG lo reemplaza.",
		"config.set_example":                      "  %s config set ui.language es\n  %s config set ui.language en",
		"config.set_needs_two":                    "config set necesita una clave y un valor",
		"config.set_only_language":                "por ahora solo se puede cambiar ui.language con config set",
		"config.set_unsupported_key":              "%q no se puede cambiar con config set",
		"config.set_use_en_or_es":                 "usa en o es",
		"config.set_invalid_language":             "idioma no válido: %q",
		"config.set_saved":                        "Idioma guardado: %s (%s)\n",
		"config.set_unchanged":                    "El idioma ya era %s (%s)\n",
		"setup.language_saved":                    "idioma: %s (guardado en %s)",
		"root.options_placeholder":                "[opciones]",
		"config.could_not_save_the_configuration": "no se pudo guardar la configuración: %v",
	})
}
