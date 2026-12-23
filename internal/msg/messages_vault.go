package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"vault.bitwarden_has_no_account_logged":  "Bitwarden has no account logged in",
		"vault.bitwarden_is_locked_and_the":      "Bitwarden is locked and the password cannot be asked",
		"vault.bitwarden_master_password":        "Bitwarden master password",
		"vault.check_the_connection_and_try":     "check the connection and try again",
		"vault.could_not_sync_with_bitwarden":    "could not sync with Bitwarden; nothing was changed",
		"vault.install_it_from_https_bitwarden":  "install it from https://bitwarden.com/help/cli/ and check that it is in the PATH",
		"vault.run_bw_login_and_bw":              "run bw login (and bw config server if you use your own server)",
		"vault.run_the_command_in_a":             "run the command in a terminal (without --no-input) or export BW_SESSION with bw unlock",
		"vault.syncing_with_bitwarden":           "Syncing with Bitwarden…",
		"vault.the_bitwarden_cli_bw_was":         "the Bitwarden CLI (bw) was not found",
		"vault.the_bitwarden_master_password_is": "the Bitwarden master password is not correct",
		"vault.the_s_given_was_not":              "the %s given was not found in Bitwarden: %v",
		"vault.warning_could_not_sync_with":      "WARNING: could not sync with Bitwarden; using the local data, which may be out of date.",
		"vault.wrong_password_try_again":         "Wrong password, try again.",
	})
	register(i18n.Es, map[string]string{
		"vault.bitwarden_has_no_account_logged":  "Bitwarden no tiene una cuenta iniciada",
		"vault.bitwarden_is_locked_and_the":      "Bitwarden está bloqueado y no se puede pedir la contraseña",
		"vault.bitwarden_master_password":        "Contraseña maestra de Bitwarden",
		"vault.check_the_connection_and_try":     "revisa la conexión y vuelve a intentarlo",
		"vault.could_not_sync_with_bitwarden":    "no se pudo sincronizar con Bitwarden; no se modificó nada",
		"vault.install_it_from_https_bitwarden":  "instálalo desde https://bitwarden.com/help/cli/ y comprueba que esté en el PATH",
		"vault.run_bw_login_and_bw":              "ejecuta bw login (y bw config server si usas un servidor propio)",
		"vault.run_the_command_in_a":             "ejecuta el comando en una terminal (sin --no-input) o exporta BW_SESSION con bw unlock",
		"vault.syncing_with_bitwarden":           "Sincronizando con Bitwarden…",
		"vault.the_bitwarden_cli_bw_was":         "no se encontró el CLI de Bitwarden (bw)",
		"vault.the_bitwarden_master_password_is": "la contraseña maestra de Bitwarden no es correcta",
		"vault.the_s_given_was_not":              "no se encontró la %s indicada en Bitwarden: %v",
		"vault.warning_could_not_sync_with":      "AVISO: no se pudo sincronizar con Bitwarden; se usan los datos locales, que pueden estar desactualizados.",
		"vault.wrong_password_try_again":         "Contraseña incorrecta, inténtalo de nuevo.",
	})
}
