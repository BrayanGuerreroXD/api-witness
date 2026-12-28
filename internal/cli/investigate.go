package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/spf13/cobra"
)

// agentList is the data of agents.
type agentList struct {
	Agents []app.AgentStatus `json:"agents"`
}

func (s *session) agentsCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "agents",
		Short:   "List the coding agents that can investigate gaps",
		Example: "  apiwitness agents",
		Args:    cobra.NoArgs,
		RunE: s.body(func(ctx context.Context, _ []string) error {
			service, err := s.open()
			if err != nil {
				return err
			}
			agents, err := service.ListAgents(ctx)
			if err != nil {
				return err
			}
			if agents == nil {
				agents = []app.AgentStatus{}
			}
			return s.result(agentList{agents}, func(w io.Writer) {
				rows := [][]string{{"NAME", "INSTALLED", "VERSION", "LAUNCH", "BILLING", "NOTES"}}
				for _, a := range agents {
					launch := "yes"
					switch {
					case !a.Installed:
						launch = "no"
					case a.MCPOnly:
						launch = "MCP only"
					case a.Blocked != "":
						launch = "no"
					case !a.Tested:
						launch = "yes, version not tested"
					}
					installed := map[bool]string{true: "yes", false: "no"}[a.Installed]
					notes := strings.TrimPrefix(a.Message+"; "+a.Blocked, "; ")
					rows = append(rows, []string{a.Name, installed, a.Version, launch, a.Billing, strings.TrimSuffix(notes, "; ")})
				}
				table(w, rows)
			})
		}),
	}
}

func (s *session) investigateCommand() *cobra.Command {
	var agent, model string
	cmd := &cobra.Command{
		Use:   "investigate <gap-id> --agent <name>",
		Short: "Have a coding agent follow a gap and check what it finds",
		Long: "Start an installed coding agent on one gap of apiwitness gaps. It gets only the\n" +
			"ApiWitness read tools and submit_trace. The first time, you are asked to accept that\n" +
			"code excerpts go to its provider. Press Ctrl+C to stop it.\n\n" +
			"An agent is started only on a subscription, unless the setting agents.billing is any.",
		Example: "  apiwitness investigate gap-280ae9ae --agent claude",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			if agent == "" {
				return invalid("--agent is required", "apiwitness agents shows them")
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			if err := s.consent(ctx, service, app.ConsentRequest{ProjectID: project.ID, Agent: agent}); err != nil {
				return err
			}
			ctx, stop := s.interruptible(ctx)
			defer stop()
			view, err := service.Investigate(ctx, app.InvestigateRequest{
				ProjectID: project.ID, GapID: args[0], Agent: agent, Model: model,
			}, s.progress)
			if err != nil {
				return err
			}
			var trace *app.TraceView
			if view.Result.Accepted {
				stored, err := service.GetTrace(ctx, app.TraceRequest{ProjectID: project.ID, TraceID: view.Result.TraceID})
				if err != nil {
					return err
				}
				trace = &stored
			}
			if err := s.result(view, func(w io.Writer) { printInvestigation(w, view, trace) }); err != nil {
				return err
			}
			if !view.Result.Accepted {
				return status(ExitFailed)
			}
			return nil
		}),
	}
	cmd.Flags().StringVar(&agent, "agent", "", "agent to start: claude or opencode (required)")
	cmd.Flags().StringVar(&model, "model", "", "model of the agent (default: the agent's own)")
	return cmd
}

// consent asks on a terminal for what was not accepted yet (IN-16). Without a
// terminal the service refuses the investigation.
func (s *session) consent(ctx context.Context, service app.Service, request app.ConsentRequest) error {
	view, err := service.GetConsent(ctx, request)
	// What may not be launched is not asked about; the service says why.
	if err != nil || view.Accepted || view.Blocked != "" || !s.opts.Interactive {
		return err
	}
	fmt.Fprintln(s.opts.Err, clean(view.Notice))
	answer, err := s.ask("Accept? [y/N] ")
	if err != nil {
		return err
	}
	if answer != "y" && answer != "yes" {
		return app.Error{Code: app.CodeConsentRequired, Message: "not accepted; no agent was started"}
	}
	_, err = service.AcceptConsent(ctx, request)
	return err
}

