package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"host.could_not_detect_the_windows":  "could not detect the Windows folder: %v",
		"host.invalid_target_q":              "invalid --target: %q",
		"host.manages_the_ssh_hosts_that":    "Manages the SSH hosts that use the Bitwarden keys",
		"host.target_windows_does_not_apply": "--target windows does not apply on this system",
		"host.target_windows_only_exists_on": "--target windows only exists on WSL and Windows",
		"host.use_target_local":              "use --target local",
		"host.use_windows_local_or_both":     "use windows, local or both",
		"host.warning_could_not_detect_the": `WARNING: could not detect the Windows folder; using only %s (%v)
`,
		"host.writes_and_maintains_the_host": `Writes and maintains the Host blocks in %s, which ~/.ssh/config includes
from its first line. Everything you already had in the config is kept.`,
	})
	register(i18n.Es, map[string]string{
		"host.could_not_detect_the_windows":  "no se pudo detectar la carpeta de Windows: %v",
		"host.invalid_target_q":              "--target no válido: %q",
		"host.manages_the_ssh_hosts_that":    "Administra los hosts SSH que usan las llaves de Bitwarden",
		"host.target_windows_does_not_apply": "--target windows no aplica en este sistema",
		"host.target_windows_only_exists_on": "--target windows solo existe en WSL y Windows",
		"host.use_target_local":              "usa --target local",
		"host.use_windows_local_or_both":     "usa windows, local o both",
		"host.warning_could_not_detect_the": `AVISO: no se pudo detectar la carpeta de Windows; solo se usa %s (%v)
`,
		"host.writes_and_maintains_the_host": `Escribe y mantiene los bloques Host en %s, que ~/.ssh/config incluye
desde su primera línea. Todo lo que ya tenías en el config se conserva.`,
	})
}
