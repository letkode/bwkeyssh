package msg

import "go.letkode.cl/cli-kit/i18n"

func init() {
	register(i18n.En, map[string]string{
		"agent.bridge_listening_on_s": `Bridge listening on %s
`,
		"agent.bridge_only_works_on_wsl":           "bridge only works on WSL",
		"agent.connects_standard_input_and_output": "Connects standard input and output to the Windows SSH agent",
		"agent.could_not_connect_to_the":           "could not connect to the Windows SSH agent",
		"agent.could_not_create_the_socket":        "could not create the socket: %v",
		"agent.could_not_detect_the_windows":       "could not detect the Windows folder",
		"agent.give_the_executable_with_relay":     "give the executable with --relay",
		"agent.install_it_with_s_setup":            "install it with: %s setup",
		"agent.listens_on_ssh_agent_sock": `Listens on ~/.ssh/agent.sock and, for each connection, runs the Windows %s.exe to reach the Bitwarden
agent. Usually the service that «%s setup» installs starts it; it ends with Ctrl+C or SIGTERM.`,
		"agent.on_other_systems_the_bitwarden":    "on other systems the Bitwarden agent is used directly",
		"agent.open_bitwarden_and_turn_on":        "open Bitwarden and turn on its SSH agent; the Windows ssh-agent service must be disabled",
		"agent.path_of_the_windows_executable":    "path of the Windows executable (default: the one setup installs)",
		"agent.relay_only_works_on_windows":       "relay only works on Windows",
		"agent.run_by_the_wsl_bridge":             "Run by the WSL bridge (%s bridge): connects stdin and stdout to the Windows SSH agent.",
		"agent.socket_to_listen_on_default":       "socket to listen on (default ~/.ssh/agent.sock)",
		"agent.the_bridge_stopped_because_of":     "the bridge stopped because of an error",
		"agent.the_connection_to_the_agent":       "the connection to the agent was cut",
		"agent.the_windows_executable_is_missing": "the Windows executable is missing: %s",
		"agent.used_by_the_wsl_bridge":            "used by the WSL bridge with the Windows executable",
		"agent.wsl_puts_the_windows_bitwarden":    "WSL: puts the Windows Bitwarden agent on a Linux socket",
	})
	register(i18n.Es, map[string]string{
		"agent.bridge_listening_on_s": `Puente escuchando en %s
`,
		"agent.bridge_only_works_on_wsl":           "bridge solo funciona en WSL",
		"agent.connects_standard_input_and_output": "Une la entrada y salida estándar con el agente SSH de Windows",
		"agent.could_not_connect_to_the":           "no se pudo conectar con el agente SSH de Windows",
		"agent.could_not_create_the_socket":        "no se pudo crear el socket: %v",
		"agent.could_not_detect_the_windows":       "no se pudo detectar la carpeta de Windows",
		"agent.give_the_executable_with_relay":     "indica el ejecutable con --relay",
		"agent.install_it_with_s_setup":            "instálalo con: %s setup",
		"agent.listens_on_ssh_agent_sock": `Escucha en ~/.ssh/agent.sock y, por cada conexión, ejecuta el %s.exe de Windows para llegar al agente
de Bitwarden. Normalmente lo arranca el servicio que instala «%s setup»; termina con Ctrl+C o SIGTERM.`,
		"agent.on_other_systems_the_bitwarden":    "en los demás sistemas se usa directamente el agente de Bitwarden",
		"agent.open_bitwarden_and_turn_on":        "abre Bitwarden y activa su agente SSH; el servicio ssh-agent de Windows debe estar deshabilitado",
		"agent.path_of_the_windows_executable":    "ruta del ejecutable de Windows (por defecto, la que instala setup)",
		"agent.relay_only_works_on_windows":       "relay solo funciona en Windows",
		"agent.run_by_the_wsl_bridge":             "Lo ejecuta el puente de WSL (%s bridge): conecta stdin y stdout con el agente SSH de Windows.",
		"agent.socket_to_listen_on_default":       "socket donde escuchar (por defecto ~/.ssh/agent.sock)",
		"agent.the_bridge_stopped_because_of":     "el puente se detuvo por un error",
		"agent.the_connection_to_the_agent":       "se cortó la conexión con el agente",
		"agent.the_windows_executable_is_missing": "falta el ejecutable de Windows: %s",
		"agent.used_by_the_wsl_bridge":            "lo usa el puente de WSL con el ejecutable de Windows",
		"agent.wsl_puts_the_windows_bitwarden":    "WSL: pone el agente de Bitwarden de Windows en un socket de Linux",
	})
}
