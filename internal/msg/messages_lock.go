package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"lock.bitwarden_locked_and_session_deleted": "Bitwarden locked and session deleted.",
		"lock.deletes_the_session_cache_of": `Deletes the session cache of %s and runs bw lock. Use it when you finish working
with the keys; next time the master password will be asked.`,
		"lock.locks_bitwarden_and_deletes_the": "Locks Bitwarden and deletes the saved session",
	})
	register(i18n.Es, map[string]string{
		"lock.bitwarden_locked_and_session_deleted": "Bitwarden bloqueado y sesión borrada.",
		"lock.deletes_the_session_cache_of": `Borra la caché de sesión de %s y ejecuta bw lock. Úsalo al terminar de trabajar
con las llaves; la próxima vez se pedirá la contraseña maestra.`,
		"lock.locks_bitwarden_and_deletes_the": "Bloquea Bitwarden y borra la sesión guardada",
	})
}
