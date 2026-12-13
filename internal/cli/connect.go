package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/agent"
	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

func newConnectCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	return &cobra.Command{
		Use:   "connect [-i llave] destino [opciones de ssh...]",
		Short: "Conecta por ssh usando una llave de Bitwarden",
		Long: "Ejecuta ssh -i ~/.ssh/<llave>.pub -o IdentitiesOnly=yes con el resto de los argumentos tal cual, así ssh solo\n" +
			"ofrece esa llave del agente (evita «Too many authentication failures»). Sin -i usa la llave del host si el\n" +
			"destino es uno creado con «host add», y si no la llave por defecto (keys.default_key). -i recibe solo el nombre de la llave, sin ruta ni .pub, y puede ir en cualquier posición\n" +
			"hasta un «--». El código de salida es el de ssh.\n\n" +
			"Si el .pub no existe, créalo con: " + name + " keys pub <llave>.",
		Example: "  " + name + " connect deploy@servidor.ejemplo.com\n" +
			"  " + name + " connect -i produccion ubuntu@prod.ejemplo.com -p 2222\n" +
			"  " + name + " connect mi-servidor -L 8080:localhost:80",
		// ssh has options of its own (-p, -L, ...): they all go through.
		DisableFlagParsing: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			rest, help, err := a.takeGlobalFlags(cmd, args)
			if err != nil {
				return err
			}
			if help {
				return cmd.Help()
			}
			keyName, sshArgs, err := splitConnectArgs(rest)
			if err != nil {
				return err
			}
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			// A managed host brings its profile and, without -i, its key.
			local := sshTarget{sshDir: plat.SSHDir()}
			host, profile, found, err := findHost(local, l.Config, destination(sshArgs))
			if err != nil {
				return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
			}
			if !found {
				profile = l.Profile
			}
			local = local.inProfile(profile)
			identity := ""
			if keyName == "" && found && host.IdentityFile != "" {
				keyName, identity = keyOf(host.IdentityFile), host.IdentityFile
			}
			if keyName == "" {
				cfg := l.Config
				if profile != l.Profile {
					other, err := a.profileConfig(profile)
					if err != nil {
						return err
					}
					cfg = other.Config
				}
				keyName = cfg.Keys.DefaultKey
			}
			if !validKeyName(keyName) {
				return ui.UsageError("indica solo el nombre de la llave, sin ruta", "nombre de llave no válido: %q", keyName)
			}
			pub := local.pubPath(keyName)
			if identity != "" {
				pub = identityPath(local.sshDir, identity)
			}
			if _, err := os.Stat(pub); err != nil {
				return &ui.UserError{
					Msg:  fmt.Sprintf("falta %s", pub),
					Hint: fmt.Sprintf("créalo con: %s keys pub %s%s", buildinfo.Name, keyName, profileFlag(local.profile)),
					Code: ui.ExitError, Err: err,
				}
			}
			a.warnIfNotOffered(cmd.Context(), l.Config, plat, pub, keyName, profile)
			code, err := a.runSSH(cmd.Context(), append([]string{"-i", pub, "-o", "IdentitiesOnly=yes"}, sshArgs...))
			switch {
			case errors.Is(err, errSSHNotFound):
				return &ui.UserError{Msg: "no se encontró el cliente ssh", Hint: "instala OpenSSH y comprueba que esté en el PATH", Code: ui.ExitError, Err: err}
			case err != nil:
				return &ui.UserError{Msg: "no se pudo ejecutar ssh", Code: ui.ExitError, Err: err}
			case code != 0:
				return &ui.SilentExit{Code: code}
			}
			return nil
		},
	}
}

