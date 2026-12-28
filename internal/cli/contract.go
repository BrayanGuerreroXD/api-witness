package cli

import (
	"context"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/spf13/cobra"
)

func (s *session) contractCommand() *cobra.Command {
	return group("contract", "Compare an OpenAPI file with what the code says",
		"  apiwitness contract compare openapi.yaml\n  apiwitness contract remove",
		s.contractCompareCommand(), s.contractRemoveCommand())
}

func (s *session) contractCompareCommand() *cobra.Command {
	var base, strip string
	var everything bool
	cmd := &cobra.Command{
		Use:   "compare [file]",
		Short: "Keep a contract with the project and show where it and the code differ",
		Example: "  apiwitness contract compare openapi.yaml\n" +
			"  apiwitness contract compare --base-path /api/v1   # the contract compared before",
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
			request.BasePath, request.StripBasePath = base, strip
			report, err := service.CompareContract(ctx, request)
			if err != nil {
				return err
			}
			limit := textLimit
			if everything {
				limit = math.MaxInt
			}
			return s.result(report, func(w io.Writer) { printContract(w, report, limit) })
		}),
	}
	cmd.Flags().StringVar(&base, "base-path", "", "prefix to put before the paths of the contract")
	cmd.Flags().StringVar(&strip, "strip-base-path", "", "prefix to remove from the paths of the contract")
	cmd.Flags().BoolVar(&everything, "all", false, "list every item in the text output")
	return cmd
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

// textLimit is how many items of a group the text output lists.
const textLimit = 20

func printContract(w io.Writer, r app.ContractReport, limit int) {
	fmt.Fprintf(w, "Contract %s (OpenAPI %s, %s)\n", clean(r.Path), clean(r.Version), count(r.Operations, "operation"))
	c := r.Compared
	fmt.Fprintf(w, "Operations: %d in both, %d only in code, %d only in the contract\n",
		c.Both, c.OnlyInCode, c.OnlyInContract)
	fmt.Fprintf(w, "Facts: %d different, %d matching, %d only in code, %d only in the contract\n",
		len(r.Different), r.Matched, max(0, len(r.OnlyInCode)-c.OnlyInCode),
		max(0, len(r.OnlyInContract)-c.OnlyInContract))
	if h := r.Hint; h != nil {
		flag, prefix := "--base-path", h.Add
		if h.Strip != "" {
			flag, prefix = "--strip-base-path", h.Strip
		}
		fmt.Fprintf(w, "%d operations match; %d would with %s %s. Nothing was changed.\n",
			c.Both, h.Shared, flag, clean(prefix))
	}
	printGroup(w, "Not read", r.Notes, limit, func(n app.ContractNote) {
		fmt.Fprintf(w, "  %s %s: %s\n", clean(n.File), clean(n.Pointer), clean(n.Message))
	})
	printGroup(w, "Different", r.Different, limit, func(d app.ContractDifference) {
		fmt.Fprintf(w, "  %s: %s\n", clean(d.Code.ID), clean(strings.Join(d.Fields, ", ")))
		printSide(w, "code", d.Code)
		printSide(w, "contract", d.Contract)
		printNear(w, d.Gaps)
	})
	entry := func(e app.ContractEntry) {
		printSide(w, clean(e.Fact.ID), e.Fact)
		printNear(w, e.Gaps)
	}
	printGroup(w, "Only in code", operationsFirst(r.OnlyInCode), limit, entry)
	printGroup(w, "Only in the contract", operationsFirst(r.OnlyInContract), limit, entry)
	printGroup(w, "The reader may have missed what these gaps hide", r.Gaps, limit, func(g app.Gap) {
		printNear(w, []app.Gap{g})
	})
}

// printGroup writes a titled list, cut to limit items.
func printGroup[T any](w io.Writer, title string, items []T, limit int, print func(T)) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(w, "\n%s (%d)\n", title, len(items))
	for _, item := range items[:min(limit, len(items))] {
		print(item)
	}
	if rest := len(items) - limit; rest > 0 {
		fmt.Fprintf(w, "  and %d more, use --all or --json\n", rest)
	}
}

// operationsFirst puts whole operations before their details.
func operationsFirst(entries []app.ContractEntry) []app.ContractEntry {
	rank := func(e app.ContractEntry) int {
		if e.Fact.Kind == knowledge.KindOperation {
			return 0
		}
		return 1
	}
	out := slices.Clone(entries)
	slices.SortStableFunc(out, func(a, b app.ContractEntry) int { return rank(a) - rank(b) })
	return out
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
