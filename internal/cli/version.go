package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/letkode/bwkeyssh/internal/buildinfo"
)

func newVersionCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:     "version",
		Short:   "Muestra el nombre, la versión y el commit",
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
