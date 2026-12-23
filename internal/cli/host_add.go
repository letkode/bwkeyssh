package cli

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/sshconfig"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

// windowsAgentPipe is the agent pipe as written in ssh_config. It takes
// forward slashes: ssh reads "\\" in a config value as a single backslash,
// which turns \\.\pipe\... into a path that does not exist.
const windowsAgentPipe = "//./pipe/openssh-ssh-agent"

type hostAddOptions struct {
	key       string
	newKey    bool
	agent     bool
	multiplex bool
	target    string
}

func newHostAddCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts hostAddOptions
	cmd := &cobra.Command{
		Use:   "add [alias] [host] [usuario] [puerto]",
		Short: msg.T("host_add.adds_or_updates_a_host"),
		Long:  fmt.Sprintf(msg.T("host_add.writes_the_host_block_of"), windowsAgentPipe),
		Example: "  " + name + " host add mi-servidor servidor.ejemplo.com deploy 2222 --key mi-servidor\n" +
			"  " + name + " host add produccion prod.ejemplo.com ubuntu --new-key\n" +
			"  " + name + " host add mi-servidor-gw servidor.ejemplo.com deploy --agent",
		Args: cobra.MaximumNArgs(4),
		RunE: func(cmd *cobra.Command, args []string) error {
			overrides := overridesFrom(cmd, map[string]string{"org": "bitwarden.organization", "collection": "bitwarden.collection"})
			if cmd.Flags().Changed("org") {
				overrides = append(overrides, config.Override{Key: "bitwarden.scope", Value: "all", Flag: "--org"})
			}
			l, err := a.loadConfig(overrides)
			if err != nil {
				return err
			}
			return a.runHostAdd(cmd.Context(), l.Config, args, opts)
		},
	}
	cmd.Flags().StringVar(&opts.key, "key", "", msg.T("host_add.name_of_the_bitwarden_key"))
	cmd.Flags().BoolVar(&opts.newKey, "new-key", false, msg.T("host_add.creates_a_new_ed25519_key"))
	cmd.Flags().BoolVar(&opts.agent, "agent", false, msg.T("host_add.no_identityfile_the_client_uses"))
	cmd.Flags().BoolVar(&opts.multiplex, "multiplex", false, msg.T("host_add.reuses_the_open_connection_controlmaster"))
	cmd.Flags().StringVar(&opts.target, "target", "", msg.T("host_add.where_to_write_on_wsl"))
	cmd.Flags().String("org", "", msg.T("host_add.organization_of_the_new_key"))
	cmd.Flags().String("collection", "", msg.T("host_add.collection_of_the_new_key"))
	return cmd
}

func validAlias(alias string) error {
	if alias == "" || strings.ContainsAny(alias, " \t*?!,#") || strings.HasPrefix(alias, "-") {
		return fmt.Errorf(msg.T("host_add.the_alias_q_is_not"), alias)
	}
	return nil
}

func parsePort(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("%s", msg.T("host_add.the_port_must_be_between"))
	}
	if p == 22 {
		return 0, nil // ssh's default: nothing to write
	}
	return p, nil
}

// hostAnswers are the values of the host, from arguments or asked.
type hostAnswers struct {
	alias, hostName, user string
	port                  int
}

func (a *app) askHost(args []string) (hostAnswers, error) {
	prompt := a.askPrompter()
	arg := func(i int) string {
		if i < len(args) {
			return strings.TrimSpace(args[i])
		}
		return ""
	}
	var h hostAnswers
	var err error

	h.alias = arg(0)
	if h.alias == "" {
		if h.alias, err = prompt.Text(ui.Question{Title: msg.T("host_add.host_alias"), Flag: msg.T("host_add.the_alias_argument"), Validate: validAlias}); err != nil {
			return h, err
		}
	}
	if err := validAlias(h.alias); err != nil {
		return h, ui.UsageError(msg.T("host_add.pick_another_alias"), "%v", err)
	}
	if h.hostName = arg(1); h.hostName == "" {
		if h.hostName, err = prompt.Text(ui.Question{Title: msg.T("host_add.server_name_or_ip"), Flag: msg.T("host_add.the_host_argument"), Default: h.alias}); err != nil {
			return h, err
		}
	}
	if h.hostName == "" {
		return h, ui.UsageError(msg.T("host_add.give_the_server"), msg.T("host_add.the_server_of_q_is"), h.alias)
	}
	h.user = arg(2)
	if h.user == "" && prompt.Interactive() {
		if h.user, err = prompt.Text(ui.Question{Title: msg.T("host_add.user_empty_the_one_ssh")}); err != nil {
			return h, err
		}
	}
	portText := arg(3)
	if portText == "" && prompt.Interactive() {
		if portText, err = prompt.Text(ui.Question{Title: "Puerto", Default: "22", Validate: func(s string) error { _, err := parsePort(s); return err }}); err != nil {
			return h, err
		}
	}
	if h.port, err = parsePort(portText); err != nil {
		return h, ui.UsageError(msg.T("host_add.give_a_port_between_1"), "%v", err)
	}
	return h, nil
}

