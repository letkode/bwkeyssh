package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/crypto/ssh"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
	"github.com/letkode/bwkeyssh/internal/config"
	"github.com/letkode/bwkeyssh/internal/keys"
	"github.com/letkode/bwkeyssh/internal/platform"
	"github.com/letkode/bwkeyssh/internal/ui"
)

const (
	markAdded  = "BWK_AUTHORIZED"
	markExists = "BWK_ALREADY"
)

var unsafeComment = regexp.MustCompile(`[^A-Za-z0-9._@+-]`)

func newHostAuthorizeCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:   "authorize <alias>",
		Short: "Autoriza en el servidor la llave de un host (como ssh-copy-id)",
		Long: "Conecta al servidor del host con una llave que ya tenga acceso (--with, de cualquier perfil; por defecto\n" +
			"keys.default_key; si no hay ninguna, ssh pregunta la contraseña) y agrega la llave pública del host a ~/.ssh/authorized_keys si no está,\n" +
			"con los permisos correctos. Repetirlo no duplica la línea. Si no puede, muestra cómo hacerlo a mano.",
		Example: "  " + name + " host authorize produccion\n  " + name + " host authorize produccion --with id_ed25519",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			with, _ := cmd.Flags().GetString("with")
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			return a.runHostAuthorize(cmd.Context(), l.Config, strings.TrimSpace(args[0]), with)
		},
	}
	cmd.Flags().String("with", "", "llave que ya tiene acceso al servidor, de cualquier perfil (por defecto keys.default_key)")
	return cmd
}

func (a *app) runHostAuthorize(ctx context.Context, cfg config.Config, alias, with string) error {
	plat, err := a.platform()
	if err != nil {
		return fmt.Errorf("detect platform: %w", err)
	}
	// The ssh we run reads the config of this system, so that is the one.
	targets, err := a.hostTargets(ctx, plat, "local", "local")
	if err != nil {
		return err
	}
	host, profile, found, err := findHost(targets[0], cfg, alias)
	if err != nil {
		return &ui.UserError{Msg: err.Error(), Code: ui.ExitError, Err: err}
	}
	if !found {
		return &ui.UserError{
			Msg:  fmt.Sprintf("no hay un host llamado %q en la configuración administrada", alias),
			Hint: "mira los que hay con: " + buildinfo.Name + " host list",
			Code: ui.ExitError,
		}
	}

	// The host's profile decides the keys, whichever is selected now.
	t := targets[0].inProfile(profile)
	if profile != orDash(cfg.ActiveProfile, config.DefaultProfile) {
		l, err := a.profileConfig(profile)
		if err != nil {
			return err
		}
		cfg = l.Config
	}
	keyName := keyOf(host.IdentityFile)
	if host.IdentityFile == "" {
		keyName = cfg.Keys.DefaultKey
	}
	if !validKeyName(keyName) {
		return ui.UsageError("indica la llave con host add --key", "el host %q no tiene una llave válida", alias)
	}
	pubPath := t.pubPath(keyName)
	if host.IdentityFile != "" {
		pubPath = identityPath(t.sshDir, host.IdentityFile)
	}
	line, err := authorizedLine(pubPath)
	if err != nil {
		return &ui.UserError{
			Msg:  err.Error(),
			Hint: fmt.Sprintf("créalo con: %s keys pub %s%s", buildinfo.Name, keyName, profileFlag(t.profile)),
			Code: ui.ExitError, Err: err,
		}
	}

	args := []string{}
	if !a.askPrompter().Interactive() {
		args = append(args, "-o", "BatchMode=yes") // never wait for a password nobody can type
	}
	with = strings.TrimSuffix(strings.TrimSpace(with), ".pub")
	if with != "" && !validKeyName(with) {
		return ui.UsageError("indica solo el nombre de la llave, sin ruta", "nombre de llave no válido: %q", with)
	}
	access, err := a.accessKeys(cfg, t, with, pubPath)
	if err != nil {
		return err
	}
	for _, path := range access {
		args = append(args, "-i", path)
	}
	if wanted := orDash(with, cfg.Keys.DefaultKey); len(access) == 0 && wanted != keyName && validKeyName(wanted) {
		_, _ = fmt.Fprintf(a.stderr, "AVISO: falta %s; se conecta sin indicar esa llave. Ejecuta: %s keys pub %s\n", t.pubPath(wanted), buildinfo.Name, wanted)
	}
	args = append(args, alias, "sh", "-s")

	out, err := a.captureSSH(ctx, args, strings.NewReader(authorizeScript(line)))
	manual := manualAuthorize(plat.Kind() == platform.Windows, pubPath, host.HostName, host.Alias, host.User, host.Port)
	hint := "comprueba que la llave --with tenga acceso, o autoriza a mano: " + manual
	if len(cfg.Profiles) > 0 {
		hint = "activa en la app la cuenta que tiene una llave con acceso (--with acepta llaves de cualquier perfil),\n" +
			"o autoriza a mano: " + manual
	}
	switch {
	case errors.Is(err, errSSHNotFound):
		return &ui.UserError{Msg: "no se encontró el cliente ssh", Hint: "instala OpenSSH o autoriza a mano: " + manual, Code: ui.ExitError, Err: err}
	case err != nil:
		return &ui.UserError{
			Msg:  fmt.Sprintf("no se pudo autorizar la llave en %s: %v", alias, err),
			Hint: hint,
			Code: ui.ExitError, Err: err,
		}
	}
	switch {
	case bytes.Contains(out, []byte(markExists)):
		_, _ = fmt.Fprintf(a.stdout, "YA AUTORIZADA  %s ya estaba en authorized_keys de %s\n", keyName, alias)
	case bytes.Contains(out, []byte(markAdded)):
		_, _ = fmt.Fprintf(a.stdout, "AUTORIZADA     %s agregada a authorized_keys de %s\n", keyName, alias)
	default:
		return &ui.UserError{Msg: "el servidor no confirmó el cambio", Hint: "autoriza a mano: " + manual, Code: ui.ExitError}
	}
	// Plain ssh offers the host's own key; connect would add the default one.
	_, _ = fmt.Fprintf(a.stdout, "Pruébalo con: ssh %s\n", alias)
	return nil
}

