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
	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/profile"
	"go.letkode.cl/bwkeyssh/internal/sshconfig"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/cli-kit/doctor"
)

// maxOfferedKeys is how many keys a server usually accepts being offered
// before it answers "Too many authentication failures".
const maxOfferedKeys = 6

type doctorRun struct {
	*app
	ctx     context.Context
	cfg     config.Config
	plat    platform.Platform
	report  doctor.Report
	noAgent bool
	agent   agent.Result
}

func (d *doctorRun) ok(check, format string, args ...any) { d.report.OK(check, format, args...) }

func (d *doctorRun) problem(status doctor.Status, check, message, cause, fix string) {
	d.report.Add(doctor.Finding{Check: check, Status: status, Message: message, Cause: cause, Fix: fix})
}

func symptoms() string {
	return msg.T("doctor.symptoms_you_cannot_see_without")
}

func newDoctorCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:     "doctor",
		Short:   msg.T("doctor.checks_the_installation_and_explains"),
		Long:    fmt.Sprintf(msg.T("doctor.checks_bw_the_agent_the"), symptoms()),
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
			return d.finish()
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
		d.problem(doctor.StatusWarn, "execution-policy", msg.T("doctor.powershell_does_not_run_your"),
			msg.T("doctor.sshb_does_not_exist_because"), fmt.Sprintf(msg.T("doctor.in_powershell_s_or_run"), allowProfiles, buildinfo.Name))
	}
	d.checkSSHConfig(keys)
	d.checkProfiles()
}

// labels are the words of the text output.
func labels() doctor.Labels {
	return doctor.Labels{OK: "OK", Warn: msg.T("doctor.warn"), Error: "ERROR", Cause: msg.T("doctor.cause"), Fix: msg.T("doctor.fix")}
}

func (d *doctorRun) finish() error {
	errs := d.report.Errors()
	var err error
	if d.opts.JSON {
		err = d.report.WriteJSON(d.stdout)
	} else {
		err = d.report.WriteText(d.stdout, labels())
	}
	if err != nil {
		return err
	}
	switch {
	case d.noAgent:
		return &ui.UserError{Msg: msg.T("doctor.the_ssh_agent_is_not"), Code: ui.ExitNoAgent}
	case errs > 0:
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("doctor.d_error_s_found"), errs), Code: ui.ExitError}
	}
	return nil
}

func (d *doctorRun) checkBW() {
	out, err := d.runCommand(d.ctx, "bw", "--version")
	switch {
	case errors.Is(err, exec.ErrNotFound):
		d.problem(doctor.StatusError, "bw", msg.T("doctor.bw_is_missing"), msg.T("doctor.it_is_not_installed_or"), msg.T("doctor.install_it_from_https_bitwarden"))
		return
	case err != nil:
		d.problem(doctor.StatusError, "bw", msg.T("doctor.bw_does_not_answer"), err.Error(), msg.T("doctor.reinstall_bw"))
		return
	}
	if v := strings.TrimSpace(string(out)); bwTooOld(v) {
		d.problem(doctor.StatusWarn, "bw", fmt.Sprintf(msg.T("doctor.bw_s_is_older_than"), v, minBWVersion), msg.T("doctor.unsupported_version"), msg.T("doctor.update_bw"))
	} else {
		d.ok("bw", "bw %s", v)
	}
	out, err = d.runCommand(d.ctx, "bw", "status")
	var status struct {
		Status string `json:"status"`
	}
	switch {
	case err != nil || json.Unmarshal(out, &status) != nil:
		d.problem(doctor.StatusWarn, "session", msg.T("doctor.could_not_check_the_bw"), "", "")
	case status.Status == "unauthenticated":
		fix := "bw login"
		if server := d.cfg.Bitwarden.Server; server != "" {
			fix = "bw config server " + server + " && bw login"
		}
		d.problem(doctor.StatusWarn, "session", msg.T("doctor.bw_is_not_logged_in"), msg.T("doctor.bw_login_was_never_run"), fix)
	default:
		d.ok("session", "%s", msg.T("doctor.bw_is_logged_in"))
	}
}

