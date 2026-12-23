package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

// Titles of the questions of "profile add".
func titleProfileName() string  { return msg.T("profile.profile_name_e_g_company") }
func titleServer() string       { return msg.T("profile.bitwarden_server") }
func titleServerURL() string    { return msg.T("profile.server_address_https") }
func titleOrganization() string { return msg.T("profile.organization") }
func titleCollection() string   { return msg.T("profile.collection") }

// serverOther is the choice of typing the address of a server.
const serverOther = "other"

// account is the part of bw that signs a profile in.
type account interface {
	Status(ctx context.Context) (string, error)
	SetServer(ctx context.Context, url string) error
	Login(ctx context.Context, stdin io.Reader, prompts io.Writer) error
}

func (a *app) accountFor(cfg config.Config) (account, error) {
	if a.accountFactory != nil {
		return a.accountFactory(cfg), nil
	}
	plat, err := a.platform()
	if err != nil {
		return nil, fmt.Errorf("detect platform: %w", err)
	}
	// Signing in never needs the password prompt of this program.
	bw, ok := a.newBW(cfg, plat, ui.NoInput{}).(*vault.BW)
	if !ok {
		return nil, errors.New("no bw client")
	}
	return bw, nil
}

func newProfileCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "profile",
		Short:   msg.T("profile.manages_profiles_one_bitwarden_account"),
		Long:    fmt.Sprintf(msg.T("profile.each_profile_is_a_bitwarden"), config.DefaultProfile),
		Example: fmt.Sprintf(msg.T("profile.s_profile_add_company_a_2"), name, name, name),
		Args:    noArgs,
		RunE:    func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(newProfileAddCmd(a), newProfileListCmd(a), newProfileShowCmd(a), newProfileLoginCmd(a), newProfileUseCmd(a), newProfileRmCmd(a))
	return cmd
}

// loadProfiles loads the configuration without selecting a profile, so these
// commands work even if the selected one no longer exists.
func (a *app) loadProfiles() (*config.Loaded, error) {
	path, err := a.configPath()
	if err != nil {
		return nil, err
	}
	l, err := config.Load(config.Options{Path: path, Getenv: a.getenv, Profile: config.DefaultProfile})
	if err != nil {
		return nil, configUserError(err)
	}
	return l, nil
}

// profileConfig is the configuration as seen by the named profile.
func (a *app) profileConfig(name string) (*config.Loaded, error) {
	path, err := a.configPath()
	if err != nil {
		return nil, err
	}
	l, err := config.Load(config.Options{Path: path, Getenv: a.getenv, Profile: name})
	var unknown *config.UnknownProfileError
	switch {
	case errors.As(err, &unknown):
		return nil, &ui.UserError{
			Msg:  fmt.Sprintf(msg.T("profile.there_is_no_profile_called"), name),
			Hint: fmt.Sprintf(msg.T("profile.profiles_s"), strings.Join(unknown.Known, ", ")),
			Code: ui.ExitError, Err: err,
		}
	case err != nil:
		return nil, configUserError(err)
	}
	return l, nil
}

// selectedProfile is the profile used when a command names none.
func (a *app) selectedProfile(l *config.Loaded) string {
	for _, name := range []string{a.opts.Profile, a.getenv(config.EnvProfile()), l.Config.Profile.Default} {
		if name != "" {
			return name
		}
	}
	return config.DefaultProfile
}

type profileAddOptions struct {
	server, scope, org, collection, defaultKey string
	noLogin                                    bool
}

func newProfileAddCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	var opts profileAddOptions
	cmd := &cobra.Command{
		Use:     msg.T("profile.add_name"),
		Short:   msg.T("profile.creates_a_profile_and_logs"),
		Long:    msg.T("profile.creates_the_profile_and_in"),
		Example: fmt.Sprintf(msg.T("profile.s_profile_add_company_a"), name, name),
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runProfileAdd(cmd, args, opts)
		},
	}
	cmd.Flags().StringVar(&opts.server, "server", "", msg.T("profile.bitwarden_server_empty_bitwarden_com"))
	cmd.Flags().StringVar(&opts.org, "org", "", msg.T("profile.organization_of_its_keys_name"))
	cmd.Flags().StringVar(&opts.collection, "collection", "", msg.T("profile.collection_for_the_new_keys"))
	cmd.Flags().StringVar(&opts.scope, "scope", "", msg.T("profile.personal_org_or_all_default"))
	cmd.Flags().StringVar(&opts.defaultKey, "default-key", "", msg.T("profile.default_key_of_the_profile"))
	cmd.Flags().BoolVar(&opts.noLogin, "no-login", false, msg.T("profile.does_not_log_in_now"))
	return cmd
}

