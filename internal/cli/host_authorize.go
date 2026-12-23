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
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/keys"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"golang.org/x/crypto/ssh"
)

const (
	markAdded  = "BWK_AUTHORIZED"
	markExists = "BWK_ALREADY"
)

var unsafeComment = regexp.MustCompile(`[^A-Za-z0-9._@+-]`)

func newHostAuthorizeCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "authorize <alias>",
		Short:   msg.T("host_authorize.authorizes_the_key_of_a"),
		Long:    msg.T("host_authorize.connects_to_the_server_of"),
		Example: fmt.Sprintf(msg.T("host_authorize.s_host_authorize_production_s"), name, name),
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
	cmd.Flags().String("with", "", msg.T("host_authorize.key_that_already_has_access"))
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
			Msg:  fmt.Sprintf(msg.T("host_authorize.there_is_no_host_called"), alias),
			Hint: fmt.Sprintf(msg.T("host_authorize.see_the_existing_ones_with"), buildinfo.Name),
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
		return ui.UsageError(msg.T("host_authorize.give_the_key_with_host"), msg.T("host_authorize.the_host_q_has_no"), alias)
	}
	pubPath := t.pubPath(keyName)
	if host.IdentityFile != "" {
		pubPath = identityPath(t.sshDir, host.IdentityFile)
	}
	line, err := authorizedLine(pubPath)
	if err != nil {
		return &ui.UserError{
			Msg:  err.Error(),
			Hint: fmt.Sprintf(msg.T("host_authorize.create_it_with_s_keys"), buildinfo.Name, keyName, profileFlag(t.profile)),
			Code: ui.ExitError, Err: err,
		}
	}

	args := []string{}
	if !a.askPrompter().Interactive() {
		args = append(args, "-o", "BatchMode=yes") // never wait for a password nobody can type
	}
	with = strings.TrimSuffix(strings.TrimSpace(with), ".pub")
	if with != "" && !validKeyName(with) {
		return ui.UsageError(msg.T("host_authorize.give_only_the_name_of"), msg.T("host_authorize.invalid_key_name_q"), with)
	}
	access, err := a.accessKeys(cfg, t, with, pubPath)
	if err != nil {
		return err
	}
	for _, path := range access {
		args = append(args, "-i", path)
	}
	if wanted := orDash(with, cfg.Keys.DefaultKey); len(access) == 0 && wanted != keyName && validKeyName(wanted) {
		_, _ = fmt.Fprintf(a.stderr, msg.T("host_authorize.warning_s_is_missing_connecting"), t.pubPath(wanted), buildinfo.Name, wanted)
	}
	args = append(args, alias, "sh", "-s")

	out, err := a.captureSSH(ctx, args, strings.NewReader(authorizeScript(line)))
	manual := manualAuthorize(plat.Kind() == platform.Windows, pubPath, host.HostName, host.Alias, host.User, host.Port)
	hint := fmt.Sprintf(msg.T("host_authorize.check_that_the_with_key"), manual)
	if len(cfg.Profiles) > 0 {
		hint = fmt.Sprintf(msg.T("host_authorize.activate_in_the_app_the"), manual)
	}
	switch {
	case errors.Is(err, errSSHNotFound):
		return &ui.UserError{Msg: msg.T("host_authorize.the_ssh_client_was_not"), Hint: fmt.Sprintf(msg.T("host_authorize.install_openssh_or_authorize_by"), manual), Code: ui.ExitError, Err: err}
	case err != nil:
		return &ui.UserError{
			Msg:  fmt.Sprintf(msg.T("host_authorize.could_not_authorize_the_key"), alias, err),
			Hint: hint,
			Code: ui.ExitError, Err: err,
		}
	}
	switch {
	case bytes.Contains(out, []byte(markExists)):
		_, _ = fmt.Fprintf(a.stdout, msg.T("host_authorize.already_authorized_s_was_already"), keyName, alias)
	case bytes.Contains(out, []byte(markAdded)):
		_, _ = fmt.Fprintf(a.stdout, msg.T("host_authorize.authorized_s_added_to_authorized"), keyName, alias)
	default:
		return &ui.UserError{Msg: msg.T("host_authorize.the_server_did_not_confirm"), Hint: fmt.Sprintf(msg.T("host_authorize.authorize_by_hand_s"), manual), Code: ui.ExitError}
	}
	// Plain ssh offers the host's own key; connect would add the default one.
	_, _ = fmt.Fprintf(a.stdout, msg.T("host_authorize.try_it_with_ssh_s"), alias)
	return nil
}

// authorizedLine reads a .pub and returns its authorized_keys line. The
// comment is reduced to safe characters because the line goes into a script.
func authorizedLine(path string) (string, error) {
	data, err := os.ReadFile(path) //nolint:gosec // a .pub in the user's .ssh folder
	if err != nil {
		return "", fmt.Errorf(msg.T("host_authorize.cannot_read_s_w"), path, err)
	}
	pub, comment, _, _, err := ssh.ParseAuthorizedKey(data)
	if err != nil {
		return "", fmt.Errorf(msg.T("host_authorize.s_is_not_a_valid"), path, err)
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
			target += fmt.Sprintf(msg.T("host_authorize.port_s"), strconv.Itoa(port))
		}
		return fmt.Sprintf(msg.T("host_authorize.show_the_key_with_get"), pubPath, target)
	}
	cmd := "ssh-copy-id -i " + pubPath
	if port != 0 {
		cmd += " -p " + strconv.Itoa(port)
	}
	return cmd + " " + target
}
