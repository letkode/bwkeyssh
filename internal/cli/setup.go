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
	"go.letkode.cl/bwkeyssh/internal/agent"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/profile"
	"go.letkode.cl/bwkeyssh/internal/sshconfig"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/update"
	"go.letkode.cl/cli-kit/i18n"
	kit "go.letkode.cl/cli-kit/update"
)

// localBinPath adds ~/.local/bin to the PATH only when it is not there.
const localBinPath = `case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac`

const nodeOptionsExport = `export NODE_OPTIONS="--dns-result-order=ipv4first --no-network-family-autoselection"`

// disableServiceHint is the PowerShell that frees the agent pipe for Bitwarden.
func disableServiceHint() string {
	return msg.T("setup.in_powershell_as_administrator_stop")
}

// minBWVersion is the oldest bw supported.
const minBWVersion = "2025.1.2"

func bwTooOld(version string) bool { return kit.Newer(minBWVersion, version) }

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
func (s *setupRun) warn(format string, args ...any) { s.report(msg.T("setup.warn"), format, args...) }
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
		Use:     "setup",
		Short:   msg.T("setup.gets_the_machine_ready_to"),
		Long:    msg.T("setup.checks_bw_and_the_agent"),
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
			if err := s.chooseLanguage(); err != nil {
				return err
			}
			s.run()
			if s.errors > 0 {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("setup.the_setup_is_incomplete_d"), s.errors), Code: ui.ExitError}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&opts.replaceLegacy, "replace-legacy", false, msg.T("setup.replaces_the_previous_version_service"))
	cmd.Flags().BoolVar(&opts.installMissing, "install-missing", false, msg.T("setup.installs_or_turns_on_whatever"))
	cmd.Flags().StringVar(&opts.windowsExe, "windows-exe", "", msg.T("setup.wsl_windows_executable_to_install"))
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

// chooseLanguage asks for the language the first time, if there is a terminal and nothing already says it.
//
// An error means the question was cancelled (Ctrl+C): setup stops, as it does at any other question.
func (s *setupRun) chooseLanguage() error {
	if s.getenv(buildinfo.EnvPrefix()+"LANG") != "" || s.cfg.UI.Language != "" {
		return nil
	}
	prompt := s.askPrompter()
	if !prompt.Interactive() {
		return nil
	}
	choice, err := prompt.Select(ui.Question{Title: "Language / Idioma", Flag: "config set ui.language"},
		[]ui.Option{{Label: "English", Value: "en"}, {Label: "Español", Value: "es"}})
	if err != nil {
		return err
	}
	lang, ok := i18n.Parse(choice)
	path, err := s.configPath()
	if !ok || err != nil {
		return nil
	}
	if _, err := config.SetKey(path, "ui.language", string(lang), s.now()); err != nil {
		s.warn(msg.T("config.could_not_save_the_configuration"), err)
		return nil
	}
	msg.Init(lang)
	s.ok(msg.T("setup.language_saved"), lang, path)
	return nil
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
			s.warn(msg.T("setup.bw_is_at_s_which"), dest)
		case s.consent(fmt.Sprintf(msg.T("setup.bw_the_bitwarden_cli_is"), dest)):
			client := update.BWClient{Repo: update.BitwardenRepo}
			if s.bwReleases != nil {
				client = s.bwReleases()
			}
			_, _ = fmt.Fprintln(s.stderr, msg.T("setup.downloading_bw"))
			version, err := client.FetchBW(s.ctx, goosOf(s.plat.Kind()), runtime.GOARCH, dest)
			if err != nil {
				s.fail(msg.T("setup.could_not_install_bw_v"), err)
				return
			}
			s.ok(msg.T("setup.bw_s_downloaded_from_bitwarden"), version, dest)
		default:
			s.fail("%s", msg.T("setup.bw_was_not_found_run"))
			return
		}
		s.bw = dest
		s.localBin = s.plat.Kind() != platform.Windows
		out, err = s.runCommand(s.ctx, s.bw, "--version")
	}
	switch version := strings.TrimSpace(string(out)); {
	case err != nil:
		s.fail(msg.T("setup.bw_does_not_answer_v"), err)
	case bwTooOld(version):
		s.warn(msg.T("setup.bw_s_is_older_than"), version, minBWVersion)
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
		s.ok("%s", msg.T("setup.the_windows_ssh_agent_service_3"))
	case strings.Contains(text, "1060"):
		s.ok("%s", msg.T("setup.windows_does_not_have_the"))
	case err != nil:
		s.warn(msg.T("setup.could_not_check_the_windows"), err)
	default:
		if s.disableWindowsAgentService() {
			s.ok("%s", msg.T("setup.windows_ssh_agent_service_stopped"))
			return true
		}
		s.fail(msg.T("setup.the_windows_ssh_agent_service_2"), disableServiceHint())
		return false
	}
	return true
}

// disableWindowsAgentService stops the service through an elevated
// PowerShell: Windows shows its own permission prompt.
func (s *setupRun) disableWindowsAgentService() bool {
	// Without a terminal nobody is there to answer the Windows prompt.
	if !s.askPrompter().Interactive() ||
		!s.consent(msg.T("setup.the_windows_ssh_agent_service")) {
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
			s.ok(msg.T("setup.s_already_includes_the_managed"), t.configPath())
		default:
			s.ok(msg.T("setup.s_includes_the_managed_hosts"), t.configPath())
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
		s.warn("%s", msg.T("setup.the_bitwarden_agent_was_not"))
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
		s.warn(msg.T("setup.the_shell_s_is_not"), shell, strings.Join(full, "\n       "))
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
		s.ok(msg.T("setup.profile_updated_s_open_a"), path)
	default:
		s.ok(msg.T("setup.profile_unchanged_s"), path)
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
		s.warn(msg.T("setup.the_powershell_profile_was_not"), body[0])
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
		if s.consent(msg.T("setup.powershell_does_not_run_your_2")) {
			_, err := s.runCommand(s.ctx, "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", allowProfiles+" -Force")
			if err == nil && s.executionPolicy(s.ctx) != "Restricted" {
				s.ok("%s", msg.T("setup.powershell_policy_of_your_user"))
				return
			}
		}
		s.warn(msg.T("setup.powershell_does_not_run_your"), allowProfiles)
	case "AllSigned":
		s.warn(msg.T("setup.the_powershell_allsigned_policy_requires"), buildinfo.Name)
	}
}

func (s *setupRun) verifyAgent(bridge bridgeMode) {
	addresses := agent.Candidates(s.plat.Kind(), s.plat.HomeDir(), s.cfg.Agent.Socket, s.getenv("SSH_AUTH_SOCK"))
	if bridge == bridgeFromProfile {
		s.warn("%s", msg.T("setup.the_bridge_starts_when_a"))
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
		s.ok(msg.T("setup.the_agent_offers_d_key"), len(r.Keys))
	case agent.NoKeys:
		s.warn("%s", msg.T("setup.the_agent_answers_with_no"))
	default:
		s.fail("%s", msg.T("setup.no_agent_answers_open_bitwarden"))
		if s.app.opts.Verbose {
			_, _ = fmt.Fprintf(s.stderr, msg.T("setup.detail_v"), r.Err)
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
		s.warn("%s", msg.T("setup.could_not_check_the_bw"))
		return
	}
	if status.Status == "unauthenticated" {
		hint := "bw login"
		if server := s.cfg.Bitwarden.Server; server != "" {
			hint = "bw config server " + server + " && bw login"
		}
		s.warn(msg.T("setup.bw_is_not_logged_in"), hint)
		return
	}
	s.ok("%s", msg.T("setup.bw_is_logged_in"))
}
