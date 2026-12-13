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

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/sshconfig"
	"github.com/letkode/bwkeyssh/internal/ui"
	"github.com/letkode/bwkeyssh/internal/vault"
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
		Short: "Agrega o actualiza un host en la configuración SSH",
		Long: "Escribe el bloque Host de <alias> y lo que falte lo pregunta. Cómo se elige la llave:\n" +
			"  --key <nombre>  usa esa llave (IdentityFile ~/.ssh/<nombre>.pub + IdentitiesOnly yes)\n" +
			"  (nada)          usa la llave por defecto (keys.default_key); da acceso a todo lo que la acepte\n" +
			"  --new-key       crea en Bitwarden una llave Ed25519 nueva con el nombre del alias y la usa\n" +
			"  --agent         sin IdentityFile, solo para clientes que no aceptan un .pub; el servidor puede rechazarlos\n" +
			"                  si el agente tiene muchas llaves. JetBrains Gateway actual funciona con --key; en Windows\n" +
			"                  escribe IdentityAgent " + windowsAgentPipe + "\n\n" +
			"En WSL escribe el config de WSL y el de Windows (--target both, o windows con --agent).\n" +
			"Volver a ejecutarlo con los mismos datos no cambia nada.",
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
	cmd.Flags().StringVar(&opts.key, "key", "", "nombre de la llave de Bitwarden que usará el host")
	cmd.Flags().BoolVar(&opts.newKey, "new-key", false, "crea una llave Ed25519 nueva para este host")
	cmd.Flags().BoolVar(&opts.agent, "agent", false, "sin IdentityFile: el cliente usa el agente (clientes que no aceptan un .pub)")
	cmd.Flags().BoolVar(&opts.multiplex, "multiplex", false, "reutiliza la conexión abierta (ControlMaster; no en Windows)")
	cmd.Flags().StringVar(&opts.target, "target", "", "dónde escribir en WSL: windows, local o both")
	cmd.Flags().String("org", "", "organización de la llave nueva (nombre o ID)")
	cmd.Flags().String("collection", "", "colección de la llave nueva (nombre o ID)")
	return cmd
}

func validAlias(alias string) error {
	if alias == "" || strings.ContainsAny(alias, " \t*?!,#") || strings.HasPrefix(alias, "-") {
		return fmt.Errorf("el alias %q no sirve: sin espacios ni comodines (* ? ! ,)", alias)
	}
	return nil
}

