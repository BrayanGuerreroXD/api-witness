package knowledge

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Validate checks that a fact is complete (KM-2, KM-3): it has evidence, or it
// is a hypothesis that records who proposed it, and every record carries the
// fields its type requires. All problems are reported together.
func (f Fact) Validate() error {
	var errs []error
	require(&errs, f.ID != "", "id is required")
	require(&errs, f.Kind.Valid(), "unknown kind %q", f.Kind)
	require(&errs, len(f.Evidence) > 0 || f.ProposedBy != "",
		"evidence is required unless proposed_by records who proposed the hypothesis")
	errs = append(errs, f.validateValue()...)
	for i, e := range f.Evidence {
		for _, err := range e.validate() {
			errs = append(errs, fmt.Errorf("evidence %d: %w", i, err))
		}
	}
	if o := f.Observation; o != nil {
		require(&errs, o.Result == ResultConfirmed || o.Result == ResultContradicted,
			"unknown observation result %q", o.Result)
		require(&errs, o.RunID != "" && o.Environment != "" && !o.At.IsZero(),
			"observation requires run_id, environment and at")
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("fact %q: %w", f.ID, err)
	}
	return nil
}

func (f Fact) validateValue() []error {
	var errs []error
	v := f.Value
	require(&errs, v.Type == "" || ValidType(v.Type), "unknown type %q", v.Type)
	require(&errs, v.Condition == "" || v.Condition.Valid(), "unknown condition %q", v.Condition)
	require(&errs, v.Status == 0 || (v.Status >= 100 && v.Status <= 599), "status %d out of range", v.Status)
	switch f.Kind {
	case KindOperation:
		require(&errs, v.Method != "" && v.Path != "", "operation requires method and path")
	case KindOutcome:
		require(&errs, f.Operation != "" && v.Condition != "" && v.Status != 0,
			"outcome requires operation, condition and status")
	case KindResponseSchema:
		require(&errs, f.Operation != "" && v.Condition != "",
			"response_schema requires operation and condition")
	}
	return errs
}

func (e Evidence) validate() []error {
	var errs []error
	payloads := map[EvidenceType]bool{
		EvidenceSource:   e.Source != nil,
		EvidenceRule:     e.Rule != nil,
		EvidenceContract: e.Contract != nil,
		EvidenceTrace:    e.Trace != nil,
	}
	if _, known := payloads[e.Type]; !known {
		return []error{fmt.Errorf("unknown type %q", e.Type)}
	}
	for kind, set := range payloads {
		require(&errs, set == (kind == e.Type), "a %s record must set %s and no other payload", e.Type, e.Type)
	}
	require(&errs, len(e.Parts) == 0 || e.Type == EvidenceSource, "parts belong to source records")
	if len(errs) > 0 {
		return errs[:1]
	}
	switch e.Type {
	case EvidenceSource:
		errs = append(errs, e.Source.validate()...)
		for _, part := range e.Parts {
			errs = append(errs, part.validate()...)
		}
	case EvidenceRule:
		require(&errs, e.Rule.ID != "" && e.Rule.Framework != "", "rule requires id and framework")
		if e.Rule.Trigger != (SourceRef{}) {
			errs = append(errs, e.Rule.Trigger.validate()...)
		}
	case EvidenceContract:
		c := e.Contract
		require(&errs, c.Path != "" && c.Pointer != "" && c.Hash != "",
			"contract requires path, pointer and hash")
	case EvidenceTrace:
		t := e.Trace
		require(&errs, t.ID != "" && t.Agent != "" && t.Model != "", "trace requires id, agent and model")
		require(&errs, len(t.Citations) > 0, "trace requires citations")
		for _, citation := range t.Citations {
			errs = append(errs, citation.validate()...)
		}
	}
	return errs
}

func (r SourceRef) validate() []error {
	var errs []error
	require(&errs, relativePath(r.Path), "source path %q must be relative, with slashes and no \"..\"", r.Path)
	require(&errs, r.StartLine >= 1 && r.EndLine >= r.StartLine,
		"source lines %d-%d are not a range", r.StartLine, r.EndLine)
	require(&errs, r.Symbol != "" && r.Hash != "", "source requires symbol and hash")
	return errs
}

func relativePath(p string) bool {
	return p != "" && !strings.HasPrefix(p, "/") && !strings.ContainsAny(p, `\:`) &&
		!slices.Contains(strings.Split(p, "/"), "..")
}

func require(errs *[]error, ok bool, format string, args ...any) {
	if !ok {
		*errs = append(*errs, fmt.Errorf(format, args...))
	}
}
