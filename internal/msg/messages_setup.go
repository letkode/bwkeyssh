package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"setup.bw_does_not_answer_v":           "bw does not answer: %v",
		"setup.bw_is_at_s_which":               "bw is at %s, which is not in the PATH of this terminal",
		"setup.bw_is_logged_in":                "bw is logged in",
		"setup.bw_is_not_logged_in":            "bw is not logged in; run: %s",
		"setup.bw_s_downloaded_from_bitwarden": "bw %s downloaded from Bitwarden and verified: %s",
		"setup.bw_s_is_older_than":             "bw %s is older than %s, the minimum supported: update it",
		"setup.bw_the_bitwarden_cli_is":        "bw, the Bitwarden CLI, is missing. Download it from Bitwarden and install it at %s?",
		"setup.bw_was_not_found_run":           "bw was not found: run setup again and accept installing it (or use --install-missing), or install it from https://bitwarden.com/help/cli/",
		"setup.checks_bw_and_the_agent": `Checks bw and the agent, installs the bridge on WSL as a user service, adds a marked block to the shell
profile (SSH_AUTH_SOCK, NODE_OPTIONS and the sshb function), makes sure the SSH configuration has its Include and
checks how many keys are visible. It can be repeated: it only changes what is missing, with a .bak-<date> backup.

If something is missing (bw, linger, the Windows ssh-agent service to disable) it offers to fix it and only acts if you say
yes; without a terminal, only with --install-missing. On WSL it downloads the Windows executable of this version.`,
		"setup.could_not_check_the_bw":                   "could not check the bw session",
		"setup.could_not_check_the_windows":              "could not check the Windows ssh-agent service (%v); it must be disabled",
		"setup.could_not_install_bw_v":                   "could not install bw: %v; install it from https://bitwarden.com/help/cli/",
		"setup.gets_the_machine_ready_to":                "Gets the machine ready to use the Bitwarden SSH agent",
		"setup.in_powershell_as_administrator_stop":      "in PowerShell as administrator: Stop-Service ssh-agent; Set-Service ssh-agent -StartupType Disabled",
		"setup.installs_or_turns_on_whatever":            "installs or turns on whatever is missing without asking",
		"setup.no_agent_answers_open_bitwarden":          "no agent answers: open Bitwarden and turn on its SSH agent",
		"setup.powershell_does_not_run_your":             "PowerShell does not run your profile (Restricted policy) and sshb will not exist; in PowerShell: %s",
		"setup.powershell_does_not_run_your_2":           "PowerShell does not run your profile (Restricted policy), so sshb would not exist. Change your user's policy to RemoteSigned? It does not need administrator",
		"setup.powershell_policy_of_your_user":           "PowerShell policy of your user: RemoteSigned (open a new PowerShell)",
		"setup.profile_unchanged_s":                      "profile unchanged: %s",
		"setup.profile_updated_s_open_a":                 "profile updated: %s (open a new terminal)",
		"setup.replaces_the_previous_version_service":    "replaces the previous version (service and profile blocks) without asking",
		"setup.s_already_includes_the_managed":           "%s already includes the managed hosts",
		"setup.s_includes_the_managed_hosts":             "%s includes the managed hosts",
		"setup.the_agent_answers_with_no":                "the agent answers with no keys: unlock Bitwarden",
		"setup.the_agent_offers_d_key":                   "the agent offers %d key(s)",
		"setup.the_bitwarden_agent_was_not":              "the Bitwarden agent was not found: SSH_AUTH_SOCK is not written; turn it on in the app and run setup again",
		"setup.the_bridge_starts_when_a":                 "the bridge starts when a new terminal is opened; check it there with: ssh-add -l",
		"setup.the_powershell_allsigned_policy_requires": "the PowerShell AllSigned policy requires signing your profile: sshb will not load; use %s connect",
		"setup.the_powershell_profile_was_not":           "the PowerShell profile was not found; add to your profile: %s",
		"setup.the_setup_is_incomplete_d":                "the setup is incomplete: %d step(s) with errors",
		"setup.the_shell_s_is_not": `the shell %s is not configured by itself; add to its profile:
       %s`,
		"setup.the_windows_ssh_agent_service":     "The Windows ssh-agent service competes with Bitwarden. Disable it? Windows will ask for administrator permission",
		"setup.the_windows_ssh_agent_service_2":   "the Windows ssh-agent service is active and competes with Bitwarden; %s; then run setup again",
		"setup.the_windows_ssh_agent_service_3":   "the Windows ssh-agent service is disabled",
		"setup.windows_does_not_have_the":         "Windows does not have the ssh-agent service",
		"setup.windows_ssh_agent_service_stopped": "Windows ssh-agent service stopped and disabled",
		"setup.wsl_windows_executable_to_install": "WSL: Windows executable to install",
	})
	register(i18n.Es, map[string]string{
		"setup.bw_does_not_answer_v":           "bw no responde: %v",
		"setup.bw_is_at_s_which":               "bw está en %s, que no está en el PATH de esta terminal",
		"setup.bw_is_logged_in":                "bw tiene la sesión iniciada",
		"setup.bw_is_not_logged_in":            "bw no tiene sesión iniciada; ejecuta: %s",
		"setup.bw_s_downloaded_from_bitwarden": "bw %s descargado de Bitwarden y verificado: %s",
		"setup.bw_s_is_older_than":             "bw %s es anterior a la %s, la mínima admitida: actualízalo",
		"setup.bw_the_bitwarden_cli_is":        "Falta bw, el CLI de Bitwarden. ¿Descargarlo de Bitwarden e instalarlo en %s?",
		"setup.bw_was_not_found_run":           "no se encontró bw: repite setup y acepta instalarlo (o usa --install-missing), o instálalo desde https://bitwarden.com/help/cli/",
		"setup.checks_bw_and_the_agent": `Revisa bw y el agente, instala en WSL el puente como servicio de usuario, agrega al perfil del shell un bloque
marcado (SSH_AUTH_SOCK, NODE_OPTIONS y la función sshb), asegura el Include de la configuración SSH y
comprueba cuántas llaves se ven. Se puede repetir: solo cambia lo que falta, con respaldo .bak-<fecha>.

Si falta algo (bw, linger, el servicio ssh-agent de Windows por deshabilitar) lo ofrece y solo actúa si dices
que sí; sin terminal, solo con --install-missing. En WSL descarga el ejecutable de Windows de esta versión.`,
		"setup.could_not_check_the_bw":                   "no se pudo consultar la sesión de bw",
		"setup.could_not_check_the_windows":              "no se pudo revisar el servicio ssh-agent de Windows (%v); debe estar deshabilitado",
		"setup.could_not_install_bw_v":                   "no se pudo instalar bw: %v; instálalo desde https://bitwarden.com/help/cli/",
		"setup.gets_the_machine_ready_to":                "Deja el equipo listo para usar el agente SSH de Bitwarden",
		"setup.in_powershell_as_administrator_stop":      "en PowerShell como administrador: Stop-Service ssh-agent; Set-Service ssh-agent -StartupType Disabled",
		"setup.installs_or_turns_on_whatever":            "instala o activa lo que falte sin preguntar",
		"setup.no_agent_answers_open_bitwarden":          "no responde ningún agente: abre Bitwarden y activa su agente SSH",
		"setup.powershell_does_not_run_your":             "PowerShell no ejecuta tu perfil (política Restricted) y sshb no existirá; en PowerShell: %s",
		"setup.powershell_does_not_run_your_2":           "PowerShell no ejecuta tu perfil (política Restricted), así que sshb no existiría. ¿Cambiar la política de tu usuario a RemoteSigned? No necesita administrador",
		"setup.powershell_policy_of_your_user":           "política de PowerShell de tu usuario: RemoteSigned (abre una PowerShell nueva)",
		"setup.profile_unchanged_s":                      "perfil sin cambios: %s",
		"setup.profile_updated_s_open_a":                 "perfil actualizado: %s (abre una terminal nueva)",
		"setup.replaces_the_previous_version_service":    "reemplaza la versión anterior (servicio y bloques del perfil) sin preguntar",
		"setup.s_already_includes_the_managed":           "%s ya incluye los hosts administrados",
		"setup.s_includes_the_managed_hosts":             "%s incluye los hosts administrados",
		"setup.the_agent_answers_with_no":                "el agente responde sin llaves: desbloquea Bitwarden",
		"setup.the_agent_offers_d_key":                   "el agente ofrece %d llave(s)",
		"setup.the_bitwarden_agent_was_not":              "no se encontró el agente de Bitwarden: SSH_AUTH_SOCK no se escribe; actívalo en la app y repite setup",
		"setup.the_bridge_starts_when_a":                 "el puente arranca al abrir una terminal nueva; compruébalo allí con: ssh-add -l",
		"setup.the_powershell_allsigned_policy_requires": "la política AllSigned de PowerShell exige firmar tu perfil: sshb no se cargará; usa %s connect",
		"setup.the_powershell_profile_was_not":           "no se encontró el perfil de PowerShell; agrega a tu perfil: %s",
		"setup.the_setup_is_incomplete_d":                "la configuración quedó incompleta: %d paso(s) con error",
		"setup.the_shell_s_is_not": `el shell %s no se configura solo; agrega a su perfil:
       %s`,
		"setup.the_windows_ssh_agent_service":     "El servicio ssh-agent de Windows compite con Bitwarden. ¿Deshabilitarlo? Windows pedirá permiso de administrador",
		"setup.the_windows_ssh_agent_service_2":   "el servicio ssh-agent de Windows está activo y compite con Bitwarden; %s; luego repite setup",
		"setup.the_windows_ssh_agent_service_3":   "el servicio ssh-agent de Windows está deshabilitado",
		"setup.windows_does_not_have_the":         "Windows no tiene el servicio ssh-agent",
		"setup.windows_ssh_agent_service_stopped": "servicio ssh-agent de Windows detenido y deshabilitado",
		"setup.wsl_windows_executable_to_install": "WSL: ejecutable de Windows a instalar",
	})
}
