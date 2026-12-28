// Package cli builds the command tree of the apiwitness binary.
package cli

import (
	"fmt"
	"io"

	"github.com/brayanguerrero/apiwitness/internal/version"
	"github.com/spf13/cobra"
)

// NewRoot returns the root command. Results are written to stdout and
// diagnostics to stderr. Errors are returned by Execute and not printed, so
// the caller decides how to report them.
func NewRoot(stdout, stderr io.Writer) *cobra.Command {
	root := &cobra.Command{
		Use:           "apiwitness",
		Short:         "Evidence-backed API scenarios from source code",
		Version:       fmt.Sprintf("%s (commit %s)", version.Version, version.Commit),
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.SetOut(stdout)
	root.SetErr(stderr)
	return root
}
