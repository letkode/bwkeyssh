package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/profile"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/update"
)

const nodeOptionsExport = `export NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`

// disableServiceHint is the PowerShell that frees the agent pipe for Bitwarden.
const disableServiceHint = "en PowerShell como administrador: Stop-Service ssh-agent; Set-Service ssh-agent -StartupType Disabled"

// minBWVersion is the oldest bw supported.
const minBWVersion = "2025.1.2"

func bwTooOld(version string) bool { return update.Newer(minBWVersion, version) }

type setupOptions struct {
	replaceLegacy bool
	windowsExe    string
}

// setupRun carries the state of one run of setup.
type setupRun struct {
	*app
	ctx    context.Context
	cfg    config.Config
	plat   platform.Platform
	opts   setupOptions
	errors int
	// updated is set when a new executable was installed: the running
	// bridge is then the old program.
	updated bool
}

// ok, warn and fail print the result of a step; fail makes setup exit 1.
func (s *setupRun) ok(format string, args ...any)   { s.report("OK", format, args...) }
func (s *setupRun) warn(format string, args ...any) { s.report("AVISO", format, args...) }
func (s *setupRun) fail(format string, args ...any) {
	s.errors++
	s.report("ERROR", format, args...)
}

func (s *setupRun) report(status, format string, args ...any) {
	_, _ = fmt.Fprintf(s.stdout, "%-6s %s\n", status, fmt.Sprintf(format, args...))
}

func newSetupCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts setupOptions
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Deja el equipo listo para usar el agente SSH de Bitwarden",
		Long: "Revisa bw y el agente, instala en WSL el puente como servicio de usuario, agrega al perfil del shell un bloque\n" +
			"marcado (SSH_AUTH_SOCK, NODE_OPTIONS y la función sshb), asegura el Include de la configuración SSH y\n" +
			"comprueba cuántas llaves se ven. Se puede repetir: solo cambia lo que falta, con respaldo .bak-<fecha>.\n\n" +
			"En WSL necesita el ejecutable de Windows de la misma versión: junto a este programa o con --windows-exe.",
		Example: "  " + name + " setup\n  " + name + " setup --windows-exe ~/" + name + "_windows_amd64.exe",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			s := &setupRun{app: a, ctx: cmd.Context(), cfg: l.Config, plat: plat, opts: opts}
			if s.ctx == nil {
				s.ctx = context.Background()
			}
			s.run()
			if s.errors > 0 {
				return &ui.UserError{Msg: fmt.Sprintf("la configuración quedó incompleta: %d paso(s) con error", s.errors), Code: ui.ExitError}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.replaceLegacy, "replace-legacy", false, "reemplaza la versión anterior (servicio y bloques del perfil) sin preguntar")
	cmd.Flags().StringVar(&opts.windowsExe, "windows-exe", "", "WSL: ejecutable de Windows a instalar")
	return cmd
}

func (s *setupRun) run() {
	s.checkBW()
	agentFree := s.checkWindowsAgentService()

	bridge := bridgeNone
	if s.plat.Kind() == platform.WSL && agentFree {
		bridge = s.installBridge()
	}
	// Without the bridge the profile would point at a socket nobody serves.
	if s.plat.Kind() != platform.WSL || bridge != bridgeNone {
		s.writeProfiles(bridge)
	}
	s.ensureInclude()
	if agentFree && (s.plat.Kind() != platform.WSL || bridge != bridgeNone) {
		s.verifyAgent(bridge)
	}
	s.checkSession()
}

func (s *setupRun) checkBW() {
	out, err := s.runCommand(s.ctx, "bw", "--version")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		s.fail("no se encontró bw: instálalo desde https://bitwarden.com/help/cli/ y vuelve a ejecutar setup")
	case err != nil:
		s.fail("bw no responde: %v", err)
	case bwTooOld(strings.TrimSpace(string(out))):
		s.warn("bw %s es anterior a la %s, la mínima admitida: actualízalo", strings.TrimSpace(string(out)), minBWVersion)
	default:
		s.ok("bw %s", strings.TrimSpace(string(out)))
	}
}

// checkWindowsAgentService reports whether the agent pipe is free for
// Bitwarden: true where there is no Windows service to compete with it.
func (s *setupRun) checkWindowsAgentService() bool {
	if k := s.plat.Kind(); k != platform.Windows && k != platform.WSL {
		return true
	}
	out, err := s.runCommand(s.ctx, "sc.exe", "qc", "ssh-agent")
	text := string(out)
	switch {
	case strings.Contains(text, "DISABLED"):
		s.ok("el servicio ssh-agent de Windows está deshabilitado")
	case strings.Contains(text, "1060"):
		s.ok("Windows no tiene el servicio ssh-agent")
	case err != nil:
		s.warn("no se pudo revisar el servicio ssh-agent de Windows (%v); debe estar deshabilitado", err)
	default:
		s.fail("el servicio ssh-agent de Windows está activo y compite con Bitwarden; %s; luego repite setup", disableServiceHint)
		return false
	}
	return true
}

func (s *setupRun) ensureInclude() {
	targets, err := s.hostTargets(s.ctx, s.plat, "", "both")
	if err != nil {
		s.fail("%v", err)
		return
	}
	for _, t := range targets {
		change, err := t.editor(s.app).EnsureInclude(t.configPath(), sshconfig.IncludeTarget())
		switch {
		case err != nil:
			s.fail("%s: %v", t.configPath(), err)
		case change == sshconfig.Unchanged:
			s.ok("%s ya incluye los hosts administrados", t.configPath())
		default:
			s.ok("%s incluye los hosts administrados", t.configPath())
		}
	}
}

