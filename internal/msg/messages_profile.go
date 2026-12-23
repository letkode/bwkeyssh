package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"profile.add_name":                             "add [name]",
		"profile.bitwarden_server":                     "Bitwarden server",
		"profile.bitwarden_server_empty_bitwarden_com": "Bitwarden server (empty = bitwarden.com)",
		"profile.bw_data":                              "bw data",
		"profile.bw_session":                           "bw session",
		"profile.changes_the_profile_used_by":          "Changes the profile used by default (profile.default)",
		"profile.collection":                           "Collection",
		"profile.collection_for_the_new_keys":          "collection for the new keys (name or ID)",
		"profile.could_not_log_in_to":                  "could not log in to Bitwarden",
		"profile.could_not_save_the_configuration":     "could not save the configuration: %v",
		"profile.creates_a_profile_and_logs":           "Creates a profile and logs in to its account",
		"profile.creates_the_profile_and_in": `Creates the profile and, in a terminal, logs in with bw and lets you pick the organization and the
collection from a list (both optional). Without a terminal it uses the options you give.`,
		"profile.default_key":                "Default key",
		"profile.default_key_of_the_profile": "default key of the profile",
		"profile.default_profile_s_remember_to": `Default profile: %s. Remember to activate its account in the Bitwarden app to connect.
`,
		"profile.does_not_log_in_now": "does not log in now",
		"profile.each_profile_is_a_bitwarden": `Each profile is a Bitwarden account with its server, organization, collection, default key and hosts.
The account you already used is the profile %s. The SSH agent of the Bitwarden app offers
only the keys of the active account: to connect with a profile, activate its account in the app.`,
		"profile.for_example_company_a":        "for example: company-a",
		"profile.give_only_the_name_of":        "give only the name of the key, without a path",
		"profile.invalid_key_name_q":           "invalid key name: %q",
		"profile.invalid_scope_q":              "invalid --scope: %q",
		"profile.lists_the_profiles_marks_the": "Lists the profiles; * marks the one used by default",
		"profile.log_in_to_the_account": `Log in to the account of the profile %s:
`,
		"profile.logging_in_needs_a_terminal": "logging in needs a terminal: bw asks for the password",
		"profile.login_is_still_needed_s": `Login is still needed: %s profile login %s
`,
		"profile.login_name":                             "login <name>",
		"profile.logs_in_with_bw_to":                     "Logs in with bw to the account of a profile",
		"profile.manages_profiles_one_bitwarden_account": "Manages profiles: one Bitwarden account each",
		"profile.must_start_with_https":                  "must start with https://",
		"profile.none_for_now":                           "None for now",
		"profile.none_personal_vault":                    "None (personal vault)",
		"profile.organization":                           "Organization",
		"profile.organization_of_its_keys_name":          "organization of its keys (name or ID)",
		"profile.other_your_company_s_own":               "Other (your company's own server)",
		"profile.personal_org_or_all_default":            "personal, org or all (default: all if there is an organization)",
		"profile.profile":                                "Profile",
		"profile.profile_name_e_g_company":               "Profile name (e.g. company-a)",
		"profile.profile_s_created_in_s": `PROFILE      %s created in %s
`,
		"profile.profile_server_organization_collection_default": "PROFILE\tSERVER\tORGANIZATION\tCOLLECTION\tDEFAULT KEY",
		"profile.repeat_it_with_s_profile":                       "repeat it with: %s profile login %s",
		"profile.run_the_command_in_a":                           "run the command in a terminal",
		"profile.s_profile_add_company_a": `  %s profile add company-a
  %s profile add company-b --server https://vault.company-b.example --org "Company B" --collection Servers --no-login`,
		"profile.see_the_existing_ones_with": "see the existing ones with: %s profile list",
		"profile.server_address_https":       "Server address (https://…)",
		"profile.session_logged_in_on_the": `SESSION      logged in on the profile %s
`,
		"profile.session_the_profile_s_is": `SESSION      the profile %s is already logged in
`,
		"profile.show_name":                    "show <name>",
		"profile.shows_a_profile_where_it":     "Shows a profile, where it keeps its data and whether it is logged in",
		"profile.the_default_folder_of_bw":     "the default folder of bw",
		"profile.the_name_argument":            "the [name] argument",
		"profile.the_name_q_is_not":            "the name %q is not valid: lowercase letters, numbers and hyphens, and different from %s",
		"profile.the_profile_q_already_exists": "the profile %q already exists",
		"profile.there_is_no_profile_called":   "there is no profile called %q",
		"profile.use_it_with_s_profile": `Use it with: %s --profile %s keys list
`,
		"profile.use_name":                "use <name>",
		"profile.use_personal_org_or_all": "use personal, org or all",
	})
	register(i18n.Es, map[string]string{
		"profile.add_name":                             "add [nombre]",
		"profile.bitwarden_server":                     "Servidor de Bitwarden",
		"profile.bitwarden_server_empty_bitwarden_com": "servidor de Bitwarden (vacío = bitwarden.com)",
		"profile.bw_data":                              "Datos de bw",
		"profile.bw_session":                           "Sesión de bw",
		"profile.changes_the_profile_used_by":          "Cambia el perfil que se usa por defecto (profile.default)",
		"profile.collection":                           "Colección",
		"profile.collection_for_the_new_keys":          "colección para las llaves nuevas (nombre o ID)",
		"profile.could_not_log_in_to":                  "no se pudo iniciar sesión en Bitwarden",
		"profile.could_not_save_the_configuration":     "no se pudo guardar la configuración: %v",
		"profile.creates_a_profile_and_logs":           "Crea un perfil e inicia sesión en su cuenta",
		"profile.creates_the_profile_and_in": `Crea el perfil y, en una terminal, inicia sesión con bw y deja elegir de una lista la organización y la
colección (ambas opcionales). Sin terminal usa las opciones que le des.`,
		"profile.default_key":                "Llave por defecto",
		"profile.default_key_of_the_profile": "llave por defecto del perfil",
		"profile.default_profile_s_remember_to": `Perfil por defecto: %s. Recuerda activar su cuenta en la app de Bitwarden para conectar.
`,
		"profile.does_not_log_in_now": "no inicia sesión ahora",
		"profile.each_profile_is_a_bitwarden": `Cada perfil es una cuenta de Bitwarden con su servidor, organización, colección, llave por defecto y hosts.
La cuenta que ya usabas es el perfil %s. El agente SSH de la app de Bitwarden ofrece
solo las llaves de la cuenta activa: para conectar con un perfil, activa su cuenta en la app.`,
		"profile.for_example_company_a":        "por ejemplo: empresa-a",
		"profile.give_only_the_name_of":        "indica solo el nombre de la llave, sin ruta",
		"profile.invalid_key_name_q":           "nombre de llave no válido: %q",
		"profile.invalid_scope_q":              "--scope no válido: %q",
		"profile.lists_the_profiles_marks_the": "Lista los perfiles; * marca el que se usa por defecto",
		"profile.log_in_to_the_account": `Inicia sesión en la cuenta del perfil %s:
`,
		"profile.logging_in_needs_a_terminal": "iniciar sesión necesita una terminal: bw pide la contraseña",
		"profile.login_is_still_needed_s": `Falta iniciar sesión: %s profile login %s
`,
		"profile.login_name":                             "login <nombre>",
		"profile.logs_in_with_bw_to":                     "Inicia sesión con bw en la cuenta de un perfil",
		"profile.manages_profiles_one_bitwarden_account": "Administra los perfiles: una cuenta de Bitwarden cada uno",
		"profile.must_start_with_https":                  "debe empezar por https://",
		"profile.none_for_now":                           "Ninguna por ahora",
		"profile.none_personal_vault":                    "Ninguna (bóveda personal)",
		"profile.organization":                           "Organización",
		"profile.organization_of_its_keys_name":          "organización de sus llaves (nombre o ID)",
		"profile.other_your_company_s_own":               "Otro (servidor propio de la empresa)",
		"profile.personal_org_or_all_default":            "personal, org o all (por defecto: all si hay organización)",
		"profile.profile":                                "Perfil",
		"profile.profile_name_e_g_company":               "Nombre del perfil (p. ej. empresa-a)",
		"profile.profile_s_created_in_s": `PERFIL       %s creado en %s
`,
		"profile.profile_server_organization_collection_default": "PERFIL\tSERVIDOR\tORGANIZACIÓN\tCOLECCIÓN\tLLAVE POR DEFECTO",
		"profile.repeat_it_with_s_profile":                       "repítelo con: %s profile login %s",
		"profile.run_the_command_in_a":                           "ejecuta el comando en una terminal",
		"profile.s_profile_add_company_a": `  %s profile add empresa-a
  %s profile add empresa-b --server https://vault.empresa-b.example --org "Empresa B" --collection Servidores --no-login`,
		"profile.see_the_existing_ones_with": "mira los que hay con: %s profile list",
		"profile.server_address_https":       "Dirección del servidor (https://…)",
		"profile.session_logged_in_on_the": `SESIÓN       iniciada en el perfil %s
`,
		"profile.session_the_profile_s_is": `SESIÓN       el perfil %s ya tiene la sesión iniciada
`,
		"profile.show_name":                    "show <nombre>",
		"profile.shows_a_profile_where_it":     "Muestra un perfil, dónde guarda sus datos y si tiene la sesión iniciada",
		"profile.the_default_folder_of_bw":     "la carpeta por defecto de bw",
		"profile.the_name_argument":            "el argumento [nombre]",
		"profile.the_name_q_is_not":            "el nombre %q no sirve: minúsculas, números y guiones, y distinto de %s",
		"profile.the_profile_q_already_exists": "el perfil %q ya existe",
		"profile.there_is_no_profile_called":   "no hay un perfil llamado %q",
		"profile.use_it_with_s_profile": `Úsalo con: %s --profile %s keys list
`,
		"profile.use_name":                "use <nombre>",
		"profile.use_personal_org_or_all": "usa personal, org o all",
	})
}
