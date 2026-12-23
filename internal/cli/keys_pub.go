package cli

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/fileutil"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/platform"
	"go.letkode.cl/bwkeyssh/internal/ui"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

func newKeysPubCmd(a *app) *cobra.Command {
	name := buildinfo.Name
	cmd := &cobra.Command{
		Use:     "pub [nombres...]",
		Short:   msg.T("keys_pub.writes_the_pub_files_of"),
		Long:    msg.T("keys_pub.writes_name_pub_the_public"),
		Example: "  " + name + " keys pub mi-servidor\n  " + name + " keys pub -a\n  " + name + " keys pub id_ed25519 -d ./pubs",
		RunE: func(cmd *cobra.Command, args []string) error {
			all, _ := cmd.Flags().GetBool("all")
			if len(args) == 0 && !all {
				return cmd.Help()
			}
			dirsFlag, _ := cmd.Flags().GetStringSlice("dir")
			ctx := cmd.Context()
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			v, err := a.openVault(ctx, l.Config, syncBestEffort)
			if err != nil {
				return err
			}
			scope, err := scopeFor(ctx, v, l.Config)
			if err != nil {
				return err
			}
			items, err := v.ListSSHKeys(ctx, scope)
			if err != nil {
				return vaultUserError(err)
			}
			selected := items
			if !all {
				if selected, err = findItems(items, l.Config.Bitwarden.ItemPrefix, args); err != nil {
					return err
				}
			}
			dirs := a.pubDirs(ctx, plat, l.Config.Keys.PubDirs, dirsFlag)
			if profile := otherProfile(l.Config); profile != "" && len(dirsFlag) == 0 {
				for i, dir := range dirs {
					if filepath.Base(dir) == ".ssh" {
						dirs[i] = profileSSHDir(dir, profile)
					} else {
						dirs[i] = filepath.Join(dir, profile)
					}
				}
			}

			var failed int
			for _, it := range selected {
				keyName := vault.DisplayName(it.Name, l.Config.Bitwarden.ItemPrefix)
				if !validKeyName(keyName) || strings.TrimSpace(it.PublicKey) == "" {
					_, _ = fmt.Fprintf(a.stderr, msg.T("keys_pub.warning_skipping_q_its_name"), keyName)
					failed++
					continue
				}
				for _, dir := range dirs {
					if err := a.writePub(dir, keyName, it.PublicKey); err != nil {
						_, _ = fmt.Fprintf(a.stderr, "ERROR: %v\n", err)
						failed++
					}
				}
			}
			if failed > 0 {
				return &ui.UserError{Msg: fmt.Sprintf(msg.T("keys_pub.d_pub_file_s_could"), failed), Code: ui.ExitError}
			}
			return nil
		},
	}
	cmd.Flags().BoolP("all", "a", false, msg.T("keys_pub.all_the_keys_in_scope"))
	cmd.Flags().StringSliceP("dir", "d", nil, msg.T("keys_pub.destination_folder_can_be_repeated"))
	return cmd
}

// pubDirs resolves the destination folders: -d wins, then keys.pub_dirs,
// where "auto" means ~/.ssh plus the Windows .ssh under WSL.
func (a *app) pubDirs(ctx context.Context, plat platform.Platform, configured, flagged []string) []string {
	entries := configured
	if len(flagged) > 0 {
		entries = flagged
	}
	var dirs []string
	add := func(d string) {
		if !slices.Contains(dirs, d) {
			dirs = append(dirs, d)
		}
	}
	for _, e := range entries {
		if e != "auto" {
			add(expandHome(e, plat.HomeDir()))
			continue
		}
		add(plat.SSHDir())
		if plat.Kind() == platform.WSL {
			winHome, err := plat.WindowsHome(ctx)
			if err != nil {
				_, _ = fmt.Fprintf(a.stderr, msg.T("keys_pub.warning_could_not_detect_the"), plat.SSHDir(), err)
				continue
			}
			add(filepath.Join(winHome, ".ssh"))
		}
	}
	return dirs
}

// writePub writes <dir>/<name>.pub. An identical file (ignoring line ends)
// is left alone; a different one is backed up first.
func (a *app) writePub(dir, name, publicKey string) error {
	path := filepath.Join(dir, name+".pub")
	content := strings.TrimSpace(publicKey) + "\n"
	existing, err := os.ReadFile(path) //nolint:gosec // a .pub inside the user's chosen folder
	switch {
	case err == nil:
		if strings.TrimSpace(strings.ReplaceAll(string(existing), "\r\n", "\n")) == strings.TrimSpace(content) {
			_, _ = fmt.Fprintf(a.stdout, "SIN CAMBIOS  %s\n", path)
			return nil
		}
		if _, err := fileutil.Backup(path, a.now()); err != nil {
			return err
		}
	case !errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("read %s: %w", path, err)
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create %s: %w", dir, err)
	}
	if err := fileutil.WriteAtomic(path, []byte(content), 0o644); err != nil { //nolint:gosec // a public key is meant to be readable
		return err
	}
	a.recordPub(path)
	_, _ = fmt.Fprintf(a.stdout, "ESCRITA      %s\n", path)
	return nil
}
