package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"update.a_new_version_is_available": `A new version is available: %s (you have %s). Install it with: %s update
`,
		"update.could_not_update_v": "could not update: %v",
		"update.downloads_the_latest_version_from": `Downloads the latest version from https://github.com/%s, checks its signature and its checksum and
replaces this program. On WSL it also updates the Windows executable and restarts the bridge.
Without a valid signature it installs nothing.`,
		"update.installs_the_latest_version_even": "installs the latest version even if it is not newer",
		"update.only_says_whether_there_is":       "only says whether there is a new version",
		"update.the_published_version_is_not":     "the published version is not signed: it is not installed",
		"update.this_program_does_not_carry":      "this program does not carry the key to verify versions",
		"update.this_program_is_a_development":    "this program is a development build (%s)",
		"update.this_program_is_not_from":         "this program is not from a release",
		"update.try_again_later_or_download":      "try again later or download the program from https://github.com/%s/releases",
		"update.updated_from_s_to_s": `Updated from %s to %s.
`,
		"update.updates_this_program_to_the": "Updates this program to the latest published version",
		"update.use_force_to_install_s":      "use --force to install %s",
		"update.warning_could_not_restart_the": `WARNING: could not restart the bridge: %v
`,
		"update.you_already_have_the_latest": `You already have the latest version (%s).
`,
	})
	register(i18n.Es, map[string]string{
		"update.a_new_version_is_available": `Hay una versión nueva: %s (tienes %s). Instálala con: %s update
`,
		"update.could_not_update_v": "no se pudo actualizar: %v",
		"update.downloads_the_latest_version_from": `Descarga la última versión de https://github.com/%s, comprueba su firma y su checksum y
reemplaza este programa. En WSL actualiza también el ejecutable de Windows y reinicia el puente.
Sin una firma válida no instala nada.`,
		"update.installs_the_latest_version_even": "instala la última versión aunque no sea más nueva",
		"update.only_says_whether_there_is":       "solo dice si hay una versión nueva",
		"update.the_published_version_is_not":     "la versión publicada no está firmada: no se instala",
		"update.this_program_does_not_carry":      "este programa no trae la clave para verificar versiones",
		"update.this_program_is_a_development":    "este programa es una compilación de desarrollo (%s)",
		"update.this_program_is_not_from":         "este programa no es de un release",
		"update.try_again_later_or_download":      "inténtalo más tarde o descarga el programa desde https://github.com/%s/releases",
		"update.updated_from_s_to_s": `Actualizado de %s a %s.
`,
		"update.updates_this_program_to_the": "Actualiza este programa a la última versión publicada",
		"update.use_force_to_install_s":      "usa --force para instalar la %s",
		"update.warning_could_not_restart_the": `AVISO: no se pudo reiniciar el puente: %v
`,
		"update.you_already_have_the_latest": `Ya tienes la última versión (%s).
`,
	})
}