func (a *app) runHostAdd(ctx context.Context, cfg config.Config, args []string, opts hostAddOptions) error {
	var modes int
	for _, set := range []bool{opts.key != "", opts.newKey, opts.agent} {
		if set {
			modes++
		}
	}
	if modes > 1 {
		return ui.UsageError(msg.T("host_add.choose_only_one_way_of"), "%s", msg.T("host_add.key_new_key_and_agent"))
	}
	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	h, err := a.askHost(args)
	if err != nil {
		return err
	}
	def := "both"
	if opts.agent {
		def = "windows"
	}
	targets, err := a.hostTargets(ctx, plat, opts.target, def)
	if err != nil {
		return err
	}

	for i := range targets {
		targets[i] = targets[i].inProfile(cfg.ActiveProfile)
		// ssh stops at the first Host that matches, so an alias belongs to
		// one profile only.
		_, owner, found, err := findHost(targets[i], cfg, h.alias)
		if err != nil {
			return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
		}
		if found && targets[i].inProfile(owner).profile != targets[i].profile {
			return &ui.UserError{
				Msg:  fmt.Sprintf(msg.T("host_add.the_host_q_already_belongs"), h.alias, owner),
				Hint: fmt.Sprintf(msg.T("host_add.use_another_alias_or_update"), owner),
				Code: ui.ExitError,
			}
		}
	}

	// Agent hosts are for clients such as JetBrains Gateway, which fails with
	// "Too many authentication failures" when PubkeyAuthentication is unbound.
	host := sshconfig.Host{Alias: h.alias, HostName: h.hostName, User: h.user, Port: h.port, PubkeyUnbound: cfg.SSH.PubkeyUnbound && !opts.agent}
	keyName := ""
	switch {
	case opts.agent:
		// No IdentityFile: the client picks from the agent.
	case opts.newKey:
		if !validKeyName(h.alias) {
			return ui.UsageError(msg.T("host_add.pick_another_alias"), msg.T("host_add.the_alias_q_cannot_be"), h.alias)
		}
		if keyName, err = a.hostNewKey(ctx, cfg, h.alias, targets); err != nil {
			return err
		}
	case opts.key != "":
		keyName = strings.TrimSuffix(strings.TrimSpace(opts.key), ".pub")
		if !validKeyName(keyName) {
			return ui.UsageError(msg.T("host_add.give_only_the_name_of"), msg.T("host_add.invalid_key_name_q"), opts.key)
		}
	default:
		keyName = cfg.Keys.DefaultKey
		if !validKeyName(keyName) {
			return ui.UsageError(msg.T("host_add.give_key_or_set_keys"), msg.T("host_add.there_is_no_valid_default"), keyName)
		}
		_, _ = fmt.Fprintf(a.stderr, msg.T("host_add.warning_s_is_the_default"), keyName)
	}
	if keyName != "" {
		host.IdentityFile = identityFor(otherProfile(cfg), keyName)
		host.IdentitiesOnly = true
		for _, t := range targets {
			if _, err := os.Stat(t.pubPath(keyName)); err != nil {
				_, _ = fmt.Fprintf(a.stderr, msg.T("host_add.warning_s_is_missing_without"),
					t.pubPath(keyName), buildinfo.Name, keyName, profileFlag(t.profile))
			}
		}
	}

	var failed int
	for _, t := range targets {
		th := host
		if opts.agent && t.windows {
			th.IdentityAgent = windowsAgentPipe
		}
		if opts.multiplex {
			if t.windows {
				_, _ = fmt.Fprintf(a.stderr, msg.T("host_add.warning_windows_ssh_does_not"), t.label)
			} else {
				th.Extra = []string{"ControlMaster auto", "ControlPath ~/.ssh/" + buildinfo.Name + "/cm-%C", "ControlPersist 10m"}
			}
		}
		if err := a.writeHost(cfg, t, th); err != nil {
			_, _ = fmt.Fprintf(a.stderr, "ERROR: %s: %v\n", t.label, err)
			failed++
		}
	}
	if failed > 0 {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("host_add.could_not_write_the_configuration"), failed), Code: ui.ExitError}
	}
	if keyName != "" {
		a.printAuthorizeHint(plat.Kind() == platform.Windows, h, host.IdentityFile)
	}
	return nil
}

