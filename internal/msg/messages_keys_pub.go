package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"keys_pub.all_the_keys_in_scope":              "all the keys in scope",
		"keys_pub.d_pub_file_s_could":                 "%d .pub file(s) could not be written",
		"keys_pub.destination_folder_can_be_repeated": "destination folder (can be repeated)",
		"keys_pub.warning_could_not_detect_the": `WARNING: could not detect the Windows folder; writing only in %s (%v)
`,
		"keys_pub.warning_skipping_q_its_name": `WARNING: skipping %q: its name is not usable as a file or it has no public key
`,
		"keys_pub.writes_name_pub_the_public": `Writes <name>.pub (the public key only) for the given keys, or for all of them with -a.
Without names or -a it shows this help. Default destination: keys.pub_dirs (~/.ssh and, on WSL,
also the Windows .ssh). It does not rewrite an identical .pub; if it differs, a .bak-<date> backup is left.`,
		"keys_pub.writes_the_pub_files_of": "Writes the .pub files of the Bitwarden keys",
	})
	register(i18n.Es, map[string]string{
		"keys_pub.all_the_keys_in_scope":              "todas las llaves del alcance",
		"keys_pub.d_pub_file_s_could":                 "%d archivo(s) .pub no se pudieron escribir",
		"keys_pub.destination_folder_can_be_repeated": "carpeta de destino (se puede repetir)",
		"keys_pub.warning_could_not_detect_the": `AVISO: no se pudo detectar la carpeta de Windows; solo se escribe en %s (%v)
`,
		"keys_pub.warning_skipping_q_its_name": `AVISO: se omite %q: su nombre no sirve como archivo o no tiene llave pública
`,
		"keys_pub.writes_name_pub_the_public": `Escribe <nombre>.pub (solo la llave pública) para las llaves indicadas, o para todas con -a.
Sin nombres ni -a muestra esta ayuda. Destino por defecto: keys.pub_dirs (~/.ssh y, en WSL,
también la .ssh de Windows). No reescribe un .pub idéntico; si difiere, deja un respaldo .bak-<fecha>.`,
		"keys_pub.writes_the_pub_files_of": "Escribe los archivos .pub de las llaves de Bitwarden",
	})
}
