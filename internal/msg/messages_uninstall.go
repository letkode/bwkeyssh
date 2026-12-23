package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"uninstall.also_delete_your_managed_hosts":    "Also delete your managed hosts (%s)?",
		"uninstall.also_deletes_the_written_pub":      "also deletes the written .pub files and the saved session",
		"uninstall.bitwarden_this_program_and_its":    "Bitwarden, this program and its configuration were not touched",
		"uninstall.block_removed_from_s":              "block removed from %s",
		"uninstall.bridge_service_removed_s":          "bridge service removed: %s",
		"uninstall.could_not_delete_s_in":             "could not delete %s (in use?): %v",
		"uninstall.could_not_delete_the_saved":        "could not delete the saved session: %v",
		"uninstall.could_not_detect_the_windows":      "could not detect the Windows folder: %v",
		"uninstall.could_not_stop_s_v":                "could not stop %s: %v",
		"uninstall.d_pub_file_s_deleted":              "%d .pub file(s) deleted",
		"uninstall.d_step_s_were_left":                "%d step(s) were left incomplete",
		"uninstall.deletes_the_managed_hosts_without": "deletes the managed hosts without asking",
		"uninstall.hosts_kept_they_are_no":            "hosts kept (they are no longer included): %s",
		"uninstall.removes_what_setup_installed":      "Removes what setup installed",
		"uninstall.saved_session_deleted":             "saved session deleted",
		"uninstall.stops_and_removes_the_bridge": `Stops and removes the bridge and its socket, removes the marked blocks from the profiles and from ~/.ssh/config (with
a .bak-<date> backup) and deletes the Windows executable. It asks before deleting the managed hosts
(without a terminal it keeps them, unless --remove-hosts). It does not touch Bitwarden, this program or its configuration.
With --purge it also deletes the .pub files it wrote, the saved session and the bw login of the profiles.
With --profile <name> it removes only what belongs to that profile, like profile rm.`,
		"uninstall.the_previous_version_is_still": `the previous version is still on disk; to go back to it: restore the .bak-<date> backups and run
       systemctl --user enable --now %s`,
		"uninstall.windows_executable_deleted_s": "Windows executable deleted: %s",
	})
	register(i18n.Es, map[string]string{
		"uninstall.also_delete_your_managed_hosts":    "¿Borrar también tus hosts administrados (%s)?",
		"uninstall.also_deletes_the_written_pub":      "borra también los .pub escritos y la sesión guardada",
		"uninstall.bitwarden_this_program_and_its":    "Bitwarden, este programa y su configuración no se tocaron",
		"uninstall.block_removed_from_s":              "bloque quitado de %s",
		"uninstall.bridge_service_removed_s":          "servicio del puente eliminado: %s",
		"uninstall.could_not_delete_s_in":             "no se pudo borrar %s (¿en uso?): %v",
		"uninstall.could_not_delete_the_saved":        "no se pudo borrar la sesión guardada: %v",
		"uninstall.could_not_detect_the_windows":      "no se pudo detectar la carpeta de Windows: %v",
		"uninstall.could_not_stop_s_v":                "no se pudo detener %s: %v",
		"uninstall.d_pub_file_s_deleted":              "%d archivo(s) .pub borrados",
		"uninstall.d_step_s_were_left":                "quedaron %d paso(s) sin completar",
		"uninstall.deletes_the_managed_hosts_without": "borra los hosts administrados sin preguntar",
		"uninstall.hosts_kept_they_are_no":            "hosts conservados (ya no se incluyen): %s",
		"uninstall.removes_what_setup_installed":      "Quita lo que instaló setup",
		"uninstall.saved_session_deleted":             "sesión guardada borrada",
		"uninstall.stops_and_removes_the_bridge": `Detiene y elimina el puente y su socket, quita los bloques marcados de los perfiles y de ~/.ssh/config (con
respaldo .bak-<fecha>) y borra el ejecutable de Windows. Pregunta antes de borrar los hosts administrados
(sin terminal los conserva, salvo --remove-hosts). No toca Bitwarden, ni este programa, ni su configuración.
Con --purge borra además los .pub que escribió, la sesión guardada y el inicio de sesión de bw de los perfiles.
Con --profile <nombre> quita solo lo de ese perfil, igual que profile rm.`,
		"uninstall.the_previous_version_is_still": `la versión anterior sigue en disco; para volver a ella: restaura los respaldos .bak-<fecha> y ejecuta
       systemctl --user enable --now %s`,
		"uninstall.windows_executable_deleted_s": "ejecutable de Windows borrado: %s",
	})
}
