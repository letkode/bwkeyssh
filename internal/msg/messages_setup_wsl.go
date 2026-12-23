package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"setup_wsl.blocks_s_in_s":                     "blocks %s in ~/%s",
		"setup_wsl.bridge_service_installed_s":        "bridge service installed: %s",
		"setup_wsl.bridge_service_restarted_with_the": "bridge service restarted with the new version: %s",
		"setup_wsl.bridge_service_unchanged_s":        "bridge service unchanged: %s",
		"setup_wsl.could_not_copy_s_w":                "could not copy %s: %w",
		"setup_wsl.could_not_detect_the_windows":      "could not detect the Windows folder: %v",
		"setup_wsl.could_not_disable_s_v":             "could not disable %s: %v",
		"setup_wsl.could_not_install_s_w":             "could not install %s: %w",
		"setup_wsl.could_not_locate_this_program":     "could not locate this program: %v",
		"setup_wsl.disable_the_previous_service_and":  "Disable the previous service and remove those blocks (with a backup)?",
		"setup_wsl.linger_is_not_active_the":          "linger is not active: the bridge runs while there is an open WSL session; turn it on with: %s",
		"setup_wsl.removed_from_s_the_blocks":         "blocks %[2]s removed from %[1]s (.bak-<date> backup)",
		"setup_wsl.s_could_not_be_run":                "%s could not be run from WSL: %w",
		"setup_wsl.s_is_version_s_and":                "%s is version %s and this program is %s: use the executable of the same release",
		"setup_wsl.service_s":                         "service %s",
		"setup_wsl.service_s_stopped_and_disabled":    "service %s stopped and disabled (its files are not deleted)",
		"setup_wsl.systemd_is_not_active_on": `systemd is not active on WSL. Turn it on with «[boot] systemd=true» in /etc/wsl.conf and «wsl --shutdown»;
       meanwhile the bridge is started from the shell profile`,
		"setup_wsl.the_bridge_was_not_installed":      "the bridge was not installed so as not to clash with the previous version; repeat with --replace-legacy when you want to replace it",
		"setup_wsl.the_windows_executable_of_version": "the Windows executable of version %s is missing and could not be downloaded (%w): download %s from the release and repeat with --windows-exe <path>",
		"setup_wsl.there_is_a_previous_version":       "there is a previous version that uses the same socket: %s",
		"setup_wsl.to_go_back_restore_the":            "to go back: restore the backups and run systemctl --user enable --now %s",
		"setup_wsl.turn_on_linger_with_sudo":          "Turn on linger with sudo, so the bridge keeps running with no terminals open? It may ask for your password",
		"setup_wsl.windows_executable_installed_s":    "Windows executable installed: %s",
		"setup_wsl.windows_executable_up_to_date":     "Windows executable up to date: %s",
	})
	register(i18n.Es, map[string]string{
		"setup_wsl.blocks_s_in_s":                     "bloques %s en ~/%s",
		"setup_wsl.bridge_service_installed_s":        "servicio del puente instalado: %s",
		"setup_wsl.bridge_service_restarted_with_the": "servicio del puente reiniciado con la versión nueva: %s",
		"setup_wsl.bridge_service_unchanged_s":        "servicio del puente sin cambios: %s",
		"setup_wsl.could_not_copy_s_w":                "no se pudo copiar %s: %w",
		"setup_wsl.could_not_detect_the_windows":      "no se pudo detectar la carpeta de Windows: %v",
		"setup_wsl.could_not_disable_s_v":             "no se pudo deshabilitar %s: %v",
		"setup_wsl.could_not_install_s_w":             "no se pudo instalar %s: %w",
		"setup_wsl.could_not_locate_this_program":     "no se pudo localizar este programa: %v",
		"setup_wsl.disable_the_previous_service_and":  "¿Deshabilitar el servicio anterior y quitar esos bloques (con respaldo)?",
		"setup_wsl.linger_is_not_active_the":          "linger no está activo: el puente corre mientras haya una sesión de WSL abierta; actívalo con: %s",
		"setup_wsl.removed_from_s_the_blocks":         "quitados de %s los bloques %s (respaldo .bak-<fecha>)",
		"setup_wsl.s_could_not_be_run":                "%s no se pudo ejecutar desde WSL: %w",
		"setup_wsl.s_is_version_s_and":                "%s es la versión %s y este programa es la %s: usa el ejecutable del mismo release",
		"setup_wsl.service_s":                         "servicio %s",
		"setup_wsl.service_s_stopped_and_disabled":    "servicio %s detenido y deshabilitado (sus archivos no se borran)",
		"setup_wsl.systemd_is_not_active_on": `systemd no está activo en WSL. Actívalo con «[boot] systemd=true» en /etc/wsl.conf y «wsl --shutdown»;
       mientras tanto el puente se arranca desde el perfil del shell`,
		"setup_wsl.the_bridge_was_not_installed":      "el puente no se instaló para no chocar con la versión anterior; repite con --replace-legacy cuando quieras reemplazarla",
		"setup_wsl.the_windows_executable_of_version": "falta el ejecutable de Windows de la versión %s y no se pudo descargar (%w): descarga %s del release y repite con --windows-exe <ruta>",
		"setup_wsl.there_is_a_previous_version":       "hay una versión anterior que usa el mismo socket: %s",
		"setup_wsl.to_go_back_restore_the":            "para volver atrás: restaura los respaldos y ejecuta systemctl --user enable --now %s",
		"setup_wsl.turn_on_linger_with_sudo":          "¿Activar linger con sudo, para que el puente siga sin terminales abiertas? Puede pedir tu contraseña",
		"setup_wsl.windows_executable_installed_s":    "ejecutable de Windows instalado: %s",
		"setup_wsl.windows_executable_up_to_date":     "ejecutable de Windows al día: %s",
	})
}