func (d *doctorRun) checkWindowsService() {
	if k := d.plat.Kind(); k != platform.Windows && k != platform.WSL {
		return
	}
	out, err := d.runCommand(d.ctx, "sc.exe", "qc", "ssh-agent")
	switch text := string(out); {
	case strings.Contains(text, "DISABLED"), strings.Contains(text, "1060"):
		d.ok("windows-agent", "%s", msg.T("doctor.the_windows_ssh_agent_service_2"))
	case err != nil:
		d.problem(doctor.StatusWarn, "windows-agent", msg.T("doctor.could_not_check_the_windows"), err.Error(), "")
	default:
		d.problem(doctor.StatusError, "windows-agent", msg.T("doctor.the_windows_ssh_agent_service"),
			msg.T("doctor.it_takes_the_agent_pipe"), disableServiceHint())
	}
}

func (d *doctorRun) checkBridge() {
	fix := buildinfo.Name + " setup"
	winHome, err := d.plat.WindowsHome(d.ctx)
	if err != nil {
		d.problem(doctor.StatusError, "windows-exe", msg.T("doctor.the_windows_folder_cannot_be"), err.Error(), "")
	} else {
		s := &setupRun{app: d.app, ctx: d.ctx, plat: d.plat}
		switch got, err := s.versionOf(windowsBinary(winHome)); {
		case err != nil:
			d.problem(doctor.StatusError, "windows-exe", msg.T("doctor.the_windows_executable_is_missing"), windowsBinary(winHome), fix)
		case got != buildinfo.Version+" ("+buildinfo.Commit+")":
			d.problem(doctor.StatusWarn, "windows-exe", fmt.Sprintf(msg.T("doctor.the_windows_executable_is_of"), got), msg.T("doctor.only_the_wsl_one_was"), fmt.Sprintf(msg.T("doctor.s_windows_exe_executable_of"), fix))
		default:
			d.ok("windows-exe", "%s", msg.T("doctor.windows_executable_up_to_date"))
		}
	}
	out, _ := d.runCommand(d.ctx, "systemctl", "--user", "is-system-running")
	switch strings.TrimSpace(string(out)) {
	case "running", "degraded", "starting":
		active, _ := d.runCommand(d.ctx, "systemctl", "--user", "is-active", unitName())
		if strings.TrimSpace(string(active)) == "active" {
			d.ok("bridge", msg.T("doctor.the_bridge_is_active_s"), unitName())
			return
		}
		d.problem(doctor.StatusError, "bridge", msg.T("doctor.the_bridge_is_not_active"), msg.T("doctor.the_service_is_not_installed"),
			fmt.Sprintf(msg.T("doctor.s_details_with_journalctl_user"), fix, unitName()))
	default:
		d.problem(doctor.StatusWarn, "bridge", msg.T("doctor.systemd_is_not_active_the"), "", fmt.Sprintf(msg.T("doctor.turn_on_systemd_in_etc"), fix))
	}
}

func (d *doctorRun) checkLegacy() {
	s := &setupRun{app: d.app, ctx: d.ctx, plat: d.plat}
	unit, blocks := s.legacyFound()
	if (unit && s.unitActive(legacyUnit)) || len(blocks) > 0 {
		d.problem(doctor.StatusWarn, "legacy", msg.T("doctor.something_of_the_previous_version"), msg.T("doctor.it_uses_the_same_socket"), buildinfo.Name+" setup")
	}
}