// interruptible cancels the context at the first interrupt, and at the signals
// that end a process or its terminal: an agent has its own process group and
// would outlive this one.
func (s *session) interruptible(ctx context.Context) (context.Context, func()) {
	if s.opts.Signals == nil {
		return signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	}
	ctx, cancel := context.WithCancel(ctx)
	go func() {
		select {
		case <-s.opts.Signals:
			cancel()
		case <-ctx.Done():
		}
	}()
	return ctx, cancel
}

func printInvestigation(w io.Writer, view app.InvestigationView, trace *app.TraceView) {
	if view.Usage != "" {
		fmt.Fprintf(w, "Usage: %s\n", clean(view.Usage))
	}
	if trace != nil {
		printTrace(w, *trace)
		for _, id := range view.Result.FactIDs {
			fmt.Fprintf(w, "[%s] %s\n", app.LabelAgentTraced, clean(id))
		}
		return
	}
	if view.NoAnswer {
		fmt.Fprintln(w, "The agent gave no answer: it submitted no trace, and the gap stays open.")
	} else {
		fmt.Fprintln(w, "No trace was accepted; the gap stays open.")
	}
	if view.CannotShow != "" {
		fmt.Fprintf(w, "The agent says this repository cannot show it: %s\n", clean(view.CannotShow))
	}
	if view.AgentWords != "" {
		fmt.Fprintln(w, "The agent's own words (untrusted, not a fact):")
		for line := range strings.Lines(view.AgentWords) {
			fmt.Fprintf(w, "  > %s\n", clean(strings.TrimRight(line, "\r\n")))
		}
	}
	for _, f := range view.Result.Failures {
		step := ""
		if f.Step > 0 {
			step = " step " + strconv.Itoa(f.Step)
		}
		fmt.Fprintf(w, "  %s%s: %s\n", clean(f.Check), step, clean(f.Message))
	}
}

// printTrace shows who explained a gap, when, every step and the assumptions
// (IN-8). All of it was written by an agent.
func printTrace(w io.Writer, view app.TraceView) {
	fmt.Fprintf(w, "Trace %s by %s, model %s, %s\n", clean(view.ID), clean(view.Agent), clean(view.Model),
		view.CreatedAt.Local().Format(time.DateTime))
	var trace struct {
		Steps []struct {
			From, To, Relation string
			Cite               struct {
				Path  string
				Lines []int
				Quote string
			}
		}
		Assumptions []string
	}
	if err := json.Unmarshal(view.Trace, &trace); err != nil {
		fmt.Fprintln(w, "  its steps cannot be read")
		return
	}
	for i, step := range trace.Steps {
		lines := ""
		if len(step.Cite.Lines) == 2 {
			lines = fmt.Sprintf(":%d-%d", step.Cite.Lines[0], step.Cite.Lines[1])
		}
		fmt.Fprintf(w, "  %d. %s %s %s\n     %s%s  %s\n", i+1, clean(step.From), clean(step.Relation), clean(step.To),
			clean(step.Cite.Path), lines, clean(step.Cite.Quote))
	}
	for _, a := range trace.Assumptions {
		fmt.Fprintf(w, "  Assumes: %s\n", clean(a))
	}
}

func (s *session) traceCommand() *cobra.Command {
	return &cobra.Command{
		Use:     "trace <trace-id>",
		Short:   "Show an accepted trace: agent, model, date, steps and assumptions",
		Example: "  apiwitness trace trace-abc",
		Args:    cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			view, err := service.GetTrace(ctx, app.TraceRequest{ProjectID: project.ID, TraceID: args[0]})
			if err != nil {
				return err
			}
			return s.result(view, func(w io.Writer) { printTrace(w, view) })
		}),
	}
}
