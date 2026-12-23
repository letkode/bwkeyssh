package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"connect.connect_i_key_destination_ssh":  "connect [-i key] destination [ssh options...]",
		"connect.connects_with_ssh_using_a":      "Connects with ssh using a Bitwarden key",
		"connect.could_not_run_ssh":              "could not run ssh",
		"connect.create_it_with_s_keys":          "create it with: %s keys pub %s%s",
		"connect.give_only_the_name_of":          "give only the name of the key, without a path",
		"connect.give_the_name_of_the":           "give the name of the key: -i my-key",
		"connect.i_needs_the_name_of":            "-i needs the name of a key",
		"connect.i_takes_only_the_name":          "-i takes only the name of the key (without a path or .pub)",
		"connect.install_openssh_and_check_that": "install OpenSSH and check that it is in the PATH",
		"connect.invalid_key_name_q":             "invalid key name: %q",
		"connect.invalid_option_v":               "invalid option: %v",
		"connect.runs_ssh_i_ssh_key": `Runs ssh -i ~/.ssh/<key>.pub -o IdentitiesOnly=yes with the rest of the arguments as they are, so ssh only
offers that key from the agent (avoids «Too many authentication failures»). Without -i it uses the key of the host if the
destination is one created with «host add», and otherwise the default key (keys.default_key). -i takes only the name of the key, without a path or .pub, and can go in any position
up to a «--». The exit code is that of ssh.

If the .pub does not exist, create it with: %s keys pub <key>.`,
		"connect.s_is_missing":               "%s is missing",
		"connect.the_destination_is_missing": "the destination is missing",
		"connect.the_option_s_needs_a":       "the option %s needs a value",
		"connect.the_ssh_client_was_not":     "the ssh client was not found",
		"connect.warning_the_agent_does_not": `WARNING: the agent does not offer the key %s. It belongs to the profile %s: activate and unlock that account
       in the Bitwarden app (the app only serves the keys of the active account).
`,
	})
	register(i18n.Es, map[string]string{
		"connect.connect_i_key_destination_ssh":  "connect [-i llave] destino [opciones de ssh...]",
		"connect.connects_with_ssh_using_a":      "Conecta por ssh usando una llave de Bitwarden",
		"connect.could_not_run_ssh":              "no se pudo ejecutar ssh",
		"connect.create_it_with_s_keys":          "créalo con: %s keys pub %s%s",
		"connect.give_only_the_name_of":          "indica solo el nombre de la llave, sin ruta",
		"connect.give_the_name_of_the":           "indica el nombre de la llave: -i mi-llave",
		"connect.i_needs_the_name_of":            "-i necesita el nombre de una llave",
		"connect.i_takes_only_the_name":          "-i recibe solo el nombre de la llave (sin ruta ni .pub)",
		"connect.install_openssh_and_check_that": "instala OpenSSH y comprueba que esté en el PATH",
		"connect.invalid_key_name_q":             "nombre de llave no válido: %q",
		"connect.invalid_option_v":               "opción inválida: %v",
		"connect.runs_ssh_i_ssh_key": `Ejecuta ssh -i ~/.ssh/<llave>.pub -o IdentitiesOnly=yes con el resto de los argumentos tal cual, así ssh solo
ofrece esa llave del agente (evita «Too many authentication failures»). Sin -i usa la llave del host si el
destino es uno creado con «host add», y si no la llave por defecto (keys.default_key). -i recibe solo el nombre de la llave, sin ruta ni .pub, y puede ir en cualquier posición
hasta un «--». El código de salida es el de ssh.

Si el .pub no existe, créalo con: %s keys pub <llave>.`,
		"connect.s_is_missing":               "falta %s",
		"connect.the_destination_is_missing": "falta el destino",
		"connect.the_option_s_needs_a":       "la opción %s necesita un valor",
		"connect.the_ssh_client_was_not":     "no se encontró el cliente ssh",
		"connect.warning_the_agent_does_not": `AVISO: el agente no ofrece la llave %s. Es del perfil %s: activa y desbloquea esa cuenta
       en la app de Bitwarden (la app solo sirve las llaves de la cuenta activa).
`,
	})
}