// authorizedLine reads a .pub and returns its authorized_keys line. The
// comment is reduced to safe characters because the line goes into a script.
func authorizedLine(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // a .pub in the user's .ssh folder
	if err != nil {
		return "", fmt.Errorf("no se puede leer %s: %w", path, err)
	}
	pub, comment, _, _, err := ssh.ParseAuthorizedKey(data)
	if err != nil {
		return "", fmt.Errorf("%s no es una llave pública válida: %w", path, err)
	}
	return strings.TrimSpace(keys.AuthorizedKey(pub, unsafeComment.ReplaceAllString(comment, "_"))), nil
}

// authorizeScript is the POSIX sh that adds line to authorized_keys. It is
// sent through stdin (ssh <host> sh -s), so no quoting depends on the remote
// shell. It matches by the key's base64 body, so a copy with another comment
// counts as present.
func authorizeScript(line string) string {
	fields := strings.Fields(line)
	blob := ""
	if len(fields) >= 2 {
		blob = fields[1]
	}
	return "umask 077\n" +
		"mkdir -p ~/.ssh && chmod 700 ~/.ssh || exit 1\n" +
		"f=~/.ssh/authorized_keys\n" +
		"touch \"$f\" && chmod 600 \"$f\" || exit 1\n" +
		"if grep -qF '" + blob + "' \"$f\"; then echo " + markExists + "; exit 0; fi\n" +
		"[ -s \"$f\" ] && [ -n \"$(tail -c1 \"$f\")\" ] && echo >> \"$f\"\n" +
		"printf '%s\\n' '" + line + "' >> \"$f\" && echo " + markAdded + "\n"
}

// accessKeys returns the .pub files of the keys that may already have access
// to the server. They are looked for in every account, because the one that
// can get in is often not the one being authorized. Without --with these are
// the default keys of the host's account and of the default one.
func (a *app) accessKeys(cfg config.Config, t sshTarget, with, exclude string) ([]string, error) {
	names := []string{with}
	if with == "" {
		base, err := a.loadProfiles()
		if err != nil {
			return nil, err
		}
		names = []string{cfg.Keys.DefaultKey, base.Config.Keys.DefaultKey}
	}
	folders := append([]string{t.profile, ""}, slices.Sorted(maps.Keys(cfg.Profiles))...)
	seen := map[string]bool{exclude: true}
	var found []string
	for _, name := range names {
		if !validKeyName(name) {
			continue
		}
		for _, folder := range folders {
			path := t.inProfile(folder).pubPath(name)
			if seen[path] {
				continue
			}
			seen[path] = true
			if _, err := os.Stat(path); err == nil {
				found = append(found, path)
			}
		}
	}
	return found, nil
}

// manualAuthorize says how to authorize the key by hand. Windows has no
// ssh-copy-id, and piping the .pub through PowerShell may prepend a byte
// order mark that makes sshd ignore the line, so there it is pasted.
func manualAuthorize(windows bool, pubPath, hostName, alias, user string, port int) string {
	target := orDash(hostName, alias)
	if user != "" {
		target = user + "@" + target
	}
	if windows {
		if port != 0 {
			target += " (puerto " + strconv.Itoa(port) + ")"
		}
		return fmt.Sprintf("muestra la llave con Get-Content %s y pégala en una línea al final de\n"+
			"  ~/.ssh/authorized_keys de %s (no la envíes por tubería)", pubPath, target)
	}
	cmd := "ssh-copy-id -i " + pubPath
	if port != 0 {
		cmd += " -p " + strconv.Itoa(port)
	}
	return cmd + " " + target
}