// checkAgent returns how many keys the agent offers.
func (d *doctorRun) checkAgent() int {
	kind := d.plat.Kind()
	r := d.probeAgent(d.ctx, agent.Candidates(kind, d.plat.HomeDir(), d.cfg.Agent.Socket, d.getenv("SSH_AUTH_SOCK")))
	d.agent = r
	switch r.Status {
	case agent.HasKeys:
		d.ok("agent", msg.T("doctor.the_agent_offers_d_key"), len(r.Keys))
		if kind != platform.Windows {
			if sock := d.getenv("SSH_AUTH_SOCK"); sock != r.Address {
				d.problem(doctor.StatusWarn, "auth-sock", fmt.Sprintf(msg.T("doctor.ssh_auth_sock_is_q"), sock, r.Address),
					msg.T("doctor.this_terminal_did_not_load"), fmt.Sprintf(msg.T("doctor.open_a_new_terminal_or"), buildinfo.Name))
			}
		}
		return len(r.Keys)
	case agent.NoKeys:
		d.problem(doctor.StatusError, "agent", msg.T("doctor.the_agent_has_no_keys"), msg.T("doctor.the_vault_is_locked"), msg.T("doctor.unlock_bitwarden"))
	default:
		d.noAgent = true
		cause := msg.T("doctor.bitwarden_is_closed_or_has")
		if kind == platform.WSL {
			cause = msg.T("doctor.bitwarden_is_closed_has_the")
		}
		d.problem(doctor.StatusError, "agent", msg.T("doctor.no_agent_answers_error_connecting"), cause,
			fmt.Sprintf(msg.T("doctor.open_bitwarden_and_turn_on"), buildinfo.Name))
	}
	return 0
}

func (d *doctorRun) checkProfile() {
	home := d.plat.HomeDir()
	for _, file := range []string{".bashrc", ".zshrc"} {
		if _, ok, err := profile.Block(filepath.Join(home, file), buildinfo.Name); err == nil && ok {
			d.ok("profile", msg.T("doctor.the_profile_s_has_the"), file)
			return
		}
	}
	d.problem(doctor.StatusWarn, "profile", msg.T("doctor.the_shell_profile_is_not"),
		msg.T("doctor.without_node_options_bw_may"), buildinfo.Name+" setup")
}

