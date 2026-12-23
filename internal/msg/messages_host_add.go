package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_add.added":                             "ADDED",
		"host_add.adds_or_updates_a_host":            "Adds or updates a host in the SSH configuration",
		"host_add.choose_only_one_way_of":            "choose only one way of giving the key",
		"host_add.collection_of_the_new_key":         "collection of the new key (name or ID)",
		"host_add.could_not_create_the_key":          "could not create the key in Bitwarden: %v",
		"host_add.could_not_write_the_configuration": "could not write the configuration of %d destination(s)",
		"host_add.created_key_s_in_bitwarden": `CREATED      key %s in Bitwarden (%s)
`,
		"host_add.creates_a_new_ed25519_key": "creates a new Ed25519 key for this host",
		"host_add.give_a_port_between_1":     "give a port between 1 and 65535",
		"host_add.give_key_or_set_keys":      "give --key or set keys.default_key",
		"host_add.give_only_the_name_of":     "give only the name of the key, without a path",
		"host_add.give_the_server":           "give the server",
		"host_add.host_alias":                "Host alias",
		"host_add.invalid_key_name_q":        "invalid key name: %q",
		"host_add.key_new_key_and_agent":     "--key, --new-key and --agent cannot be combined",
		"host_add.name_of_the_bitwarden_key": "name of the Bitwarden key the host will use",
		"host_add.next_step_authorize_the_key": `
Next step: authorize the key on the server, with a key that already has access:
  %s host authorize %s
or, by hand:
  %s
`,
		"host_add.no_changes":                               "NO CHANGES",
		"host_add.no_identityfile_the_client_uses":          "no IdentityFile: the client uses the agent (clients that do not accept a .pub)",
		"host_add.organization_of_the_new_key":              "organization of the new key (name or ID)",
		"host_add.pick_another_alias":                       "pick another alias",
		"host_add.reuses_the_open_connection_controlmaster": "reuses the open connection (ControlMaster; not on Windows)",
		"host_add.server_name_or_ip":                        "Server (name or IP)",
		"host_add.the_alias_argument":                       "the [alias] argument",
		"host_add.the_alias_q_cannot_be":                    "the alias %q cannot be used as a key name",
		"host_add.the_alias_q_is_not":                       "the alias %q is not valid: no spaces or wildcards (* ? ! ,)",
		"host_add.the_bitwarden_key_q_has":                  "the Bitwarden key %q has no public key",
		"host_add.the_host_argument":                        "the [host] argument",
		"host_add.the_host_q_already_belongs":               "the host %q already belongs to the profile %s",
		"host_add.the_port_must_be_between":                 "the port must be between 1 and 65535",
		"host_add.the_server_of_q_is":                       "the server of %q is missing",
		"host_add.there_is_no_valid_default":                "there is no valid default key (%q)",
		"host_add.use_another_alias_or_update":              "use another alias, or update it with --profile %s",
		"host_add.user_empty_the_one_ssh":                   "User (empty = the one ssh uses)",
		"host_add.warning_s_is_missing_without": `WARNING: %s is missing; without it ssh will not use the key. Run: %s keys pub %s%s
`,
		"host_add.warning_s_is_the_default": `WARNING: %s is the default key: it gives access to all the servers that accept it.
         For production or clients use --new-key (one key per host).
`,
		"host_add.warning_there_is_already_a": `WARNING: there is already a key %q in Bitwarden; it is reused instead of creating another.
`,
		"host_add.warning_windows_ssh_does_not": `WARNING: Windows ssh does not support ControlMaster; the host of %s is left without it.
`,
		"host_add.where_to_write_on_wsl": "where to write on WSL: windows, local or both",
		"host_add.writes_the_host_block_of": `Writes the Host block of <alias> and asks for whatever is missing. How the key is chosen:
  --key <name>    uses that key (IdentityFile ~/.ssh/<name>.pub + IdentitiesOnly yes)
  (nothing)       uses the default key (keys.default_key); it gives access to everything that accepts it
  --new-key       creates a new Ed25519 key in Bitwarden named after the alias and uses it
  --agent         no IdentityFile, only for clients that do not accept a .pub; the server may reject them
                  if the agent has many keys. The current JetBrains Gateway works with --key; on Windows
                  it writes IdentityAgent %s

On WSL it writes the WSL config and the Windows one (--target both, or windows with --agent).
Running it again with the same data changes nothing.`,
	})
	register(i18n.Es, map[string]string{
		"host_add.added":                             "AÑADIDO",
		"host_add.adds_or_updates_a_host":            "Agrega o actualiza un host en la configuración SSH",
		"host_add.choose_only_one_way_of":            "elige una sola forma de dar la llave",
		"host_add.collection_of_the_new_key":         "colección de la llave nueva (nombre o ID)",
		"host_add.could_not_create_the_key":          "no se pudo crear la llave en Bitwarden: %v",
		"host_add.could_not_write_the_configuration": "no se pudo escribir la configuración de %d destino(s)",
		"host_add.created_key_s_in_bitwarden": `CREADA       llave %s en Bitwarden (%s)
`,
		"host_add.creates_a_new_ed25519_key": "crea una llave Ed25519 nueva para este host",
		"host_add.give_a_port_between_1":     "indica un puerto entre 1 y 65535",
		"host_add.give_key_or_set_keys":      "indica --key o configura keys.default_key",
		"host_add.give_only_the_name_of":     "indica solo el nombre de la llave, sin ruta",
		"host_add.give_the_server":           "indica el servidor",
		"host_add.host_alias":                "Alias del host",
		"host_add.invalid_key_name_q":        "nombre de llave no válido: %q",
		"host_add.key_new_key_and_agent":     "--key, --new-key y --agent no se combinan",
		"host_add.name_of_the_bitwarden_key": "nombre de la llave de Bitwarden que usará el host",
		"host_add.next_step_authorize_the_key": `
Siguiente paso: autoriza la llave en el servidor, con una llave que ya tenga acceso:
  %s host authorize %s
o, a mano:
  %s
`,
		"host_add.no_changes":                               "SIN CAMBIOS",
		"host_add.no_identityfile_the_client_uses":          "sin IdentityFile: el cliente usa el agente (clientes que no aceptan un .pub)",
		"host_add.organization_of_the_new_key":              "organización de la llave nueva (nombre o ID)",
		"host_add.pick_another_alias":                       "elige otro alias",
		"host_add.reuses_the_open_connection_controlmaster": "reutiliza la conexión abierta (ControlMaster; no en Windows)",
		"host_add.server_name_or_ip":                        "Servidor (nombre o IP)",
		"host_add.the_alias_argument":                       "el argumento [alias]",
		"host_add.the_alias_q_cannot_be":                    "el alias %q no sirve como nombre de llave",
		"host_add.the_alias_q_is_not":                       "el alias %q no sirve: sin espacios ni comodines (* ? ! ,)",
		"host_add.the_bitwarden_key_q_has":                  "la llave %q de Bitwarden no tiene llave pública",
		"host_add.the_host_argument":                        "el argumento [host]",
		"host_add.the_host_q_already_belongs":               "el host %q ya es del perfil %s",
		"host_add.the_port_must_be_between":                 "el puerto debe estar entre 1 y 65535",
		"host_add.the_server_of_q_is":                       "falta el servidor de %q",
		"host_add.there_is_no_valid_default":                "no hay una llave por defecto válida (%q)",
		"host_add.use_another_alias_or_update":              "usa otro alias, o actualízalo con --profile %s",
		"host_add.user_empty_the_one_ssh":                   "Usuario (vacío = el que use ssh)",
		"host_add.warning_s_is_missing_without": `AVISO: falta %s; sin él ssh no usará la llave. Ejecuta: %s keys pub %s%s
`,
		"host_add.warning_s_is_the_default": `AVISO: %s es la llave por defecto: da acceso a todos los servidores que la aceptan.
       Para producción o clientes usa --new-key (una llave por host).
`,
		"host_add.warning_there_is_already_a": `AVISO: ya hay una llave %q en Bitwarden; se reutiliza en lugar de crear otra.
`,
		"host_add.warning_windows_ssh_does_not": `AVISO: ssh de Windows no admite ControlMaster; el host de %s queda sin él.
`,
		"host_add.where_to_write_on_wsl": "dónde escribir en WSL: windows, local o both",
		"host_add.writes_the_host_block_of": `Escribe el bloque Host de <alias> y lo que falte lo pregunta. Cómo se elige la llave:
  --key <nombre>  usa esa llave (IdentityFile ~/.ssh/<nombre>.pub + IdentitiesOnly yes)
  (nada)          usa la llave por defecto (keys.default_key); da acceso a todo lo que la acepte
  --new-key       crea en Bitwarden una llave Ed25519 nueva con el nombre del alias y la usa
  --agent         sin IdentityFile, solo para clientes que no aceptan un .pub; el servidor puede rechazarlos
                  si el agente tiene muchas llaves. JetBrains Gateway actual funciona con --key; en Windows
                  escribe IdentityAgent %s

En WSL escribe el config de WSL y el de Windows (--target both, o windows con --agent).
Volver a ejecutarlo con los mismos datos no cambia nada.`,
	})
}
