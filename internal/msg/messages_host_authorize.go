package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host_authorize.activate_in_the_app_the": `activate in the app the account that has a key with access (--with accepts keys from any profile),
or authorize by hand: %s`,
		"host_authorize.already_authorized_s_was_already": `ALREADY AUTHORIZED  %s was already in authorized_keys of %s
`,
		"host_authorize.authorized_s_added_to_authorized": `AUTHORIZED          %s added to authorized_keys of %s
`,
		"host_authorize.authorizes_the_key_of_a": "Authorizes the key of a host on the server (like ssh-copy-id)",
		"host_authorize.cannot_read_s_w":         "cannot read %s: %w",
		"host_authorize.check_that_the_with_key": "check that the --with key has access, or authorize by hand: %s",
		"host_authorize.connects_to_the_server_of": `Connects to the server of the host with a key that already has access (--with, from any profile; by default
keys.default_key; if there is none, ssh asks for the password) and adds the public key of the host to ~/.ssh/authorized_keys if it is not there,
with the right permissions. Running it again does not duplicate the line. If it cannot, it shows how to do it by hand.`,
		"host_authorize.could_not_authorize_the_key":     "could not authorize the key on %s: %v",
		"host_authorize.create_it_with_s_keys":           "create it with: %s keys pub %s%s",
		"host_authorize.give_only_the_name_of":           "give only the name of the key, without a path",
		"host_authorize.give_the_key_with_host":          "give the key with host add --key",
		"host_authorize.install_openssh_or_authorize_by": "install OpenSSH or authorize by hand: %s",
		"host_authorize.invalid_key_name_q":              "invalid key name: %q",
		"host_authorize.key_that_already_has_access":     "key that already has access to the server, from any profile (default keys.default_key)",
		"host_authorize.s_is_not_a_valid":                "%s is not a valid public key: %w",
		"host_authorize.see_the_existing_ones_with":      "see the existing ones with: %s host list",
		"host_authorize.show_the_key_with_get": `show the key with Get-Content %s and paste it as one line at the end of
  ~/.ssh/authorized_keys of %s (do not pipe it)`,
		"host_authorize.the_host_q_has_no":          "the host %q has no valid key",
		"host_authorize.the_server_did_not_confirm": "the server did not confirm the change",
		"host_authorize.the_ssh_client_was_not":     "the ssh client was not found",
		"host_authorize.there_is_no_host_called":    "there is no host called %q in the managed configuration",
		"host_authorize.try_it_with_ssh_s": `Try it with: ssh %s
`,
		"host_authorize.warning_s_is_missing_connecting": `WARNING: %s is missing; connecting without giving that key. Run: %s keys pub %s
`,
	})
	register(i18n.Es, map[string]string{
		"host_authorize.activate_in_the_app_the": `activa en la app la cuenta que tiene una llave con acceso (--with acepta llaves de cualquier perfil),
o autoriza a mano: %s`,
		"host_authorize.already_authorized_s_was_already": `YA AUTORIZADA  %s ya estaba en authorized_keys de %s
`,
		"host_authorize.authorized_s_added_to_authorized": `AUTORIZADA     %s agregada a authorized_keys de %s
`,
		"host_authorize.authorizes_the_key_of_a": "Autoriza en el servidor la llave de un host (como ssh-copy-id)",
		"host_authorize.cannot_read_s_w":         "no se puede leer %s: %w",
		"host_authorize.check_that_the_with_key": "comprueba que la llave --with tenga acceso, o autoriza a mano: %s",
		"host_authorize.connects_to_the_server_of": `Conecta al servidor del host con una llave que ya tenga acceso (--with, de cualquier perfil; por defecto
keys.default_key; si no hay ninguna, ssh pregunta la contraseña) y agrega la llave pública del host a ~/.ssh/authorized_keys si no está,
con los permisos correctos. Repetirlo no duplica la línea. Si no puede, muestra cómo hacerlo a mano.`,
		"host_authorize.could_not_authorize_the_key":     "no se pudo autorizar la llave en %s: %v",
		"host_authorize.create_it_with_s_keys":           "créalo con: %s keys pub %s%s",
		"host_authorize.give_only_the_name_of":           "indica solo el nombre de la llave, sin ruta",
		"host_authorize.give_the_key_with_host":          "indica la llave con host add --key",
		"host_authorize.install_openssh_or_authorize_by": "instala OpenSSH o autoriza a mano: %s",
		"host_authorize.invalid_key_name_q":              "nombre de llave no válido: %q",
		"host_authorize.key_that_already_has_access":     "llave que ya tiene acceso al servidor, de cualquier perfil (por defecto keys.default_key)",
		"host_authorize.s_is_not_a_valid":                "%s no es una llave pública válida: %w",
		"host_authorize.see_the_existing_ones_with":      "mira los que hay con: %s host list",
		"host_authorize.show_the_key_with_get": `muestra la llave con Get-Content %s y pégala en una línea al final de
  ~/.ssh/authorized_keys de %s (no la envíes por tubería)`,
		"host_authorize.the_host_q_has_no":          "el host %q no tiene una llave válida",
		"host_authorize.the_server_did_not_confirm": "el servidor no confirmó el cambio",
		"host_authorize.the_ssh_client_was_not":     "no se encontró el cliente ssh",
		"host_authorize.there_is_no_host_called":    "no hay un host llamado %q en la configuración administrada",
		"host_authorize.try_it_with_ssh_s": `Pruébalo con: ssh %s
`,
		"host_authorize.warning_s_is_missing_connecting": `AVISO: falta %s; se conecta sin indicar esa llave. Ejecuta: %s keys pub %s
`,
	})
}
