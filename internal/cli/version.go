package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"go.letkode.cl/bwkeyssh/internal/buildinfo"
	"go.letkode.cl/bwkeyssh/internal/msg"
)

func newVersionCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   msg.T("version.shows_the_name_the_version"),
		Example: "  " + buildinfo.Name + " version\n  " + buildinfo.Name + " version --json",
		Args:    noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if a.opts.JSON {
				return writeJSON(a.stdout, map[string]string{
					"name":    buildinfo.Name,
					"version": buildinfo.Version,
					"commit":  buildinfo.Commit,
				})
			}
			_, err := fmt.Fprintf(a.stdout, "%s %s (commit %s)\n", buildinfo.Name, buildinfo.Version, buildinfo.Commit)
			return err
		},
	}
}
