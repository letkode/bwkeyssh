package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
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

// localBinPath adds ~/.local/bin to the PATH only when it is not there.
const localBinPath = `case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac`

const nodeOptionsExport = `export NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`

// disableServiceHint is the PowerShell that frees the agent pipe for Bitwarden.
const disableServiceHint = "en PowerShell como administrador: Stop-Service ssh-agent; Set-Service ssh-agent -StartupType Disabled"

// minBWVersion is the oldest bw supported.
const minBWVersion = "2025.1.2"

func bwTooOld(version string) bool { return update.Newer(minBWVersion, version) }

type setupOptions struct {
	replaceLegacy bool
	windowsExe    string
	// installMissing consents beforehand to installing what is missing.
	installMissing bool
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
	// bw is the executable to run: a full path when just installed.
	bw string
	// localBin is set when programs live in ~/.local/bin, which a new
	// system may not have in its PATH.
	localBin bool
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
			"Si falta algo (bw, linger, el servicio ssh-agent de Windows por deshabilitar) lo ofrece y solo actúa si dices\n" +
			"que sí; sin terminal, solo con --install-missing. En WSL descarga el ejecutable de Windows de esta versión.",
		Example: "  " + name + " setup\n  " + name + " setup --windows-exe ~/" + name + "_windows_amd64.exe",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// setup and uninstall work on the default account and on every
			// profile, never on just the selected one.
			l, err := a.loadProfiles()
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
	cmd.Flags().BoolVar(&opts.installMissing, "install-missing", false, "instala o activa lo que falte sin preguntar")
	cmd.Flags().StringVar(&opts.windowsExe, "windows-exe", "", "WSL: ejecutable de Windows a instalar")
	return cmd
}

// consent asks before installing or changing something outside this tool.
// --yes is not enough: only an answer or --install-missing.
func (s *setupRun) consent(question string) bool {
	if s.opts.installMissing {
		return true
	}
	prompt := s.askPrompter()
	if !prompt.Interactive() {
		return false
	}
	answer, err := prompt.Confirm(ui.ConfirmQuestion{
		Question:    ui.Question{Title: question, Flag: "--install-missing"},
		Destructive: true,
	})
	return err == nil && answer
}