func validNewProfile(name string) error {
	if !config.ValidProfileName(name) {
		return fmt.Errorf(msg.T("profile.the_name_q_is_not"), name, config.DefaultProfile)
	}
	return nil
}

func (a *app) runProfileAdd(cmd *cobra.Command, args []string, opts profileAddOptions) error {
	ctx := cmd.Context()
	l, err := a.loadProfiles()
	if err != nil {
		return err
	}
	prompt := a.askPrompter()

	var name string
	if len(args) > 0 {
		name = strings.TrimSpace(args[0])
	} else if name, err = prompt.Text(ui.Question{Title: titleProfileName(), Flag: msg.T("profile.the_name_argument"), Validate: validNewProfile}); err != nil {
		return err
	}
	if err := validNewProfile(name); err != nil {
		return ui.UsageError(msg.T("profile.for_example_company_a"), "%v", err)
	}
	if slices.Contains(l.Config.ProfileNames(), name) {
		return &ui.UserError{Msg: fmt.Sprintf(msg.T("profile.the_profile_q_already_exists"), name), Hint: fmt.Sprintf(msg.T("profile.see_the_existing_ones_with"), buildinfo.Name), Code: ui.ExitError}
	}
	if opts.scope != "" && !slices.Contains([]string{vault.ScopePersonal, vault.ScopeOrg, vault.ScopeAll}, opts.scope) {
		return ui.UsageError(msg.T("profile.use_personal_org_or_all"), msg.T("profile.invalid_scope_q"), opts.scope)
	}
	if opts.defaultKey != "" && !validKeyName(opts.defaultKey) {
		return ui.UsageError(msg.T("profile.give_only_the_name_of"), msg.T("profile.invalid_key_name_q"), opts.defaultKey)
	}

	server := opts.server
	if !cmd.Flags().Changed("server") && prompt.Interactive() {
		if server, err = askServer(prompt); err != nil {
			return err
		}
	}

	set := func(key, value string) error {
		if _, err := config.SetKey(l.Path, "profiles."+name+"."+key, value, a.now()); err != nil {
			return &ui.UserError{Msg: fmt.Sprintf(msg.T("profile.could_not_save_the_configuration"), err), Code: ui.ExitError, Err: err}
		}
		return nil
	}
	if err := set("server", server); err != nil {
		return err
	}
	if opts.defaultKey != "" {
		if err := set("default_key", opts.defaultKey); err != nil {
			return err
		}
	}
	_, _ = fmt.Fprintf(a.stdout, msg.T("profile.profile_s_created_in_s"), name, l.Path)

	org, collection := opts.org, opts.collection
	loggedIn := false
	if !opts.noLogin && prompt.Interactive() {
		if err := a.loginProfile(ctx, name); err != nil {
			return err
		}
		loggedIn = true
	}
	if loggedIn && !cmd.Flags().Changed("org") {
		if org, collection, err = a.askOrganization(ctx, name, prompt, collection); err != nil {
			return err
		}
	}

	scope := opts.scope
	if scope == "" && org != "" {
		scope = vault.ScopeAll
	}
	for _, kv := range [][2]string{{"organization", org}, {"collection", collection}, {"scope", scope}} {
		if kv[1] == "" {
			continue
		}
		if err := set(kv[0], kv[1]); err != nil {
			return err
		}
	}
	if !loggedIn {
		_, _ = fmt.Fprintf(a.stdout, msg.T("profile.login_is_still_needed_s"), buildinfo.Name, name)
	}
	_, _ = fmt.Fprintf(a.stdout, msg.T("profile.use_it_with_s_profile"), buildinfo.Name, name)
	return nil
}

func askServer(prompt ui.Prompter) (string, error) {
	choice, err := prompt.Select(ui.Question{Title: titleServer(), Flag: "--server"}, []ui.Option{
		{Label: "bitwarden.com", Value: ""},
		{Label: msg.T("profile.bitwarden_eu_europe"), Value: "https://vault.bitwarden.eu"},
		{Label: msg.T("profile.other_your_company_s_own"), Value: serverOther},
	})
	if err != nil || choice != serverOther {
		return choice, err
	}
	return prompt.Text(ui.Question{Title: titleServerURL(), Flag: "--server", Validate: func(s string) error {
		if !strings.HasPrefix(s, "https://") {
			return errors.New(msg.T("profile.must_start_with_https"))
		}
		return nil
	}})
}

