package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/config"
	"go.letkode.cl/bwkeyssh/internal/msg"
	"go.letkode.cl/bwkeyssh/internal/vault"
)

func newLockCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "lock",
		Short:   msg.T("lock.locks_bitwarden_and_deletes_the"),
		Long:    fmt.Sprintf(msg.T("lock.deletes_the_session_cache_of"), buildinfo.Name),
		Example: "  " + buildinfo.Name + " lock",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := a.loadConfig(nil)
			if err != nil {
				return err
			}
			plat, err := a.platform()
			if err != nil {
				return fmt.Errorf("detect platform: %w", err)
			}
			// Without --profile every account is locked: leaving one open is
			// not what "I am done" means.
			configs := []config.Config{l.Config}
			if a.opts.Profile == "" {
				configs = configs[:0]
				for _, name := range l.Config.ProfileNames() {
					cfg := l.Config
					cfg.ActiveProfile = name
					configs = append(configs, cfg)
				}
			}
			var failed error
			for _, cfg := range configs {
				// Lock never asks for anything: it only needs the cache and bw.
				v := a.newBW(cfg, plat, a.askPrompter())
				err := v.Lock(cmd.Context())
				// Locking everything: an account that never signed in has
				// nothing to lock.
				if errors.Is(err, vault.ErrNotLoggedIn) && len(configs) > 1 {
					continue
				}
				if err != nil {
					failed = errors.Join(failed, fmt.Errorf(msg.T("lock.profile_s_w"), cfg.ActiveProfile, err))
				}
			}
			if failed != nil {
				return vaultUserError(failed)
			}
			_, err = fmt.Fprintln(a.stdout, msg.T("lock.bitwarden_locked_and_session_deleted"))
			return err
		},
	}
}