// warnIfNotOffered says which account to activate when the agent does not
// hold the key: the Bitwarden app serves only the active one. It only warns,
// because ssh may still get in (an open connection, another method).
func (a *app) warnIfNotOffered(ctx context.Context, cfg config.Config, plat platform.Platform, pub, keyName, profile string) {
	if len(cfg.Profiles) == 0 {
		return // one account: there is nothing to switch
	}
	r := a.probeAgent(ctx, agent.Candidates(plat.Kind(), plat.HomeDir(), cfg.Agent.Socket, a.getenv("SSH_AUTH_SOCK")))
	if r.Status == agent.NoAgent || agentOffers(r, pub) {
		return
	}
	_, _ = fmt.Fprintf(a.stderr, "AVISO: el agente no ofrece la llave %s. Es del perfil %s: activa y desbloquea esa cuenta\n"+
		"       en la app de Bitwarden (la app solo sirve las llaves de la cuenta activa).\n", keyName, profile)
}

// sshValueOptions are the ssh options that take a value.
const sshValueOptions = "BbcDEeFIiJLlmOoPpQRSWw"

// destination is the first argument that is neither an ssh option nor the
// value of one, without its "user@" part; "" if there is none.
func destination(args []string) string {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			if i+1 >= len(args) {
				return ""
			}
			arg = args[i+1]
		} else if len(arg) > 1 && arg[0] == '-' {
			// In a cluster such as -vp, only an option that ends it takes the
			// next argument; -p2222 carries its own value.
			if at := strings.IndexAny(arg[1:], sshValueOptions); at >= 0 && at == len(arg)-2 {
				i++
			}
			continue
		}
		return arg[strings.LastIndex(arg, "@")+1:]
	}
	return ""
}

// takeGlobalFlags applies the long global options (--no-input, --config, ...)
// that come first, since flag parsing is off for this command, and returns the
// rest. Short ones are not touched: -v and the like belong to ssh. help
// reports -h/--help before the destination.
func (a *app) takeGlobalFlags(cmd *cobra.Command, args []string) (rest []string, help bool, err error) {
	global := cmd.Root().PersistentFlags()
	i := 0
	for i < len(args) && strings.HasPrefix(args[i], "--") && args[i] != "--" {
		arg := args[i]
		name, _, hasValue := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		if name == "help" {
			return nil, true, nil
		}
		flag := global.Lookup(name)
		if flag == nil {
			break // an ssh option: from here on it is all ssh's
		}
		n := 1
		if flag.Value.Type() != "bool" && !hasValue {
			n = 2
		}
		if i+n > len(args) {
			return nil, false, ui.UsageError(helpHint(cmd), "la opción %s necesita un valor", arg)
		}
		if err := global.Parse(args[i : i+n]); err != nil {
			return nil, false, ui.UsageError(helpHint(cmd), "opción inválida: %v", err)
		}
		i += n
	}
	if i < len(args) && args[i] == "-h" {
		return nil, true, nil
	}
	return args[i:], false, nil
}

// splitConnectArgs takes -i <llave> out of args (anywhere before "--") and
// returns the key name and what is left for ssh.
func splitConnectArgs(args []string) (keyName string, sshArgs []string, err error) {
	for i := 0; i < len(args); i++ {
		if args[i] == "--" {
			sshArgs = append(sshArgs, args[i:]...)
			break
		}
		if args[i] != "-i" {
			sshArgs = append(sshArgs, args[i])
			continue
		}
		if i+1 >= len(args) {
			return "", nil, ui.UsageError("indica el nombre de la llave: -i mi-llave", "-i necesita el nombre de una llave")
		}
		i++
		keyName = strings.TrimSuffix(args[i], ".pub")
		if !validKeyName(keyName) {
			return "", nil, ui.UsageError("-i recibe solo el nombre de la llave (sin ruta ni .pub)", "nombre de llave no válido: %q", args[i])
		}
	}
	if len(sshArgs) == 0 {
		return "", nil, ui.UsageError("ejemplo: "+buildinfo.Name+" connect usuario@servidor", "falta el destino")
	}
	return keyName, sshArgs, nil
}
