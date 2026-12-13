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

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
)

// Titles of the questions of "profile add".
const (
	titleProfileName  = "Nombre del perfil (p. ej. empresa-a)"
	titleServer       = "Servidor de Bitwarden"
	titleServerURL    = "Dirección del servidor (https://…)"
	titleOrganization = "Organización"
	titleCollection   = "Colección"
)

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
		Use:   "profile",
		Short: "Administra los perfiles: una cuenta de Bitwarden cada uno",
		Long: "Cada perfil es una cuenta de Bitwarden con su servidor, organización, colección, llave por defecto y hosts.\n" +
			"La cuenta que ya usabas es el perfil " + config.DefaultProfile + ". El agente SSH de la app de Bitwarden ofrece\n" +
			"solo las llaves de la cuenta activa: para conectar con un perfil, activa su cuenta en la app.",
		Example: "  " + name + " profile add empresa-a\n  " + name + " profile list\n  " + name + " --profile empresa-a keys list",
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
			Msg:  fmt.Sprintf("no hay un perfil llamado %q", name),
			Hint: "perfiles: " + strings.Join(unknown.Known, ", "),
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
		Use:   "add [nombre]",
		Short: "Crea un perfil e inicia sesión en su cuenta",
		Long: "Crea el perfil y, en una terminal, inicia sesión con bw y deja elegir de una lista la organización y la\n" +
			"colección (ambas opcionales). Sin terminal usa las opciones que le des.",
		Example: "  " + name + " profile add empresa-a\n" +
			"  " + name + " profile add empresa-b --server https://vault.empresa-b.example --org \"Empresa B\" --collection Servidores --no-login",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.runProfileAdd(cmd, args, opts)
		},
	}
	cmd.Flags().StringVar(&opts.server, "server", "", "servidor de Bitwarden (vacío = bitwarden.com)")
	cmd.Flags().StringVar(&opts.org, "org", "", "organización de sus llaves (nombre o ID)")
	cmd.Flags().StringVar(&opts.collection, "collection", "", "colección para las llaves nuevas (nombre o ID)")
	cmd.Flags().StringVar(&opts.scope, "scope", "", "personal, org o all (por defecto: all si hay organización)")
	cmd.Flags().StringVar(&opts.defaultKey, "default-key", "", "llave por defecto del perfil")
	cmd.Flags().BoolVar(&opts.noLogin, "no-login", false, "no inicia sesión ahora")
	return cmd
}