// socketForProfile is the value of SSH_AUTH_SOCK, written relative to $HOME;
// "" when it is not known yet.
func (s *setupRun) socketForProfile() string {
	home := s.plat.HomeDir()
	candidates := agent.Candidates(s.plat.Kind(), home, s.cfg.Agent.Socket, "")
	socket := ""
	if s.plat.Kind() == platform.WSL || (s.cfg.Agent.Socket != "" && s.cfg.Agent.Socket != "auto") {
		socket = candidates[0]
	} else if r := s.probeAgent(s.ctx, candidates); r.Status != agent.NoAgent {
		socket = r.Address
	}
	if rest, ok := strings.CutPrefix(socket, home+string(filepath.Separator)); ok {
		return "$HOME/" + filepath.ToSlash(rest)
	}
	return socket
}

func (s *setupRun) writeProfiles(bridge bridgeMode) {
	if s.plat.Kind() == platform.Windows {
		s.writePowerShellProfiles()
		return
	}
	name := buildinfo.Name
	var env []string
	if socket := s.socketForProfile(); socket != "" {
		env = append(env, `export SSH_AUTH_SOCK="`+socket+`"`)
	} else {
		s.warn("no se encontró el agente de Bitwarden: SSH_AUTH_SOCK no se escribe; actívalo en la app y repite setup")
	}
	full := append(append([]string(nil), env...), nodeOptionsExport, `sshb() { `+name+` connect "$@"; }`)
	if bridge == bridgeFromProfile {
		full = append(full, s.bridgeStartLines()...)
	}

	home := s.plat.HomeDir()
	files := map[string][]string{}
	var order []string
	add := func(file string, body []string) {
		path := filepath.Join(home, file)
		order, files[path] = append(order, path), body
	}
	switch shell := filepath.Base(s.getenv("SHELL")); shell {
	case "zsh":
		add(".zshrc", full)
	case "bash", ".", "":
		add(".bashrc", full)
		// Login shells that are not interactive (editors, remote tools) stop
		// before the end of .bashrc.
		if len(env) > 0 {
			login := ".profile"
			if fileExists(filepath.Join(home, ".bash_profile")) {
				login = ".bash_profile"
			}
			add(login, env)
		}
	default:
		s.warn("el shell %s no se configura solo; agrega a su perfil:\n       %s", shell, strings.Join(full, "\n       "))
	}
	for _, path := range order {
		s.upsertBlock(profile.Editor{Now: s.now}, path, files[path])
	}
}

func (s *setupRun) upsertBlock(ed profile.Editor, path string, body []string) {
	changed, err := ed.Upsert(path, buildinfo.Name, body)
	switch {
	case err != nil:
		s.fail("%v", err)
	case changed:
		s.ok("perfil actualizado: %s (abre una terminal nueva)", path)
	default:
		s.ok("perfil sin cambios: %s", path)
	}
}

func (s *setupRun) writePowerShellProfiles() {
	body := []string{"function sshb { " + buildinfo.Name + " connect @args }"}
	var found int
	for _, shell := range []string{"powershell.exe", "pwsh.exe"} {
		out, err := s.runCommand(s.ctx, shell, "-NoProfile", "-NonInteractive", "-Command",
			"[Console]::OutputEncoding=[Text.Encoding]::UTF8; $PROFILE.CurrentUserAllHosts")
		path := strings.TrimSpace(string(out))
		if err != nil || path == "" {
			continue // that PowerShell is not installed
		}
		found++
		s.upsertBlock(profile.Editor{Now: s.now, CRLF: true}, path, body)
	}
	if found == 0 {
		s.warn("no se encontró el perfil de PowerShell; agrega a tu perfil: %s", body[0])
	}
}

func (s *setupRun) verifyAgent(bridge bridgeMode) {
	addresses := agent.Candidates(s.plat.Kind(), s.plat.HomeDir(), s.cfg.Agent.Socket, s.getenv("SSH_AUTH_SOCK"))
	if bridge == bridgeFromProfile {
		s.warn("el puente arranca al abrir una terminal nueva; compruébalo allí con: ssh-add -l")
		return
	}
	var r agent.Result
	for attempt := 0; ; attempt++ {
		r = s.probeAgent(s.ctx, addresses)
		// A bridge just started needs a moment.
		if r.Status != agent.NoAgent || bridge != bridgeService || attempt >= 4 {
			break
		}
		s.pause(time.Second)
	}
	switch r.Status {
	case agent.HasKeys:
		s.ok("el agente ofrece %d llave(s)", len(r.Keys))
	case agent.NoKeys:
		s.warn("el agente responde sin llaves: desbloquea Bitwarden")
	default:
		s.fail("no responde ningún agente: abre Bitwarden y activa su agente SSH (%v)", r.Err)
	}
}

func (s *setupRun) checkSession() {
	out, err := s.runCommand(s.ctx, "bw", "status")
	if errors.Is(err, exec.ErrNotFound) {
		return // already reported
	}
	var status struct {
		Status string `json:"status"`
	}
	if err != nil || json.Unmarshal(out, &status) != nil {
		s.warn("no se pudo consultar la sesión de bw")
		return
	}
	if status.Status == "unauthenticated" {
		hint := "bw login"
		if server := s.cfg.Bitwarden.Server; server != "" {
			hint = "bw config server " + server + " && bw login"
		}
		s.warn("bw no tiene sesión iniciada; ejecuta: %s", hint)
		return
	}
	s.ok("bw tiene la sesión iniciada")
}