func (s *setupRun) run() {
	s.bw = "bw"
	if self, err := s.executablePath(); err == nil && s.plat.Kind() != platform.Windows {
		s.localBin = filepath.Dir(self) == filepath.Join(s.plat.HomeDir(), ".local", "bin")
	}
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

// bwInstallPath is where setup puts the Bitwarden CLI.
func (s *setupRun) bwInstallPath() string {
	if s.plat.Kind() == platform.Windows {
		return filepath.Join(s.plat.HomeDir(), "AppData", "Local", buildinfo.Name, "bin", "bw.exe")
	}
	return filepath.Join(s.plat.HomeDir(), ".local", "bin", "bw")
}

func (s *setupRun) checkBW() {
	out, err := s.runCommand(s.ctx, s.bw, "--version")
	if errors.Is(err, exec.ErrNotFound) {
		dest := s.bwInstallPath()
		switch {
		case fileExists(dest):
			s.warn("bw está en %s, que no está en el PATH de esta terminal", dest)
		case s.consent("Falta bw, el CLI de Bitwarden. ¿Descargarlo de Bitwarden e instalarlo en " + dest + "?"):
			client := update.Client{Repo: update.BitwardenRepo}
			if s.bwReleases != nil {
				client = s.bwReleases()
			}
			_, _ = fmt.Fprintln(s.stderr, "Descargando bw…")
			version, err := client.FetchBW(s.ctx, goosOf(s.plat.Kind()), runtime.GOARCH, dest)
			if err != nil {
				s.fail("no se pudo instalar bw: %v; instálalo desde https://bitwarden.com/help/cli/", err)
				return
			}
			s.ok("bw %s descargado de Bitwarden y verificado: %s", version, dest)
		default:
			s.fail("no se encontró bw: repite setup y acepta instalarlo (o usa --install-missing), o instálalo desde https://bitwarden.com/help/cli/")
			return
		}
		s.bw = dest
		s.localBin = s.plat.Kind() != platform.Windows
		out, err = s.runCommand(s.ctx, s.bw, "--version")
	}
	switch version := strings.TrimSpace(string(out)); {
	case err != nil:
		s.fail("bw no responde: %v", err)
	case bwTooOld(version):
		s.warn("bw %s es anterior a la %s, la mínima admitida: actualízalo", version, minBWVersion)
	default:
		s.ok("bw %s", version)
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
		if s.disableWindowsAgentService() {
			s.ok("servicio ssh-agent de Windows detenido y deshabilitado")
			return true
		}
		s.fail("el servicio ssh-agent de Windows está activo y compite con Bitwarden; %s; luego repite setup", disableServiceHint)
		return false
	}
	return true
}

// disableWindowsAgentService stops the service through an elevated
// PowerShell: Windows shows its own permission prompt.
func (s *setupRun) disableWindowsAgentService() bool {
	// Without a terminal nobody is there to answer the Windows prompt.
	if !s.askPrompter().Interactive() ||
		!s.consent("El servicio ssh-agent de Windows compite con Bitwarden. ¿Deshabilitarlo? Windows pedirá permiso de administrador") {
		return false
	}
	_, err := s.runCommand(s.ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command",
		"Start-Process powershell.exe -Verb RunAs -Wait -ArgumentList '-NoProfile','-Command','Stop-Service ssh-agent; Set-Service ssh-agent -StartupType Disabled'")
	if err != nil {
		return false
	}
	out, _ := s.runCommand(s.ctx, "sc.exe", "qc", "ssh-agent")
	return strings.Contains(string(out), "DISABLED")
}

func (s *setupRun) ensureInclude() {
	targets, err := s.hostTargets(s.ctx, s.plat, "", "both")
	if err != nil {
		s.fail("%v", err)
		return
	}
	for _, t := range targets {
		change, err := t.editor(s.app).EnsureInclude(t.configPath(), includeTargets(s.cfg)...)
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
		s.checkExecutionPolicy()
		return
	}
	name := buildinfo.Name
	var env []string
	if socket := s.socketForProfile(); socket != "" {
		env = append(env, `export SSH_AUTH_SOCK="`+socket+`"`)
	} else {
		s.warn("no se encontró el agente de Bitwarden: SSH_AUTH_SOCK no se escribe; actívalo en la app y repite setup")
	}
	if s.localBin {
		env = append(env, localBinPath)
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

// executionPolicy is what Windows PowerShell runs scripts under; its profile,
// where sshb lives, is a script. Empty when it cannot be read.
func (a *app) executionPolicy(ctx context.Context) string {
	out, err := a.runCommand(ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "Get-ExecutionPolicy")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// allowProfiles is the command that lets PowerShell run the user's profile.
const allowProfiles = "Set-ExecutionPolicy -Scope CurrentUser -ExecutionPolicy RemoteSigned"

// checkExecutionPolicy tells, and offers to fix, a policy that stops
// PowerShell from loading the profile, which leaves sshb undefined.
func (s *setupRun) checkExecutionPolicy() {
	switch policy := s.executionPolicy(s.ctx); policy {
	case "Restricted":
		if s.consent("PowerShell no ejecuta tu perfil (política Restricted), así que sshb no existiría. ¿Cambiar la política de tu usuario a RemoteSigned? No necesita administrador") {
			_, err := s.runCommand(s.ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", allowProfiles+" -Force")
			if err == nil && s.executionPolicy(s.ctx) != "Restricted" {
				s.ok("política de PowerShell de tu usuario: RemoteSigned (abre una PowerShell nueva)")
				return
			}
		}
		s.warn("PowerShell no ejecuta tu perfil (política Restricted) y sshb no existirá; en PowerShell: %s", allowProfiles)
	case "AllSigned":
		s.warn("la política AllSigned de PowerShell exige firmar tu perfil: sshb no se cargará; usa %s connect", buildinfo.Name)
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
		s.fail("no responde ningún agente: abre Bitwarden y activa su agente SSH")
		if s.app.opts.Verbose {
			_, _ = fmt.Fprintf(s.stderr, "Detalle: %v\n", r.Err)
		}
	}
}

func (s *setupRun) checkSession() {
	out, err := s.runCommand(s.ctx, s.bw, "status")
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