func validNewProfile(name string) error {
	if !config.ValidProfileName(name) {
		return fmt.Errorf("el nombre %q no sirve: minúsculas, números y guiones, y distinto de %s", name, config.DefaultProfile)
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
	} else if name, err = prompt.Text(ui.Question{Title: titleProfileName, Flag: "el argumento [nombre]", Validate: validNewProfile}); err != nil {
		return err
	}
	if err := validNewProfile(name); err != nil {
		return ui.UsageError("por ejemplo: empresa-a", "%v", err)
	}
	if slices.Contains(l.Config.ProfileNames(), name) {
		return &ui.UserError{Msg: fmt.Sprintf("el perfil %q ya existe", name), Hint: "mira los que hay con: " + buildinfo.Name + " profile list", Code: ui.ExitError}
	}
	if opts.scope != "" && !slices.Contains([]string{vault.ScopePersonal, vault.ScopeOrg, vault.ScopeAll}, opts.scope) {
		return ui.UsageError("usa personal, org o all", "--scope no válido: %q", opts.scope)
	}
	if opts.defaultKey != "" && !validKeyName(opts.defaultKey) {
		return ui.UsageError("indica solo el nombre de la llave, sin ruta", "nombre de llave no válido: %q", opts.defaultKey)
	}

	server := opts.server
	if !cmd.Flags().Changed("server") && prompt.Interactive() {
		if server, err = askServer(prompt); err != nil {
			return err
		}
	}

	set := func(key, value string) error {
		if _, err := config.SetKey(l.Path, "profiles."+name+"."+key, value, a.now()); err != nil {
			return &ui.UserError{Msg: fmt.Sprintf("no se pudo guardar la configuración: %v", err), Code: ui.ExitError, Err: err}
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
	_, _ = fmt.Fprintf(a.stdout, "PERFIL       %s creado en %s\n", name, l.Path)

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
		_, _ = fmt.Fprintf(a.stdout, "Falta iniciar sesión: %s profile login %s\n", buildinfo.Name, name)
	}
	_, _ = fmt.Fprintf(a.stdout, "Úsalo con: %s --profile %s keys list\n", buildinfo.Name, name)
	return nil
}

func askServer(prompt ui.Prompter) (string, error) {
	choice, err := prompt.Select(ui.Question{Title: titleServer, Flag: "--server"}, []ui.Option{
		{Label: "bitwarden.com", Value: ""},
		{Label: "bitwarden.eu (Europa)", Value: "https://vault.bitwarden.eu"},
		{Label: "Otro (servidor propio de la empresa)", Value: serverOther},
	})
	if err != nil || choice != serverOther {
		return choice, err
	}
	return prompt.Text(ui.Question{Title: titleServerURL, Flag: "--server", Validate: func(s string) error {
		if !strings.HasPrefix(s, "https://") {
			return errors.New("debe empezar por https://")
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
	org, err := pickRef(prompt, ui.Question{Title: titleOrganization, Flag: "--org"}, "Ninguna (bóveda personal)", orgs)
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
	coll, err := pickRef(prompt, ui.Question{Title: titleCollection, Flag: "--collection"}, "Ninguna por ahora", colls)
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
		_, _ = fmt.Fprintf(a.stdout, "SESIÓN       el perfil %s ya tiene la sesión iniciada\n", name)
		return nil
	}
	if server := l.Config.Bitwarden.Server; server != "" {
		if err := acct.SetServer(ctx, server); err != nil {
			return vaultUserError(err)
		}
	}
	_, _ = fmt.Fprintf(a.stderr, "Inicia sesión en la cuenta del perfil %s:\n", name)
	if err := acct.Login(ctx, a.stdin, a.stderr); err != nil {
		if errors.Is(err, vault.ErrNotInstalled) {
			return vaultUserError(err)
		}
		return &ui.UserError{Msg: "no se pudo iniciar sesión en Bitwarden", Hint: fmt.Sprintf("repítelo con: %s profile login %s", buildinfo.Name, name), Code: ui.ExitVaultLocked, Err: err}
	}
	_, _ = fmt.Fprintf(a.stdout, "SESIÓN       iniciada en el perfil %s\n", name)
	return nil
}

func newProfileLoginCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "login <nombre>",
		Short:   "Inicia sesión con bw en la cuenta de un perfil",
		Example: "  " + buildinfo.Name + " profile login empresa-a",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !a.askPrompter().Interactive() {
				return ui.UsageError("ejecuta el comando en una terminal", "iniciar sesión necesita una terminal: bw pide la contraseña")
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
		Short:   "Lista los perfiles; * marca el que se usa por defecto",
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
			_, _ = fmt.Fprintln(tw, "PERFIL\tSERVIDOR\tORGANIZACIÓN\tCOLECCIÓN\tLLAVE POR DEFECTO")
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
		Use:     "show <nombre>",
		Short:   "Muestra un perfil, dónde guarda sus datos y si tiene la sesión iniciada",
		Example: "  " + buildinfo.Name + " profile show empresa-a",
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
				state = "desconocido (" + err.Error() + ")"
			}
			data := "la carpeta por defecto de bw"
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
				{"Perfil", args[0]}, {"Servidor", orDash(b.Server, "bitwarden.com")}, {"Alcance", b.Scope},
				{"Organización", orDash(b.Organization, "-")}, {"Colección", orDash(b.Collection, "-")},
				{"Prefijo", fmt.Sprintf("%q", b.ItemPrefix)}, {"Llave por defecto", l.Config.Keys.DefaultKey},
				{"Datos de bw", data}, {"Sesión de bw", state},
			} {
				_, _ = fmt.Fprintf(tw, "%s\t%s\n", kv[0], kv[1])
			}
			return tw.Flush()
		},
	}
}

func newProfileUseCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "use <nombre>",
		Short:   "Cambia el perfil que se usa por defecto (profile.default)",
		Example: "  " + buildinfo.Name + " profile use empresa-a\n  " + buildinfo.Name + " profile use " + config.DefaultProfile,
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
				return &ui.UserError{Msg: fmt.Sprintf("no se pudo guardar la configuración: %v", err), Code: ui.ExitError, Err: err}
			}
			_, _ = fmt.Fprintf(a.stdout, "Perfil por defecto: %s. Recuerda activar su cuenta en la app de Bitwarden para conectar.\n", name)
			return nil
		},
	}
}
