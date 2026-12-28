package cli

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) contractCommand() *cobra.Command {
	return group("contract", "Compare an OpenAPI file with what the code says",
		"  apiwitness contract compare openapi.yaml\n  apiwitness contract remove",
		s.contractCompareCommand(), s.contractRemoveCommand())
}

func (s *session) contractCompareCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "compare [file]",
		Short: "Keep a contract with the project and show where it and the code differ",
		Example: "  apiwitness contract compare openapi.yaml\n" +
			"  apiwitness contract compare   # the contract compared before",
		Args: cobra.MaximumNArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			request := app.ContractRequest{ProjectID: project.ID}
			if len(args) > 0 {
				request.Path = s.abs(args[0])
				if _, err := service.ImportContract(ctx, request); err != nil {
					return err
				}
				request.Path = ""
			}
			report, err := service.CompareContract(ctx, request)
			if err != nil {
				return err
			}
			return s.result(report, func(w io.Writer) { printContract(w, report) })
		}),
	}
}

func (s *session) contractRemoveCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "remove",
		Short:   "Forget the contract kept with the project",
		Example: "  apiwitness contract remove",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			if err := service.RemoveContract(ctx, app.ProjectRequest{ProjectID: project.ID}); err != nil {
				return err
			}
			return s.result(struct {
				Removed bool `json:"removed"`
			}{true}, func(w io.Writer) { fmt.Fprintln(w, "The contract was removed.") })
		}),
	}
}

func printContract(w io.Writer, r app.ContractReport) {
	fmt.Fprintf(w, "Contract %s (OpenAPI %s, %s)\n", clean(r.Path), clean(r.Version), count(r.Operations, "operation"))
	for _, n := range r.Notes {
		fmt.Fprintf(w, "  not read: %s %s: %s\n", clean(n.File), clean(n.Pointer), clean(n.Message))
	}
	fmt.Fprintf(w, "%d different, %d only in code, %d only in the contract, %d matched\n",
		len(r.Different), len(r.OnlyInCode), len(r.OnlyInContract), r.Matched)
	if len(r.Different) > 0 {
		fmt.Fprintln(w, "\nDifferent")
		for _, d := range r.Different {
			fmt.Fprintf(w, "  %s: %s\n", clean(d.Code.ID), clean(strings.Join(d.Fields, ", ")))
			printSide(w, "code", d.Code)
			printSide(w, "contract", d.Contract)
			printNear(w, d.Gaps)
		}
	}
	for _, side := range []struct {
		title   string
		entries []app.ContractEntry
	}{{"Only in code", r.OnlyInCode}, {"Only in the contract", r.OnlyInContract}} {
		if len(side.entries) == 0 {
			continue
		}
		fmt.Fprintf(w, "\n%s\n", side.title)
		for _, e := range side.entries {
			printSide(w, clean(e.Fact.ID), e.Fact)
			printNear(w, e.Gaps)
		}
	}
	if len(r.Gaps) > 0 {
		fmt.Fprintln(w, "\nThe reader may have missed what these gaps hide")
		printNear(w, r.Gaps)
	}
}

// printSide writes what one side says and where.
func printSide(w io.Writer, name string, f app.FactView) {
	var at []string
	for _, evidence := range f.Evidence {
		at = append(at, places(evidence)...)
	}
	fmt.Fprintf(w, "    %s: %s\n      at: %s\n", clean(name), clean(describeValue(f.Value)),
		clean(strings.Join(at, "; ")))
}

func printNear(w io.Writer, gaps []app.Gap) {
	for _, gap := range gaps {
		fmt.Fprintf(w, "    gap: %s  %s\n", clean(string(gap.Reason)), clean(gap.Message))
	}
}