func parsePort(s string) (int, error) {
	if s == "" {
		return 0, nil
	}
	p, err := strconv.Atoi(s)
	if err != nil || p < 1 || p > 65535 {
		return 0, fmt.Errorf("el puerto debe estar entre 1 y 65535")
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
		if h.alias, err = prompt.Text(ui.Question{Title: "Alias del host", Flag: "el argumento [alias]", Validate: validAlias}); err != nil {
			return h, err
		}
	}
	if err := validAlias(h.alias); err != nil {
		return h, ui.UsageError("elige otro alias", "%v", err)
	}
	if h.hostName = arg(1); h.hostName == "" {
		if h.hostName, err = prompt.Text(ui.Question{Title: "Servidor (nombre o IP)", Flag: "el argumento [host]", Default: h.alias}); err != nil {
			return h, err
		}
	}
	if h.hostName == "" {
		return h, ui.UsageError("indica el servidor", "falta el servidor de %q", h.alias)
	}
	h.user = arg(2)
	if h.user == "" && prompt.Interactive() {
		if h.user, err = prompt.Text(ui.Question{Title: "Usuario (vacío = el que use ssh)"}); err != nil {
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
		return h, ui.UsageError("indica un puerto entre 1 y 65535", "%v", err)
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
		return ui.UsageError("elige una sola forma de dar la llave", "--key, --new-key y --agent no se combinan")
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
				Msg:  fmt.Sprintf("el host %q ya es del perfil %s", h.alias, owner),
				Hint: fmt.Sprintf("usa otro alias, o actualízalo con --profile %s", owner),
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
			return ui.UsageError("elige otro alias", "el alias %q no sirve como nombre de llave", h.alias)
		}
		if keyName, err = a.hostNewKey(ctx, cfg, h.alias, targets); err != nil {
			return err
		}
	case opts.key != "":
		keyName = strings.TrimSuffix(strings.TrimSpace(opts.key), ".pub")
		if !validKeyName(keyName) {
			return ui.UsageError("indica solo el nombre de la llave, sin ruta", "nombre de llave no válido: %q", opts.key)
		}
	default:
		keyName = cfg.Keys.DefaultKey
		if !validKeyName(keyName) {
			return ui.UsageError("indica --key o configura keys.default_key", "no hay una llave por defecto válida (%q)", keyName)
		}
		_, _ = fmt.Fprintf(a.stderr, "AVISO: %s es la llave por defecto: da acceso a todos los servidores que la aceptan.\n"+
			"       Para producción o clientes usa --new-key (una llave por host).\n", keyName)
	}
	if keyName != "" {
		host.IdentityFile = identityFor(otherProfile(cfg), keyName)
		host.IdentitiesOnly = true
		for _, t := range targets {
			if _, err := os.Stat(t.pubPath(keyName)); err != nil {
				_, _ = fmt.Fprintf(a.stderr, "AVISO: falta %s; sin él ssh no usará la llave. Ejecuta: %s keys pub %s%s\n",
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
				_, _ = fmt.Fprintf(a.stderr, "AVISO: ssh de Windows no admite ControlMaster; el host de %s queda sin él.\n", t.label)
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
		return &ui.UserError{Msg: fmt.Sprintf("no se pudo escribir la configuración de %d destino(s)", failed), Code: ui.ExitError}
	}
	if keyName != "" {
		a.printAuthorizeHint(h, host.IdentityFile)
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
	status := map[sshconfig.Change]string{sshconfig.Added: "AÑADIDO", sshconfig.Replaced: "ACTUALIZADO", sshconfig.Unchanged: "SIN CAMBIOS"}[change]
	_, _ = fmt.Fprintf(a.stdout, "%-12s %s (%s, %s)\n", status, t.hostsPath(), h.Alias, t.label)
	return nil
}

func (a *app) printAuthorizeHint(h hostAnswers, identity string) {
	copyID := "ssh-copy-id -i " + identity
	if h.port != 0 {
		copyID += " -p " + strconv.Itoa(h.port)
	}
	target := h.hostName
	if h.user != "" {
		target = h.user + "@" + h.hostName
	}
	_, _ = fmt.Fprintf(a.stdout, "\nSiguiente paso: autoriza la llave en el servidor, con una llave que ya tenga acceso:\n"+
		"  %s host authorize %s\no, a mano:\n  %s %s\n", buildinfo.Name, h.alias, copyID, target)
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
				return "", &ui.UserError{Msg: fmt.Sprintf("la llave %q de Bitwarden no tiene llave pública", name), Code: ui.ExitError}
			}
			publicKey = it.PublicKey
			_, _ = fmt.Fprintf(a.stderr, "AVISO: ya hay una llave %q en Bitwarden; se reutiliza en lugar de crear otra.\n", name)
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
			return "", &ui.UserError{Msg: fmt.Sprintf("no se pudo crear la llave en Bitwarden: %v", vaultUserError(err)), Code: ui.ExitError, Err: err}
		}
		publicKey = keys.AuthorizedKey(pub, name)
		_, _ = fmt.Fprintf(a.stdout, "CREADA       llave %s en Bitwarden (%s)\n", name, keys.Fingerprint(pub))
	}
	for _, t := range targets {
		if err := a.writePub(profileSSHDir(t.sshDir, t.profile), name, publicKey); err != nil {
			return "", err
		}
	}
	return name, nil
}