func (d *doctorRun) checkSSHConfig(agentKeys int) {
	targets, err := d.hostTargets(d.ctx, d.plat, "", "both")
	if err != nil {
		d.problem(doctor.StatusError, "ssh-config", err.Error(), "", "")
		return
	}
	def := d.cfg.Keys.DefaultKey
	for _, t := range targets {
		block, ok, err := profile.Block(t.configPath(), buildinfo.Name)
		switch {
		case err != nil || !ok:
			d.problem(doctor.StatusWarn, "include", fmt.Sprintf(msg.T("doctor.s_does_not_include_the_2"), t.configPath()), msg.T("doctor.the_include_is_missing"), buildinfo.Name+" setup")
		case len(d.cfg.Profiles) > 0 && !strings.Contains(strings.Join(block, "\n"), sshconfig.ProfileIncludeTarget()):
			d.problem(doctor.StatusWarn, "include", fmt.Sprintf(msg.T("doctor.s_does_not_include_the"), t.configPath()), msg.T("doctor.the_include_predates_the_profiles"), buildinfo.Name+" setup")
		default:
			d.ok("include", msg.T("doctor.s_includes_the_managed_hosts"), t.configPath())
		}
		defPub := filepath.Join(t.sshDir, def+".pub")
		if _, err := os.Stat(defPub); err != nil {
			d.problem(doctor.StatusWarn, "default-pub", fmt.Sprintf(msg.T("doctor.s_is_missing"), defPub), msg.T("doctor.without_it_the_default_key"), buildinfo.Name+" keys pub "+def)
		} else {
			d.ok("default-pub", msg.T("doctor.the_pub_of_the_default"), t.sshDir)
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
		d.problem(doctor.StatusWarn, "private-key", fmt.Sprintf(msg.T("doctor.there_is_a_private_key"), protection, path),
			msg.T("doctor.whoever_reads_the_file_takes"),
			fmt.Sprintf(msg.T("doctor.s_keys_import_s_remove"), buildinfo.Name, path))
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
		return msg.T("doctor.without_a_passphrase"), true
	case errors.Is(err, keys.ErrPassphraseRequired):
		return msg.T("doctor.with_a_passphrase"), true
	}
	return msg.T("doctor.unreadable_format"), true
}

func (d *doctorRun) checkHosts(t sshTarget, agentKeys int) {
	hosts, err := sshconfig.List(t.hostsPath())
	if err != nil {
		d.problem(doctor.StatusError, "hosts", err.Error(), "", "")
		return
	}
	for _, h := range hosts {
		who := h.Alias + " (" + t.label + ")"
		if h.IdentityFile != "" {
			key := keyOf(h.IdentityFile)
			if _, err := os.Stat(identityPath(t.sshDir, h.IdentityFile)); err != nil {
				d.problem(doctor.StatusError, "host-pub", fmt.Sprintf(msg.T("doctor.the_host_s_uses_the"), who, key),
					msg.T("doctor.ssh_cannot_pick_it_in"), buildinfo.Name+" keys pub "+key+profileFlag(t.profile))
			}
		} else if agentKeys > maxOfferedKeys {
			d.problem(doctor.StatusWarn, "host-agent", fmt.Sprintf(msg.T("doctor.the_host_s_does_not_2"), who, agentKeys),
				msg.T("doctor.the_server_may_answer_too"), fmt.Sprintf(msg.T("doctor.s_host_add_s_key"), buildinfo.Name, h.Alias))
		}
		if h.Managed && h.IdentityFile != "" && h.PubkeyUnbound && !d.cfg.SSH.PubkeyUnbound {
			d.problem(doctor.StatusWarn, "unbound", fmt.Sprintf(msg.T("doctor.the_host_s_has_pubkeyauthentication"), who),
				msg.T("doctor.jetbrains_gateway_fails_with_too"), fmt.Sprintf(msg.T("doctor.s_s_rewrites_the_host"), rewriteHost(h), profileFlag(t.profile)))
		}
		if h.Managed && strings.HasPrefix(h.IdentityAgent, `\`) {
			d.problem(doctor.StatusError, "agent-path", fmt.Sprintf(msg.T("doctor.the_host_s_has_the"), who),
				msg.T("doctor.ssh_does_not_reach_the"), fmt.Sprintf(msg.T("doctor.s_s_rewrites_the_host"), rewriteHost(h), profileFlag(t.profile)))
		}
		if h.Managed && h.IdentityFile == "" && h.PubkeyUnbound {
			d.problem(doctor.StatusError, "agent-unbound", fmt.Sprintf(msg.T("doctor.the_host_s_is_an"), who),
				msg.T("doctor.jetbrains_gateway_fails_with_too"), fmt.Sprintf(msg.T("doctor.s_s_rewrites_the_host"), rewriteHost(h), profileFlag(t.profile)))
		}
		if h.Managed && h.IdentityFile != "" && d.cfg.SSH.PubkeyUnbound && !h.PubkeyUnbound {
			d.problem(doctor.StatusWarn, "pubkey-unbound", fmt.Sprintf(msg.T("doctor.the_host_s_does_not"), who),
				msg.T("doctor.the_agent_may_answer_agent"), fmt.Sprintf(msg.T("doctor.s_s_rewrites_the_host"), rewriteHost(h), profileFlag(t.profile)))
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
		d.problem(doctor.StatusError, "profile-session", err.Error(), "", "")
		return
	}
	acct, err := d.accountFor(l.Config)
	if err != nil {
		d.problem(doctor.StatusWarn, "profile-session", fmt.Sprintf(msg.T("doctor.could_not_check_the_session"), name), err.Error(), "")
		return
	}
	switch state, err := acct.Status(d.ctx); {
	case err != nil:
		d.problem(doctor.StatusWarn, "profile-session", fmt.Sprintf(msg.T("doctor.could_not_check_the_session"), name), err.Error(), "")
	case state == "unauthenticated":
		d.problem(doctor.StatusWarn, "profile-session", fmt.Sprintf(msg.T("doctor.the_profile_s_is_not"), name), "",
			buildinfo.Name+" profile login "+name)
	default:
		d.ok("profile-session", msg.T("doctor.the_profile_s_is_logged"), name)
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
	d.problem(doctor.StatusWarn, "profile-account",
		fmt.Sprintf(msg.T("doctor.the_agent_does_not_offer"), name, strings.Join(missing, ", ")),
		msg.T("doctor.the_bitwarden_app_only_serves"),
		fmt.Sprintf(msg.T("doctor.activate_the_account_of_the"), name))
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
