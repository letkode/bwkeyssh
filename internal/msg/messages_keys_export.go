package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_export.cannot_read_s_v":                    "cannot read %s: %v",
		"keys_export.destination_folder":                 "destination folder",
		"keys_export.does_not_encrypt_the_exported":      "does not encrypt the exported file",
		"keys_export.encrypted_with_a_passphrase":        "encrypted with a passphrase",
		"keys_export.export_cancelled_the_file_already":  "export cancelled: the file already exists",
		"keys_export.export_format":                      "Export format",
		"keys_export.export_name":                        "export [name]",
		"keys_export.exports_a_private_key_to":           "Exports a private key to a file (for tools that require it)",
		"keys_export.file_with_the_passphrase_used":      "file with the passphrase used to encrypt",
		"keys_export.key_to_export":                      "Key to export",
		"keys_export.name_of_the_key_to":                 "name of the key to export",
		"keys_export.no_passphrase_and_passphrase_file":  "--no-passphrase and --passphrase-file cannot be used together",
		"keys_export.openssh_openssh_ssh_ssh_add":        "openssh — OpenSSH (ssh, ssh-add, most tools)",
		"keys_export.openssh_pem_or_ppk_default":         "openssh, pem or ppk (default: export.format)",
		"keys_export.overwrites_the_file_if_it":          "overwrites the file if it already exists",
		"keys_export.passphrase_file_or_no_passphrase":   "--passphrase-file (or --no-passphrase to leave it unencrypted)",
		"keys_export.passphrase_of_the_exported_file":    "passphrase of the exported file",
		"keys_export.passphrase_to_encrypt_the_exported": "Passphrase to encrypt the exported key (empty = unencrypted)",
		"keys_export.ppk_version_2_or_3":                 "PPK version: 2 or 3 (default: export.ppk_version)",
		"keys_export.remember_to_delete_this_copy": `Remember to delete this copy when the tool no longer needs it: the private key must not stay on disk.
`,
		"keys_export.repeat_the_passphrase":         "Repeat the passphrase",
		"keys_export.s_already_exists_overwrite_it": "%s already exists. Overwrite it?",
		"keys_export.s_is_empty":                    "%s is empty",
		"keys_export.s_keys_export_my_server": `  %s keys export my-server -f ppk -o ~/Downloads
  %s keys export my-server -f pem --no-passphrase
  %s keys export my-server -f ppk --ppk-version 2 --passphrase-file ./pass.txt`,
		"keys_export.the_name_argument":    "the <name> argument",
		"keys_export.the_name_q_cannot_be": "the name %q cannot be used as a file name",
		"keys_export.the_only_command_that_writes": `The ONLY command that writes a private key to disk, and only on explicit request.
Formats: openssh, pem (RSA→PKCS#1, ECDSA→SEC1, Ed25519→PKCS#8) and ppk (PuTTY, version 2 or 3).
The file gets permissions 0600. By default it asks for a passphrase to encrypt it; use
--no-passphrase to leave it unencrypted, or --passphrase-file without a terminal.
Without a name or without -f it asks if there is a terminal; without a terminal it uses keys.export.format.`,
		"keys_export.the_passphrases_do_not_match": "the passphrases do not match",
		"keys_export.warning_s_is_on_the": `WARNING: %s is on the Windows disk; there the 0600 permissions do not protect the file as they do on Linux.
`,
		"keys_export.without_a_passphrase": "without a passphrase",
	})
	register(i18n.Es, map[string]string{
		"keys_export.cannot_read_s_v":                    "no se puede leer %s: %v",
		"keys_export.destination_folder":                 "carpeta de destino",
		"keys_export.does_not_encrypt_the_exported":      "no cifra el archivo exportado",
		"keys_export.encrypted_with_a_passphrase":        "cifrada con passphrase",
		"keys_export.export_cancelled_the_file_already":  "exportación cancelada: el archivo ya existe",
		"keys_export.export_format":                      "Formato de exportación",
		"keys_export.export_name":                        "export [nombre]",
		"keys_export.exports_a_private_key_to":           "Exporta una llave privada a un archivo (para herramientas que lo exigen)",
		"keys_export.file_with_the_passphrase_used":      "archivo con la passphrase con la que se cifra",
		"keys_export.key_to_export":                      "Llave a exportar",
		"keys_export.name_of_the_key_to":                 "nombre de la llave a exportar",
		"keys_export.no_passphrase_and_passphrase_file":  "--no-passphrase y --passphrase-file no se pueden usar juntos",
		"keys_export.openssh_openssh_ssh_ssh_add":        "openssh — OpenSSH (ssh, ssh-add, la mayoría de herramientas)",
		"keys_export.openssh_pem_or_ppk_default":         "openssh, pem o ppk (por defecto: export.format)",
		"keys_export.overwrites_the_file_if_it":          "sobrescribe el archivo si ya existe",
		"keys_export.passphrase_file_or_no_passphrase":   "--passphrase-file (o --no-passphrase para no cifrarlo)",
		"keys_export.passphrase_of_the_exported_file":    "passphrase del archivo exportado",
		"keys_export.passphrase_to_encrypt_the_exported": "Passphrase para cifrar la llave exportada (vacía = sin cifrar)",
		"keys_export.ppk_version_2_or_3":                 "versión de PPK: 2 o 3 (por defecto: export.ppk_version)",
		"keys_export.remember_to_delete_this_copy": `Recuerda borrar esta copia cuando la herramienta ya no la necesite: la llave privada no debe quedar en el disco.
`,
		"keys_export.repeat_the_passphrase":         "Repite la passphrase",
		"keys_export.s_already_exists_overwrite_it": "%s ya existe. ¿Sobrescribirlo?",
		"keys_export.s_is_empty":                    "%s está vacío",
		"keys_export.s_keys_export_my_server": `  %s keys export mi-servidor -f ppk -o ~/Descargas
  %s keys export mi-servidor -f pem --no-passphrase
  %s keys export mi-servidor -f ppk --ppk-version 2 --passphrase-file ./pass.txt`,
		"keys_export.the_name_argument":    "el argumento <nombre>",
		"keys_export.the_name_q_cannot_be": "el nombre %q no sirve como nombre de archivo",
		"keys_export.the_only_command_that_writes": `ÚNICO comando que escribe una llave privada en el disco, y solo por petición explícita.
Formatos: openssh, pem (RSA→PKCS#1, ECDSA→SEC1, Ed25519→PKCS#8) y ppk (PuTTY, versión 2 o 3).
El archivo queda con permisos 0600. Por defecto pide una passphrase para cifrarlo; usa
--no-passphrase para dejarlo sin cifrar, o --passphrase-file sin terminal.
Sin nombre o sin -f pregunta si hay terminal; sin terminal usa keys.export.format.`,
		"keys_export.the_passphrases_do_not_match": "las passphrases no coinciden",
		"keys_export.warning_s_is_on_the": `AVISO: %s está en el disco de Windows; ahí los permisos 0600 no protegen el archivo como en Linux.
`,
		"keys_export.without_a_passphrase": "sin passphrase",
	})
}