// writeHost makes sure the config includes the hosts file and the block is
// in it.
func (a *app) writeHost(cfg config.Config, t sshTarget, h sshconfig.Host) error {
	ed := t.editor(a)
	change, err := ed.EnsureInclude(t.configPath(), includeTargets(cfg)...)
	if err != nil {
		return err
	}
	if change != sshconfig.Unchanged {
		_, _ = fmt.Fprintf(a.stdout, "INCLUDE      %s\n", t.configPath())
	}
	change, err = ed.Upsert(t.hostsPath(), h)
	if err != nil {
		return err
	}
	status := map[sshconfig.Change]string{sshconfig.Added: msg.T("host_add.added"), sshconfig.Replaced: "ACTUALIZADO", sshconfig.Unchanged: msg.T("host_add.no_changes")}[change]
	_, _ = fmt.Fprintf(a.stdout, "%-12s %s (%s, %s)\n", status, t.hostsPath(), h.Alias, t.label)
	return nil
}

func (a *app) printAuthorizeHint(windows bool, h hostAnswers, identity string) {
	_, _ = fmt.Fprintf(a.stdout, msg.T("host_add.next_step_authorize_the_key"), buildinfo.Name, h.alias,
		manualAuthorize(windows, identity, h.hostName, h.alias, h.user, h.port))
}

// hostNewKey creates the Ed25519 key of a host in Bitwarden and writes its
// .pub next to the configs. If an item with that name is already there (an
// earlier run that stopped halfway) it is reused, so the command can be
// repeated.
func (a *app) hostNewKey(ctx context.Context, cfg config.Config, name string, targets []sshTarget) (string, error) {
	v, err := a.openVault(ctx, cfg, syncRequired)
	if err != nil {
		return "", err
	}
	items, err := v.ListSSHKeys(ctx, vault.Scope{Kind: vault.ScopeAll})
	if err != nil {
		return "", vaultUserError(err)
	}
	var publicKey string
	for _, it := range items {
		if strings.EqualFold(vault.DisplayName(it.Name, cfg.Bitwarden.ItemPrefix), name) {
			if strings.TrimSpace(it.PublicKey) == "" {
				return "", &ui.UserError{Msg: fmt.Sprintf(msg.T("host_add.the_bitwarden_key_q_has"), name), Code: ui.ExitError}
			}
			publicKey = it.PublicKey
			_, _ = fmt.Fprintf(a.stderr, msg.T("host_add.warning_there_is_already_a"), name)
			break
		}
	}
	if publicKey == "" {
		target, err := a.importTarget(ctx, v, cfg)
		if err != nil {
			return "", err
		}
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return "", fmt.Errorf("generate key: %w", err)
		}
		defer clear(priv)
		pub, err := keys.PublicKey(priv)
		if err != nil {
			return "", err
		}
		private, err := keys.Marshal(priv, keys.OpenSSH, keys.Options{Comment: name})
		if err != nil {
			return "", err
		}
		defer clear(private)
		if _, err := v.CreateSSHKey(ctx, a.newItem(cfg, target, name, "Generada", private, pub, keys.Fingerprint(pub))); err != nil {
			return "", &ui.UserError{Msg: fmt.Sprintf(msg.T("host_add.could_not_create_the_key"), vaultUserError(err)), Code: ui.ExitError, Err: err}
		}
		publicKey = keys.AuthorizedKey(pub, name)
		_, _ = fmt.Fprintf(a.stdout, msg.T("host_add.created_key_s_in_bitwarden"), name, keys.Fingerprint(pub))
	}
	for _, t := range targets {
		if err := a.writePub(profileSSHDir(t.sshDir, t.profile), name, publicKey); err != nil {
			return "", err
		}
	}
	return name, nil
}
