package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/fileutil"
	"github.com/letkode/bwkeyssh/internal/profile"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/update"
)

// bridgeMode is how the WSL bridge ended up being started.
type bridgeMode int

const (
	bridgeNone        bridgeMode = iota // not installed
	bridgeService                       // systemd user service
	bridgeFromProfile                   // no systemd: started by the shell
)

// The earlier shell-script version of this tool: its service and the blocks
// it left in the profiles. It serves the same socket, so it has to go.
const legacyUnit = "bitwarden-ssh-agent.service"

var legacyBlocks = map[string][]string{
	".bashrc":  {"bitwarden-cli", "bitwarden-ssh-agent", "ssh-helpers"},
	".profile": {"bitwarden-ssh-agent-env"},
}

func unitName() string { return buildinfo.Name + "-agent-bridge.service" }

func userUnitPath(home, unit string) string {
	return filepath.Join(home, ".config", "systemd", "user", unit)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// installBridge sets up the Windows executable and the bridge service.
// Nothing of the earlier version is touched until the new one can run.
func (s *setupRun) installBridge() bridgeMode {
	winHome, err := s.plat.WindowsHome(s.ctx)
	if err != nil {
		s.fail("no se pudo detectar la carpeta de Windows: %v", err)
		return bridgeNone
	}
	relay := windowsBinary(winHome)
	if err := s.installWindowsBinary(relay); err != nil {
		s.fail("%v", err)
		return bridgeNone
	}
	if !s.replaceLegacy() {
		return bridgeNone
	}
	self, err := s.executablePath()
	if err != nil {
		s.fail("no se pudo localizar este programa: %v", err)
		return bridgeNone
	}
	command := []string{self, "bridge", "--relay", relay}
	if s.app.opts.ConfigPath != "" {
		command = append(command, "--config", s.app.opts.ConfigPath)
	}

	out, _ := s.runCommand(s.ctx, "systemctl", "--user", "is-system-running")
	switch strings.TrimSpace(string(out)) {
	case "running", "degraded", "starting":
	default:
		s.warn("systemd no está activo en WSL. Actívalo con «[boot] systemd=true» en /etc/wsl.conf y «wsl --shutdown»;\n" +
			"       mientras tanto el puente se arranca desde el perfil del shell")
		return bridgeFromProfile
	}
	return s.installService(command)
}

func (s *setupRun) installService(command []string) bridgeMode {
	unit := unitName()
	path := userUnitPath(s.plat.HomeDir(), unit)
	content := unitFile(command)
	existing, err := os.ReadFile(path) //nolint:gosec // our own unit file
	changed := err != nil || string(existing) != content
	if changed {
		if _, err := fileutil.Backup(path, s.now()); err != nil {
			s.fail("%v", err)
			return bridgeNone
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil { //nolint:gosec // the usual mode of systemd folders
			s.fail("%v", err)
			return bridgeNone
		}
		if err := fileutil.WriteAtomic(path, []byte(content), 0o644); err != nil { //nolint:gosec // a unit file holds no secrets
			s.fail("%v", err)
			return bridgeNone
		}
	}
	start := "start"
	if changed || s.updated {
		start = "restart"
	}
	for _, args := range [][]string{{"daemon-reload"}, {"enable", unit}, {start, unit}} {
		if _, err := s.runCommand(s.ctx, "systemctl", append([]string{"--user"}, args...)...); err != nil {
			s.fail("systemctl --user %s: %v", strings.Join(args, " "), err)
			return bridgeNone
		}
	}
	s.enableLinger()
	switch {
	case changed:
		s.ok("servicio del puente instalado: %s", unit)
	case s.updated:
		s.ok("servicio del puente reiniciado con la versión nueva: %s", unit)
	default:
		s.ok("servicio del puente sin cambios: %s", unit)
	}
	return bridgeService
}

// enableLinger keeps the user's services running without a session. Asking
// first matters: enable-linger can be denied when it is already on.
func (s *setupRun) enableLinger() {
	out, err := s.runCommand(s.ctx, "loginctl", "show-user", s.getenv("USER"), "--property=Linger")
	if err == nil && strings.TrimSpace(string(out)) == "Linger=yes" {
		return
	}
	if _, err := s.runCommand(s.ctx, "loginctl", "enable-linger"); err == nil {
		return
	}
	manual := "sudo loginctl enable-linger " + s.getenv("USER")
	interactive := s.askPrompter().Interactive()
	if s.consent("¿Activar linger con sudo, para que el puente siga sin terminales abiertas? Puede pedir tu contraseña") {
		args := []string{"loginctl", "enable-linger", s.getenv("USER")}
		if !interactive {
			args = append([]string{"-n"}, args...) // never wait for a password
		}
		if _, err := s.runCommand(s.ctx, "sudo", args...); err == nil {
			s.ok("linger activado")
			return
		}
	}
	s.warn("linger no está activo: el puente corre mientras haya una sesión de WSL abierta; actívalo con: %s", manual)
}

// systemdQuote quotes one word of ExecStart.
func systemdQuote(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$").Replace(s)
	return `"` + s + `"`
}

func unitFile(command []string) string {
	words := make([]string, len(command))
	for i, w := range command {
		words[i] = systemdQuote(w)
	}
	return "[Unit]\n" +
		"Description=" + buildinfo.Name + " SSH agent bridge to Windows\n\n" +
		"[Service]\n" +
		"ExecStart=" + strings.Join(words, " ") + "\n" +
		"Restart=always\n" +
		"RestartSec=2\n\n" +
		"[Install]\n" +
		"WantedBy=default.target\n"
}

// bridgeStartLines start the bridge from the shell when there is no systemd.
func (s *setupRun) bridgeStartLines() []string {
	self, err := s.executablePath()
	if err != nil {
		self = buildinfo.Name
	}
	return []string{
		`if ! ss -lx 2>/dev/null | grep -qF "$SSH_AUTH_SOCK"; then`,
		`  (nohup "` + self + `" bridge >/dev/null 2>&1 &)`,
		`fi`,
	}
}

// legacyFound lists what is left of the earlier version.
func (s *setupRun) legacyFound() (unit bool, blocks map[string][]string) {
	home := s.plat.HomeDir()
	unit = fileExists(userUnitPath(home, legacyUnit))
	blocks = map[string][]string{}
	for file, names := range legacyBlocks {
		for _, name := range names {
			if _, ok, err := profile.Block(filepath.Join(home, file), name); err == nil && ok {
				blocks[file] = append(blocks[file], name)
			}
		}
	}
	return unit, blocks
}

// unitActive reports whether the legacy service is enabled or running; once
// disabled, its file stays and does no harm.
func (s *setupRun) unitActive(unit string) bool {
	enabled, _ := s.runCommand(s.ctx, "systemctl", "--user", "is-enabled", unit)
	active, _ := s.runCommand(s.ctx, "systemctl", "--user", "is-active", unit)
	return strings.TrimSpace(string(enabled)) == "enabled" || strings.TrimSpace(string(active)) == "active"
}

// replaceLegacy removes the earlier version after the user agrees. It returns
// false when it is still there, so the new bridge must not be installed.
func (s *setupRun) replaceLegacy() bool {
	unit, blocks := s.legacyFound()
	unit = unit && s.unitActive(legacyUnit)
	if !unit && len(blocks) == 0 {
		return true
	}
	var found []string
	if unit {
		found = append(found, "servicio "+legacyUnit)
	}
	for _, file := range []string{".bashrc", ".profile"} {
		if names := blocks[file]; len(names) > 0 {
			found = append(found, fmt.Sprintf("bloques %s en ~/%s", strings.Join(names, ", "), file))
		}
	}
	s.warn("hay una versión anterior que usa el mismo socket: %s", strings.Join(found, "; "))

	agreed := s.opts.replaceLegacy
	if prompt := s.askPrompter(); !agreed && prompt.Interactive() {
		answer, err := prompt.Confirm(ui.ConfirmQuestion{
			Question:    ui.Question{Title: "¿Deshabilitar el servicio anterior y quitar esos bloques (con respaldo)?", Flag: "--replace-legacy"},
			Destructive: true,
		})
		agreed = err == nil && answer
	}
	if !agreed {
		s.fail("el puente no se instaló para no chocar con la versión anterior; repite con --replace-legacy cuando quieras reemplazarla")
		return false
	}
	if unit {
		if _, err := s.runCommand(s.ctx, "systemctl", "--user", "disable", "--now", legacyUnit); err != nil {
			s.fail("no se pudo deshabilitar %s: %v", legacyUnit, err)
			return false
		}
		s.ok("servicio %s detenido y deshabilitado (sus archivos no se borran)", legacyUnit)
	}
	ed := profile.Editor{Now: s.now}
	for file, names := range blocks {
		path := filepath.Join(s.plat.HomeDir(), file)
		for _, name := range names {
			if _, err := ed.Remove(path, name); err != nil {
				s.fail("%v", err)
				return false
			}
		}
		s.ok("quitados de %s los bloques %s (respaldo .bak-<fecha>)", path, strings.Join(names, ", "))
	}
	s.ok("para volver atrás: restaura los respaldos y ejecuta systemctl --user enable --now %s", legacyUnit)
	return true
}

// versionOf asks a Windows executable for its version through WSL interop.
func (s *setupRun) versionOf(exe string) (string, error) {
	out, err := s.runCommand(s.ctx, exe, "version", "--json")
	if err != nil {
		return "", err
	}
	var v struct{ Version, Commit string }
	if err := json.Unmarshal(out, &v); err != nil {
		return "", fmt.Errorf("unexpected output of %s", exe)
	}
	return v.Version + " (" + v.Commit + ")", nil
}

// windowsExeSource is the executable to install: --windows-exe, or the one
// next to this program under its plain or release name.
func (s *setupRun) windowsExeSource() string {
	if s.opts.windowsExe != "" {
		return expandHome(s.opts.windowsExe, s.plat.HomeDir())
	}
	self, err := s.executablePath()
	if err != nil {
		return ""
	}
	dir := filepath.Dir(self)
	for _, name := range []string{buildinfo.Name + ".exe", buildinfo.Name + "_windows_" + runtime.GOARCH + ".exe"} {
		if p := filepath.Join(dir, name); fileExists(p) {
			return p
		}
	}
	return ""
}

// installWindowsBinary leaves at dest the Windows executable of this same
// version.
func (s *setupRun) installWindowsBinary(dest string) error {
	want := buildinfo.Version + " (" + buildinfo.Commit + ")"
	source := s.windowsExeSource()
	if got, err := s.versionOf(dest); err == nil && got == want {
		s.ok("ejecutable de Windows al día: %s", dest)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil { //nolint:gosec // a program folder
		return fmt.Errorf("create %s: %w", filepath.Dir(dest), err)
	}
	staged := strings.TrimSuffix(dest, ".exe") + ".new.exe"
	defer func() { _ = os.Remove(staged) }() // no-op once renamed
	if source != "" {
		if err := copyFile(source, staged); err != nil {
			return fmt.Errorf("no se pudo copiar %s: %w", source, err)
		}
	} else {
		if err := s.downloadWindowsBinary(staged); err != nil {
			return fmt.Errorf("falta el ejecutable de Windows de la versión %s y no se pudo descargar (%w): descarga %s del release y repite con --windows-exe <ruta>",
				want, err, assetName("windows"))
		}
		source = assetName("windows")
	}
	got, err := s.versionOf(staged)
	if err != nil {
		return fmt.Errorf("%s no se pudo ejecutar desde WSL: %w", source, err)
	}
	if got != want {
		return fmt.Errorf("%s es la versión %s y este programa es la %s: usa el ejecutable del mismo release", source, got, want)
	}
	if err := update.Replace(dest, staged); err != nil {
		return fmt.Errorf("no se pudo instalar %s: %w", dest, err)
	}
	s.updated = true
	s.ok("ejecutable de Windows instalado: %s", dest)
	return nil
}

func copyFile(source, dest string) error {
	in, err := os.Open(source) //nolint:gosec // the executable the user pointed to
	if err != nil {
		return err
	}
	defer func() { _ = in.Close() }()
	out, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755) //nolint:gosec // an executable
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