// askOrganization lets the user pick the organization and collection of a
// profile from those of its account. Both may be left out.
func (a *app) askOrganization(ctx context.Context, name string, prompt ui.Prompter, collection string) (string, string, error) {
	l, err := a.profileConfig(name)
	if err != nil {
		return "", "", err
	}
	v, err := a.openVault(ctx, l.Config, syncBestEffort)
	if err != nil {
		return "", "", err
	}
	orgs, err := v.ListOrganizations(ctx)
	if err != nil {
		return "", "", vaultUserError(err)
	}
	if len(orgs) == 0 {
		return "", "", nil
	}
	org, err := pickRef(prompt, ui.Question{Title: titleOrganization(), Flag: "--org"}, msg.T("profile.none_personal_vault"), orgs)
	if err != nil || org.ID == "" {
		return "", "", err
	}
	if collection != "" {
		return org.Name, collection, nil
	}
	colls, err := v.ListCollections(ctx, org.ID)
	if err != nil {
		return "", "", vaultUserError(err)
	}
	if len(colls) == 0 {
		return org.Name, "", nil
	}
	coll, err := pickRef(prompt, ui.Question{Title: titleCollection(), Flag: "--collection"}, msg.T("profile.none_for_now"), colls)
	return org.Name, coll.Name, err
}

// pickRef asks for one of refs; with a non-empty none it can also be skipped.
func pickRef(prompt ui.Prompter, q ui.Question, none string, refs []vault.Ref) (vault.Ref, error) {
	var options []ui.Option
	if none != "" {
		options = append(options, ui.Option{Label: none, Value: ""})
	}
	for _, r := range refs {
		options = append(options, ui.Option{Label: r.Name, Value: r.ID})
	}
	id, err := prompt.Select(q, options)
	if err != nil {
		return vault.Ref{}, err
	}
	for _, r := range refs {
		if r.ID == id {
			return r, nil
		}
	}
	return vault.Ref{}, nil
}

// loginProfile points bw at the profile's server and signs in, if needed.
func (a *app) loginProfile(ctx context.Context, name string) error {
	l, err := a.profileConfig(name)
	if err != nil {
		return err
	}
	if profile := otherProfile(l.Config); profile != "" {
		plat, err := a.platform()
		if err != nil {
			return fmt.Errorf("detect platform: %w", err)
		}
		if err := os.MkdirAll(profileBWDir(plat, profile), 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
			return fmt.Errorf("create the profile's bw folder: %w", err)
		}
	}
	acct, err := a.accountFor(l.Config)
	if err != nil {
		return err
	}
	state, err := acct.Status(ctx)
	if err != nil {
		return vaultUserError(err)
	}
	if state != "unauthenticated" {
		_, _ = fmt.Fprintf(a.stdout, msg.T("profile.session_the_profile_s_is"), name)
		return nil
	}
	if server := l.Config.Bitwarden.Server; server != "" {
		if err := acct.SetServer(ctx, server); err != nil {
			return vaultUserError(err)
		}
	}
	_, _ = fmt.Fprintf(a.stderr, msg.T("profile.log_in_to_the_account"), name)
	if err := acct.Login(ctx, a.stdin, a.stderr); err != nil {
		if errors.Is(err, vault.ErrNotInstalled) {
			return vaultUserError(err)
		}
		return &ui.UserError{Msg: msg.T("profile.could_not_log_in_to"), Hint: fmt.Sprintf(msg.T("profile.repeat_it_with_s_profile"), buildinfo.Name, name), Code: ui.ExitVaultLocked, Err: err}
	}
	_, _ = fmt.Fprintf(a.stdout, msg.T("profile.session_logged_in_on_the"), name)
	return nil
}

func newProfileLoginCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     msg.T("profile.login_name"),
		Short:   msg.T("profile.logs_in_with_bw_to"),
		Example: fmt.Sprintf(msg.T("profile.s_profile_login_company_a"), buildinfo.Name),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !a.askPrompter().Interactive() {
				return ui.UsageError(msg.T("profile.run_the_command_in_a"), "%s", msg.T("profile.logging_in_needs_a_terminal"))
			}
			return a.loginProfile(cmd.Context(), args[0])
		},
	}
}

type profileRow struct {
	Name         string `json:"name"`
	Default      bool   `json:"default"`
	Server       string `json:"server,omitempty"`
	Scope        string `json:"scope"`
	Organization string `json:"organization,omitempty"`
	Collection   string `json:"collection,omitempty"`
	DefaultKey   string `json:"defaultKey"`
}

