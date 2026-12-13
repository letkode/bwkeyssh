package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/profile"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
	"github.com/letkode/bwkeyssh/internal/ui"
)

// maxOfferedKeys is how many keys a server usually accepts being offered
// before it answers "Too many authentication failures".
const maxOfferedKeys = 6

const (
	findingOK    = "ok"
	findingWarn  = "warn"
	findingError = "error"
)

// finding is the result of one check.
type finding struct {
	Check   string `json:"check"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Cause   string `json:"cause,omitempty"`
	Fix     string `json:"fix,omitempty"`
}

type doctorRun struct {
	*app
	ctx      context.Context
	cfg      config.Config
	plat     platform.Platform
	findings []finding
	noAgent  bool
	agent    agent.Result
}

func (d *doctorRun) ok(check, format string, args ...any) {
	d.findings = append(d.findings, finding{Check: check, Status: findingOK, Message: fmt.Sprintf(format, args...)})
}

func (d *doctorRun) problem(status, check, message, cause, fix string) {
	d.findings = append(d.findings, finding{Check: check, Status: status, Message: message, Cause: cause, Fix: fix})
}

const symptoms = `Síntomas que no se ven sin conectar:
  Permission denied (publickey)             la llave no está autorizada o el usuario es otro: host authorize
  Too many authentication failures          el cliente ofrece todas las llaves: host add --key
  agent refused operation                   activa ssh.pubkey_unbound = true y escribe el host otra vez con host add
  No provider available for Unknown key file  JetBrains no lee un .pub: host add --agent`

func newDoctorCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:   "doctor",
		Short: "Revisa la instalación y explica cómo arreglar cada problema",
		Long: "Revisa bw, el agente, el puente de WSL, el perfil, la configuración SSH y los .pub, sin cambiar nada.\n" +
			"Sale con 4 si no hay agente y con 1 si hay otro error.\n\n" + symptoms,
		Example: "  " + name + " doctor\n  " + name + " doctor --json",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			// The general checks are those of the default account; each
			// profile is checked on its own afterwards.
			l, err := a.loadProfiles()
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			d := &doctorRun{app: a, ctx: cmd.Context(), cfg: l.Config, plat: plat}
			if d.ctx == nil {
				d.ctx = context.Background()
			}
			d.run()
			return d.report()
		},
	}
}

func (d *doctorRun) run() {
	d.checkBW()
	d.checkWindowsService()
	if d.plat.Kind() == platform.WSL {
		d.checkBridge()
		d.checkLegacy()
	}
	keys := d.checkAgent()
	if d.plat.Kind() != platform.Windows {
		d.checkProfile()
	} else if d.executionPolicy(d.ctx) == "Restricted" {
		d.problem(findingWarn, "execution-policy", "PowerShell no ejecuta tu perfil (política Restricted)",
			"sshb no existe porque el perfil no se carga", "en PowerShell: "+allowProfiles+", o ejecuta "+buildinfo.Name+" setup")
	}
	d.checkSSHConfig(keys)
	d.checkProfiles()
}

func (d *doctorRun) report() error {
	var errs int
	for _, f := range d.findings {
		if f.Status == findingError {
			errs++
		}
	}
	if d.opts.JSON {
		if err := writeJSON(d.stdout, d.findings); err != nil {
			return err
		}
	} else {
		labels := map[string]string{findingOK: "OK", findingWarn: "AVISO", findingError: "ERROR"}
		for _, f := range d.findings {
			_, _ = fmt.Fprintf(d.stdout, "%-6s %s\n", labels[f.Status], f.Message)
			if f.Cause != "" {
				_, _ = fmt.Fprintf(d.stdout, "       Causa:   %s\n", f.Cause)
			}
			if f.Fix != "" {
				_, _ = fmt.Fprintf(d.stdout, "       Arreglo: %s\n", f.Fix)
			}
		}
	}
	switch {
	case d.noAgent:
		return &ui.UserError{Msg: "el agente SSH no está disponible", Code: ui.ExitNoAgent}
	case errs > 0:
		return &ui.UserError{Msg: fmt.Sprintf("se encontraron %d error(es)", errs), Code: ui.ExitError}
	}
	return nil
}

func (d *doctorRun) checkBW() {
	out, err := d.runCommand(d.ctx, "bw", "--version")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		d.problem(findingError, "bw", "falta bw", "no está instalado o no está en el PATH", "instálalo desde https://bitwarden.com/help/cli/")
		return
	case err != nil:
		d.problem(findingError, "bw", "bw no responde", err.Error(), "reinstala bw")
		return
	}
	if v := strings.TrimSpace(string(out)); bwTooOld(v) {
		d.problem(findingWarn, "bw", "bw "+v+" es anterior a la "+minBWVersion, "versión no admitida", "actualiza bw")
	} else {
		d.ok("bw", "bw %s", v)
	}
	out, err = d.runCommand(d.ctx, "bw", "status")
	var status struct {
		Status string `json:"status"`
	}
	switch {
	case err != nil || json.Unmarshal(out, &status) != nil:
		d.problem(findingWarn, "session", "no se pudo consultar la sesión de bw", "", "")
	case status.Status == "unauthenticated":
		fix := "bw login"
		if server := d.cfg.Bitwarden.Server; server != "" {
			fix = "bw config server " + server + " && bw login"
		}
		d.problem(findingWarn, "session", "bw no tiene sesión iniciada", "nunca se ejecutó bw login", fix)
	default:
		d.ok("session", "bw tiene la sesión iniciada")
	}
}

func (d *doctorRun) checkWindowsService() {
	if k := d.plat.Kind(); k != platform.Windows && k != platform.WSL {
		return
	}
	out, err := d.runCommand(d.ctx, "sc.exe", "qc", "ssh-agent")
	switch text := string(out); {
	case strings.Contains(text, "DISABLED"), strings.Contains(text, "1060"):
		d.ok("windows-agent", "el servicio ssh-agent de Windows no compite con Bitwarden")
	case err != nil:
		d.problem(findingWarn, "windows-agent", "no se pudo revisar el servicio ssh-agent de Windows", err.Error(), "")
	default:
		d.problem(findingError, "windows-agent", "el servicio ssh-agent de Windows está activo",
			"toma el pipe del agente y las llaves de Bitwarden no aparecen", disableServiceHint)
	}
}

func (d *doctorRun) checkBridge() {
	fix := buildinfo.Name + " setup"
	winHome, err := d.plat.WindowsHome(d.ctx)
	if err != nil {
		d.problem(findingError, "windows-exe", "no se detecta la carpeta de Windows", err.Error(), "")
	} else {
		s := &setupRun{app: d.app, ctx: d.ctx, plat: d.plat}
		switch got, err := s.versionOf(windowsBinary(winHome)); {
		case err != nil:
			d.problem(findingError, "windows-exe", "falta el ejecutable de Windows o no se puede ejecutar", windowsBinary(winHome), fix)
		case got != buildinfo.Version+" ("+buildinfo.Commit+")":
			d.problem(findingWarn, "windows-exe", "el ejecutable de Windows es de otra versión: "+got, "se actualizó solo el de WSL", fix+" --windows-exe <ejecutable del mismo release>")
		default:
			d.ok("windows-exe", "ejecutable de Windows al día")
		}
	}
	out, _ := d.runCommand(d.ctx, "systemctl", "--user", "is-system-running")
	switch strings.TrimSpace(string(out)) {
	case "running", "degraded", "starting":
		active, _ := d.runCommand(d.ctx, "systemctl", "--user", "is-active", unitName())
		if strings.TrimSpace(string(active)) == "active" {
			d.ok("bridge", "el puente está activo (%s)", unitName())
			return
		}
		d.problem(findingError, "bridge", "el puente no está activo", "el servicio no está instalado o se detuvo",
			fix+"; detalle con: journalctl --user -u "+unitName())
	default:
		d.problem(findingWarn, "bridge", "systemd no está activo: el puente se arranca desde el perfil", "", "activa systemd en /etc/wsl.conf y repite "+fix)
	}
}

func (d *doctorRun) checkLegacy() {
	s := &setupRun{app: d.app, ctx: d.ctx, plat: d.plat}
	unit, blocks := s.legacyFound()
	if (unit && s.unitActive(legacyUnit)) || len(blocks) > 0 {
		d.problem(findingWarn, "legacy", "queda algo de la versión anterior", "usa el mismo socket que el puente", buildinfo.Name+" setup")
	}
}

// checkAgent returns how many keys the agent offers.
func (d *doctorRun) checkAgent() int {
	kind := d.plat.Kind()
	r := d.probeAgent(d.ctx, agent.Candidates(kind, d.plat.HomeDir(), d.cfg.Agent.Socket, d.getenv("SSH_AUTH_SOCK")))
	d.agent = r
	switch r.Status {
	case agent.HasKeys:
		d.ok("agent", "el agente ofrece %d llave(s)", len(r.Keys))
		if kind != platform.Windows {
			if sock := d.getenv("SSH_AUTH_SOCK"); sock != r.Address {
				d.problem(findingWarn, "auth-sock", fmt.Sprintf("SSH_AUTH_SOCK es %q y el agente está en %s", sock, r.Address),
					"esta terminal no cargó el perfil o apunta a otro agente", "abre una terminal nueva o ejecuta "+buildinfo.Name+" setup")
			}
		}
		return len(r.Keys)
	case agent.NoKeys:
		d.problem(findingError, "agent", "el agente no tiene llaves (The agent has no identities)", "la bóveda está bloqueada", "desbloquea Bitwarden")
	default:
		d.noAgent = true
		cause := "Bitwarden está cerrado o tiene el agente SSH desactivado"
		if kind == platform.WSL {
			cause = "Bitwarden está cerrado, tiene el agente SSH desactivado o el puente está caído"
		}
		d.problem(findingError, "agent", "no responde ningún agente (Error connecting to agent)", cause,
			"abre Bitwarden y activa el agente SSH; "+buildinfo.Name+" setup")
	}
	return 0
}

func (d *doctorRun) checkProfile() {
	home := d.plat.HomeDir()
	for _, file := range []string{".bashrc", ".zshrc"} {
		if _, ok, err := profile.Block(filepath.Join(home, file), buildinfo.Name); err == nil && ok {
			d.ok("profile", "el perfil ~/%s tiene el bloque (SSH_AUTH_SOCK, NODE_OPTIONS y sshb)", file)
			return
		}
	}
	d.problem(findingWarn, "profile", "el perfil del shell no está configurado",
		"sin NODE_OPTIONS, bw puede fallar en WSL con ETIMEDOUT o Syncing failed", buildinfo.Name+" setup")
}

func (d *doctorRun) checkSSHConfig(agentKeys int) {
	targets, err := d.hostTargets(d.ctx, d.plat, "", "both")
	if err != nil {
		d.problem(findingError, "ssh-config", err.Error(), "", "")
		return
	}
	def := d.cfg.Keys.DefaultKey
	for _, t := range targets {
		block, ok, err := profile.Block(t.configPath(), buildinfo.Name)
		switch {
		case err != nil || !ok:
			d.problem(findingWarn, "include", t.configPath()+" no incluye los hosts administrados", "falta el Include", buildinfo.Name+" setup")
		case len(d.cfg.Profiles) > 0 && !strings.Contains(strings.Join(block, "\n"), sshconfig.ProfileIncludeTarget()):
			d.problem(findingWarn, "include", t.configPath()+" no incluye los hosts de los perfiles", "el Include es anterior a los perfiles", buildinfo.Name+" setup")
		default:
			d.ok("include", "%s incluye los hosts administrados", t.configPath())
		}
		defPub := filepath.Join(t.sshDir, def+".pub")
		if _, err := os.Stat(defPub); err != nil {
			d.problem(findingWarn, "default-pub", "falta "+defPub, "sin él no se puede elegir la llave por defecto", buildinfo.Name+" keys pub "+def)
		} else {
			d.ok("default-pub", "está el .pub de la llave por defecto en %s", t.sshDir)
		}
		d.checkHosts(t, agentKeys)
		d.checkLooseKeys(t)
	}
}

// checkLooseKeys warns about private key files in a .ssh folder: they are
// what this tool exists to avoid, and clients may pick them up on their own.
// It only reads them, and never shows their content.
func (d *doctorRun) checkLooseKeys(t sshTarget) {
	entries, err := os.ReadDir(t.sshDir)
	if err != nil {
		return // no folder, nothing loose
	}
	for _, e := range entries {
		path := filepath.Join(t.sshDir, e.Name())
		fi, err := os.Stat(path)
		if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxKeyFileSize {
			continue
		}
		protection, private := privateKeyFile(path)
		if !private {
			continue
		}
		d.problem(findingWarn, "private-key", "hay una llave privada en disco ("+protection+"): "+path,
			"quien lea el archivo se la lleva; además JetBrains puede usarla sin que lo notes",
			buildinfo.Name+" keys import "+path+" --remove-originals (si Bitwarden ya tiene otra llave con ese nombre, renombra antes el archivo)")
	}
}

// privateKeyFile reports whether path holds a private key and how it is
// protected.
func privateKeyFile(path string) (protection string, private bool) {
	data, err := os.ReadFile(path) //nolint:gosec // a file of the user's .ssh folder
	if err != nil {
		return "", false
	}
	defer clear(data)
	switch format, _ := keys.Detect(data); format { //nolint:exhaustive // only the private formats matter
	case keys.OpenSSH, keys.PEMPKCS1, keys.PEMSEC1, keys.PKCS8, keys.PKCS8Encrypted, keys.PPKv2, keys.PPKv3:
	default:
		return "", false
	}
	switch _, _, err := keys.Parse(data, nil); {
	case err == nil:
		return "sin passphrase", true
	case errors.Is(err, keys.ErrPassphraseRequired):
		return "con passphrase", true
	}
	return "formato no legible", true
}

func (d *doctorRun) checkHosts(t sshTarget, agentKeys int) {
	hosts, err := sshconfig.List(t.hostsPath())
	if err != nil {
		d.problem(findingError, "hosts", err.Error(), "", "")
		return
	}
	for _, h := range hosts {
		who := h.Alias + " (" + t.label + ")"
		if h.IdentityFile != "" {
			key := keyOf(h.IdentityFile)
			if _, err := os.Stat(identityPath(t.sshDir, h.IdentityFile)); err != nil {
				d.problem(findingError, "host-pub", "el host "+who+" usa la llave "+key+" y falta su .pub",
					"ssh no puede elegirla en el agente", buildinfo.Name+" keys pub "+key+profileFlag(t.profile))
			}
		} else if agentKeys > maxOfferedKeys {
			d.problem(findingWarn, "host-agent", fmt.Sprintf("el host %s no fija una llave y el agente tiene %d", who, agentKeys),
				"el servidor puede responder Too many authentication failures", buildinfo.Name+" host add "+h.Alias+" --key <llave>, salvo que el cliente lo exija así")
		}
		if h.Managed && h.IdentityFile != "" && h.PubkeyUnbound && !d.cfg.SSH.PubkeyUnbound {
			d.problem(findingWarn, "unbound", "el host "+who+" tiene PubkeyAuthentication unbound",
				"JetBrains Gateway falla con Too many authentication failures (Socket closed)", rewriteHost(h)+profileFlag(t.profile)+" (reescribe el host)")
		}
		if h.Managed && strings.HasPrefix(h.IdentityAgent, `\`) {
			d.problem(findingError, "agent-path", "el host "+who+" tiene la ruta del agente con \\ y ssh de Windows no la entiende",
				"ssh no llega al agente: Permission denied (publickey)", rewriteHost(h)+profileFlag(t.profile)+" (reescribe el host)")
		}
		if h.Managed && h.IdentityFile == "" && h.PubkeyUnbound {
			d.problem(findingError, "agent-unbound", "el host "+who+" es de agente y tiene PubkeyAuthentication unbound",
				"JetBrains Gateway falla con Too many authentication failures (Socket closed)", rewriteHost(h)+profileFlag(t.profile)+" (reescribe el host)")
		}
		if h.Managed && h.IdentityFile != "" && d.cfg.SSH.PubkeyUnbound && !h.PubkeyUnbound {
			d.problem(findingWarn, "pubkey-unbound", "el host "+who+" no tiene PubkeyAuthentication unbound",
				"el agente puede responder agent refused operation", rewriteHost(h)+profileFlag(t.profile)+" (reescribe el host)")
		}
	}
}

// checkProfiles checks the accounts besides the default one: their bw
// session, their hosts and whether the agent holds the keys those need.
func (d *doctorRun) checkProfiles() {
	if len(d.cfg.Profiles) == 0 {
		return
	}
	targets, err := d.hostTargets(d.ctx, d.plat, "", "both")
	if err != nil {
		return // already reported by checkSSHConfig
	}
	for _, name := range d.cfg.ProfileNames() {
		if name != config.DefaultProfile {
			d.checkProfileSession(name)
			for _, t := range targets {
				d.checkHosts(t.inProfile(name), len(d.agent.Keys))
			}
		}
		if d.agent.Status != agent.NoAgent {
			d.checkProfileAccount(name, targets)
		}
	}
}

func (d *doctorRun) checkProfileSession(name string) {
	l, err := d.profileConfig(name)
	if err != nil {
		d.problem(findingError, "profile-session", err.Error(), "", "")
		return
	}
	acct, err := d.accountFor(l.Config)
	if err != nil {
		d.problem(findingWarn, "profile-session", "no se pudo consultar la sesión del perfil "+name, err.Error(), "")
		return
	}
	switch state, err := acct.Status(d.ctx); {
	case err != nil:
		d.problem(findingWarn, "profile-session", "no se pudo consultar la sesión del perfil "+name, err.Error(), "")
	case state == "unauthenticated":
		d.problem(findingWarn, "profile-session", "el perfil "+name+" no tiene sesión iniciada en bw", "",
			buildinfo.Name+" profile login "+name)
	default:
		d.ok("profile-session", "el perfil %s tiene la sesión iniciada", name)
	}
}

// checkProfileAccount lists the hosts of a profile whose key the agent does
// not offer now, which usually means another account is the active one.
func (d *doctorRun) checkProfileAccount(name string, targets []sshTarget) {
	var missing []string
	for _, t := range targets {
		t = t.inProfile(name)
		hosts, err := sshconfig.List(t.hostsPath())
		if err != nil {
			continue // checkHosts reports it
		}
		for _, h := range hosts {
			if h.IdentityFile != "" && !agentOffers(d.agent, identityPath(t.sshDir, h.IdentityFile)) && !slices.Contains(missing, h.Alias) {
				missing = append(missing, h.Alias)
			}
		}
	}
	if len(missing) == 0 {
		return
	}
	d.problem(findingWarn, "profile-account",
		fmt.Sprintf("el agente no ofrece ahora las llaves del perfil %s (hosts: %s)", name, strings.Join(missing, ", ")),
		"la app de Bitwarden solo sirve las llaves de la cuenta activa",
		"activa la cuenta del perfil "+name+" en la app antes de conectar a esos hosts")
}

// rewriteHost is the command that writes a host again, with the values it
// already has.
func rewriteHost(h sshconfig.Host) string {
	args := []string{buildinfo.Name, "host", "add", h.Alias, h.HostName}
	if h.User != "" {
		args = append(args, h.User)
	}
	if h.User != "" && h.Port != 0 {
		args = append(args, strconv.Itoa(h.Port))
	}
	if h.IdentityFile == "" {
		return strings.Join(append(args, "--agent"), " ")
	}
	return strings.Join(append(args, "--key", keyOf(h.IdentityFile)), " ")
}
