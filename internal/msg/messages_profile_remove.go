package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"profile_remove.bw_session_of_the_profile":    "bw session of the profile deleted: %s",
		"profile_remove.could_not_delete_the_data":    "could not delete the data of %s: %v",
		"profile_remove.could_not_delete_the_saved":   "could not delete the saved session: %v",
		"profile_remove.could_not_remove_the_profile": "could not remove the profile from the configuration: %v",
		"profile_remove.d_step_s_were_left":           "%d step(s) were left incomplete",
		"profile_remove.deletes_from_the_machine_what": `Deletes from the machine what belongs to that profile: its hosts, the .pub files it wrote, its saved session, its bw
login and its block in the configuration. The other profiles stay the same and Bitwarden is not touched.`,
		"profile_remove.deletes_without_asking":           "deletes without asking",
		"profile_remove.nothing_was_removed":              "Nothing was removed.",
		"profile_remove.profile_s_removed_from_s":         "profile %s removed from %s",
		"profile_remove.remove_the_profile_s_with":        "Remove the profile %s with its hosts, its .pub files and its session on this machine?",
		"profile_remove.removes_a_profile_with_its":       "Removes a profile with its hosts, its .pub files and its data on this machine",
		"profile_remove.removing_the_profile_s_deletes":   "removing the profile %s deletes its hosts and its data: confirm it",
		"profile_remove.repeat_with_s":                    "repeat with --%s",
		"profile_remove.rm_name":                          "rm <name>",
		"profile_remove.s_is_the_main_account":            "%s is the main account and cannot be removed by itself",
		"profile_remove.the_account_in_bitwarden_was":     "the account in Bitwarden was not touched",
		"profile_remove.the_default_profile_is_s":         "the default profile is %s again",
		"profile_remove.to_remove_everything_s_uninstall": "to remove everything: %s uninstall",
	})
	register(i18n.Es, map[string]string{
		"profile_remove.bw_session_of_the_profile":    "sesión de bw del perfil borrada: %s",
		"profile_remove.could_not_delete_the_data":    "no se pudieron borrar los datos de %s: %v",
		"profile_remove.could_not_delete_the_saved":   "no se pudo borrar la sesión guardada: %v",
		"profile_remove.could_not_remove_the_profile": "no se pudo quitar el perfil de la configuración: %v",
		"profile_remove.d_step_s_were_left":           "quedaron %d paso(s) sin completar",
		"profile_remove.deletes_from_the_machine_what": `Borra del equipo lo que es de ese perfil: sus hosts, los .pub que escribió, su sesión guardada, su inicio
de sesión de bw y su bloque en la configuración. Los demás perfiles quedan igual y Bitwarden no se toca.`,
		"profile_remove.deletes_without_asking":           "borra sin preguntar",
		"profile_remove.nothing_was_removed":              "No se quitó nada.",
		"profile_remove.profile_s_removed_from_s":         "perfil %s quitado de %s",
		"profile_remove.remove_the_profile_s_with":        "¿Quitar el perfil %s con sus hosts, sus .pub y su sesión en este equipo?",
		"profile_remove.removes_a_profile_with_its":       "Quita un perfil con sus hosts, sus .pub y sus datos en este equipo",
		"profile_remove.removing_the_profile_s_deletes":   "quitar el perfil %s borra sus hosts y sus datos: confírmalo",
		"profile_remove.repeat_with_s":                    "repite con --%s",
		"profile_remove.rm_name":                          "rm <nombre>",
		"profile_remove.s_is_the_main_account":            "%s es la cuenta principal y no se quita sola",
		"profile_remove.the_account_in_bitwarden_was":     "la cuenta en Bitwarden no se tocó",
		"profile_remove.the_default_profile_is_s":         "el perfil por defecto vuelve a ser %s",
		"profile_remove.to_remove_everything_s_uninstall": "para quitar todo: %s uninstall",
	})
}