func (a *app) profileRow(name, selected string) (profileRow, error) {
	l, err := a.profileConfig(name)
	if err != nil {
		return profileRow{}, err
	}
	b := l.Config.Bitwarden
	return profileRow{Name: name, Default: name == selected, Server: b.Server, Scope: b.Scope,
		Organization: b.Organization, Collection: b.Collection, DefaultKey: l.Config.Keys.DefaultKey}, nil
}

// profileFlag is what to append to a suggested command so it acts on the
// profile; empty for the default account.
func profileFlag(name string) string {
	if name == "" || name == config.DefaultProfile {
		return ""
	}
	return " --profile " + name
}

func orDash(s, dash string) string {
	if s == "" {
		return dash
	}
	return s
}

func newProfileListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   msg.T("profile.lists_the_profiles_marks_the"),
		Example: "  " + buildinfo.Name + " profile list\n  " + buildinfo.Name + " profile list --json",
		Args:    noArgs,
		RunE: func(*cobra.Command, []string) error {
			l, err := a.loadProfiles()
			if err != nil {
				return err
			}
			selected := a.selectedProfile(l)
			var rows []profileRow
			for _, name := range l.Config.ProfileNames() {
				row, err := a.profileRow(name, selected)
				if err != nil {
					return err
				}
				rows = append(rows, row)
			}
			if a.opts.JSON {
				return writeJSON(a.stdout, rows)
			}
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			_, _ = fmt.Fprintln(tw, msg.T("profile.profile_server_organization_collection_default"))
			for _, r := range rows {
				name := r.Name
				if r.Default {
					name += " *"
				}
				_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", name, orDash(r.Server, "bitwarden.com"), orDash(r.Organization, "-"), orDash(r.Collection, "-"), r.DefaultKey)
			}
			return tw.Flush()
		},
	}
}

func newProfileShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     msg.T("profile.show_name"),
		Short:   msg.T("profile.shows_a_profile_where_it"),
		Example: fmt.Sprintf(msg.T("profile.s_profile_show_company_a"), buildinfo.Name),
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := a.profileConfig(args[0])
			if err != nil {
				return err
			}
			acct, err := a.accountFor(l.Config)
			if err != nil {
				return err
			}
			state, err := acct.Status(cmd.Context())
			if err != nil {
				state = fmt.Sprintf(msg.T("profile.unknown_s"), err.Error())
			}
			data := msg.T("profile.the_default_folder_of_bw")
			if profile := otherProfile(l.Config); profile != "" {
				plat, err := a.platform()
				if err != nil {
					return fmt.Errorf("detect platform: %w", err)
				}
				data = profileBWDir(plat, profile)
			}
			b := l.Config.Bitwarden
			tw := tabwriter.NewWriter(a.stdout, 0, 0, 2, ' ', 0)
			for _, kv := range [][2]string{
				{msg.T("profile.profile"), args[0]}, {msg.T("profile.server"), orDash(b.Server, "bitwarden.com")}, {msg.T("profile.scope"), b.Scope},
				{msg.T("profile.organization"), orDash(b.Organization, "-")}, {msg.T("profile.collection"), orDash(b.Collection, "-")},
				{msg.T("profile.prefix"), fmt.Sprintf("%q", b.ItemPrefix)}, {msg.T("profile.default_key"), l.Config.Keys.DefaultKey},
				{msg.T("profile.bw_data"), data}, {msg.T("profile.bw_session"), state},
			} {
				_, _ = fmt.Fprintf(tw, "%s\t%s\n", kv[0], kv[1])
			}
			return tw.Flush()
		},
	}
}

func newProfileUseCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     msg.T("profile.use_name"),
		Short:   msg.T("profile.changes_the_profile_used_by"),
		Example: fmt.Sprintf(msg.T("profile.s_profile_use_company_a"), buildinfo.Name, buildinfo.Name, config.DefaultProfile),
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			l, err := a.loadProfiles()
			if err != nil {
				return err
			}
			name := args[0]
			if !slices.Contains(l.Config.ProfileNames(), name) {
				_, err := a.profileConfig(name) // the error that lists them
				return err
			}
			if _, err := config.SetKey(l.Path, "profile.default", name, a.now()); err != nil {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("profile.could_not_save_the_configuration"), err), Code: ui.ExitError, Err: err}
			}
			_, _ = fmt.Fprintf(a.stdout, msg.T("profile.default_profile_s_remember_to"), name)
			return nil
		},
	}
}
