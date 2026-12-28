package cli

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) analyzeCommand() *cobra.Command {
	var verbose bool
	cmd := &cobra.Command{
		Use:     "analyze [path]",
		Short:   "Analyse and register a project",
		Example: "  apiwitness analyze\n  apiwitness analyze ../users-api",
		Args:    cobra.MaximumNArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			path := "."
			if len(args) == 1 {
				path = args[0]
			}
			service, err := s.open()
			if err != nil {
				return err
			}
			progress := &analysisProgress{
				out: s.opts.Err, interactive: s.opts.Interactive, verbose: verbose, now: time.Now,
			}
			report := progress.event
			if s.json {
				report = nil
			}
			view, err := service.Analyze(ctx, app.AnalyzeRequest{Path: s.abs(path)}, report)
			progress.end()
			if err != nil {
				return err
			}
			return s.result(view, func(w io.Writer) { printProject(w, view) })
		}),
	}
	cmd.Flags().BoolVar(&verbose, "verbose", false, "print every file that is read")
	return cmd
}

func printProject(w io.Writer, view app.ProjectView) {
	fmt.Fprintf(w, "Project %s (%s)\n%s\n", clean(view.Name), clean(view.ID), clean(view.Root))
	for _, f := range view.Frameworks {
		fmt.Fprintf(w, "Framework: %s %s\n", clean(f.Name), clean(f.Version))
	}
	fmt.Fprintf(w, "%s, %s, %s, %s\n", count(view.Operations, "operation"), count(view.Gaps, "gap"),
		count(view.Facts, "fact"), count(view.StaleFacts, "stale fact"))
	reasons := make([]app.GapReason, 0, len(view.GapsByReason))
	for reason := range view.GapsByReason {
		reasons = append(reasons, reason)
	}
	slices.Sort(reasons)
	for _, reason := range reasons {
		fmt.Fprintf(w, "  %s: %d\n", clean(string(reason)), view.GapsByReason[reason])
	}
	if view.NextAction != "" {
		fmt.Fprintf(w, "Next: %s\n", clean(view.NextAction))
	}
}
