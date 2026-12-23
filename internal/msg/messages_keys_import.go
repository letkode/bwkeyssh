package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_import.cannot_read_s_v":                     "cannot read %s: %v",
		"keys_import.cannot_read_the_folder_s":            "cannot read the folder %s: %v",
		"keys_import.collection":                          "collection",
		"keys_import.collection_needs_an_organization":    "--collection needs an organization",
		"keys_import.could_not_confirm_the_keys":          "could not confirm the keys in Bitwarden; no file was deleted",
		"keys_import.could_not_create_it_in":              "could not create it in Bitwarden: %v",
		"keys_import.d_file_s_failed":                     "%d file(s) failed",
		"keys_import.deletes_the_files_whose_key":         "deletes the files whose key was confirmed in Bitwarden",
		"keys_import.destination_collection_name_or_id":   "destination collection (name or ID)",
		"keys_import.destination_organization_name_or_id": "destination organization (name or ID)",
		"keys_import.dry_run_no_file_is":                  "(dry run: no file is deleted)",
		"keys_import.dry_run_nothing_was_created":         "(dry run: nothing was created in Bitwarden)",
		"keys_import.error_could_not_delete_s": `ERROR: could not delete %s: %v
`,
		"keys_import.file_with_the_passphrase_of":     "file with the passphrase of the encrypted keys",
		"keys_import.files_or_folders_to_import":      "files or folders to import",
		"keys_import.give_it_with_collection":         "give it with --collection",
		"keys_import.give_org_too":                    "give --org too",
		"keys_import.imports_private_keys_from_files": "Imports private keys from files or folders into Bitwarden",
		"keys_import.it_is_a_certificate_not":         "it is a certificate, not a key",
		"keys_import.it_is_a_public_key":              "it is a public key",
		"keys_import.it_is_not_a_recognized":          "it is not a recognized SSH key",
		"keys_import.kept_s_the_key_is": `KEPT %s — the key is not in Bitwarden after syncing
`,
		"keys_import.key_passphrase": "Key passphrase",
		"keys_import.of_s":           "of %s",
		"keys_import.organization":   "organization",
		"keys_import.reads_private_keys_openssh_pem": `Reads private keys (OpenSSH, PEM, PKCS#8, PPK) from the given files or folders, or from keys.import_dir,
and creates in Bitwarden the ones that do not exist (compared by fingerprint, after syncing). Files with the same
key in different formats are grouped: the first one gives the name. Public keys, certificates and
anything that is not a key are skipped. If the sync fails nothing is created.

Keys with a passphrase ask for it in the terminal; without a terminal use --passphrase-file.`,
		"keys_import.run_it_again_with_remove": "run it again with --remove-originals when there is a connection (the keys already imported show as ALREADY EXISTS)",
		"keys_import.s_keys_import_ssh_dry": `  %s keys import ~/.ssh --dry-run
  %s keys import ./keys/my-server.pem
  %s keys import ~/backup --remove-originals`,
		"keys_import.s_on_s_config_identityfile": `%s on %s

Config: IdentityFile ~/.ssh/%s.pub`,
		"keys_import.shows_what_it_would_do":             "shows what it would do without creating anything",
		"keys_import.the_key_has_a_passphrase":           "the key has a passphrase",
		"keys_import.the_keys_of_an_organization":        "the keys of an organization need a collection",
		"keys_import.the_name_q_cannot_be":               "the name %q cannot be used as a key name",
		"keys_import.the_organization_has_no_collection": "the organization has no collection you can use",
		"keys_import.the_paths_as_arguments_or":          "the paths as arguments (or keys.import_dir in the configuration)",
		"keys_import.the_public_key_in_the":              "the public key in the file does not match the private one",
		"keys_import.there_are_no_files_to":              "there are no files to import in the given paths",
		"keys_import.there_is_already_another_key":       "there is already another key called %q in Bitwarden; rename the file",
		"keys_import.too_big_to_be_a":                    "too big to be a key",
		"keys_import.wrong_passphrase_try_again":         "Wrong passphrase, try again.",
	})
	register(i18n.Es, map[string]string{
		"keys_import.cannot_read_s_v":                     "no se puede leer %s: %v",
		"keys_import.cannot_read_the_folder_s":            "no se puede leer la carpeta %s: %v",
		"keys_import.collection":                          "colección",
		"keys_import.collection_needs_an_organization":    "--collection necesita una organización",
		"keys_import.could_not_confirm_the_keys":          "no se pudo confirmar las llaves en Bitwarden; no se borró ningún archivo",
		"keys_import.could_not_create_it_in":              "no se pudo crear en Bitwarden: %v",
		"keys_import.d_file_s_failed":                     "%d archivo(s) fallaron",
		"keys_import.deletes_the_files_whose_key":         "borra los archivos cuya llave quedó confirmada en Bitwarden",
		"keys_import.destination_collection_name_or_id":   "colección de destino (nombre o ID)",
		"keys_import.destination_organization_name_or_id": "organización de destino (nombre o ID)",
		"keys_import.dry_run_no_file_is":                  "(simulación: no se borra ningún archivo)",
		"keys_import.dry_run_nothing_was_created":         "(simulación: no se creó nada en Bitwarden)",
		"keys_import.error_could_not_delete_s": `ERROR: no se pudo borrar %s: %v
`,
		"keys_import.file_with_the_passphrase_of":     "archivo con la passphrase de las llaves cifradas",
		"keys_import.files_or_folders_to_import":      "archivos o carpetas a importar",
		"keys_import.give_it_with_collection":         "indícala con --collection",
		"keys_import.give_org_too":                    "indica también --org",
		"keys_import.imports_private_keys_from_files": "Importa llaves privadas de archivos o carpetas a Bitwarden",
		"keys_import.it_is_a_certificate_not":         "es un certificado, no una llave",
		"keys_import.it_is_a_public_key":              "es una llave pública",
		"keys_import.it_is_not_a_recognized":          "no es una llave SSH reconocida",
		"keys_import.kept_s_the_key_is": `CONSERVADA %s — la llave no figura en Bitwarden tras sincronizar
`,
		"keys_import.key_passphrase": "Passphrase de la llave",
		"keys_import.of_s":           "de %s",
		"keys_import.organization":   "organización",
		"keys_import.reads_private_keys_openssh_pem": `Lee llaves privadas (OpenSSH, PEM, PKCS#8, PPK) de los archivos o carpetas indicados, o de keys.import_dir,
y crea en Bitwarden las que no existen (se compara por huella, tras sincronizar). Los archivos con la misma
llave en distintos formatos se agrupan: el primero da el nombre. Las llaves públicas, los certificados y
lo que no es una llave se omiten. Si falla la sincronización no se crea nada.

Las llaves con passphrase la piden en la terminal; sin terminal usa --passphrase-file.`,
		"keys_import.run_it_again_with_remove": "vuelve a ejecutar con --remove-originals cuando haya conexión (las llaves ya importadas figuran como YA EXISTE)",
		"keys_import.s_keys_import_ssh_dry": `  %s keys import ~/.ssh --dry-run
  %s keys import ./llaves/mi-servidor.pem
  %s keys import ~/respaldo --remove-originals`,
		"keys_import.s_on_s_config_identityfile": `%s el %s

Config: IdentityFile ~/.ssh/%s.pub`,
		"keys_import.shows_what_it_would_do":             "muestra qué haría sin crear nada",
		"keys_import.the_key_has_a_passphrase":           "la llave tiene passphrase",
		"keys_import.the_keys_of_an_organization":        "las llaves de una organización necesitan una colección",
		"keys_import.the_name_q_cannot_be":               "el nombre %q no sirve como nombre de llave",
		"keys_import.the_organization_has_no_collection": "la organización no tiene ninguna colección que puedas usar",
		"keys_import.the_paths_as_arguments_or":          "las rutas como argumentos (o keys.import_dir en la configuración)",
		"keys_import.the_public_key_in_the":              "la llave pública del archivo no coincide con la privada",
		"keys_import.there_are_no_files_to":              "no hay archivos que importar en las rutas indicadas",
		"keys_import.there_is_already_another_key":       "ya hay en Bitwarden otra llave llamada %q; renombra el archivo",
		"keys_import.too_big_to_be_a":                    "demasiado grande para ser una llave",
		"keys_import.wrong_passphrase_try_again":         "Passphrase incorrecta, inténtalo de nuevo.",
	})
}
