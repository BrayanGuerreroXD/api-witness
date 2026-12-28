package core

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

var notSlug = regexp.MustCompile(`[^a-z0-9]+`)

var pathName = regexp.MustCompile(`\{([^{}/]+)\}`)

// slug turns a name into a scenario or step id.
func slug(name, fallback string) string {
	id := strings.Trim(notSlug.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(id) > 60 {
		id = strings.Trim(id[:60], "-")
	}
	if id == "" {
		return fallback
	}
	if _, err := scenario.FileName(id); err != nil {
		return fallback + "-" + id
	}
	return id
}

// builder writes the steps of a starting scenario.
type builder struct {
	facts     scenario.FactSource
	extracted map[string]bool
	ids       map[string]bool
}

// NewScenario returns an unsaved starting point: one successful step for every
// operation, with plausible values for what the facts require.
func (s *Service) NewScenario(ctx context.Context, req app.NewScenarioRequest) (app.ScenarioView, error) {
	var none app.ScenarioView
	w, err := s.workspace(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	if len(req.Operations) == 0 {
		return none, invalid("no operation chosen", "name at least one operation")
	}
	b := builder{facts: w.facts, extracted: map[string]bool{}, ids: map[string]bool{}}
	name := req.Name
	if name == "" {
		name = "New scenario"
	}
	out := scenario.Scenario{Schema: scenario.SchemaV1, ID: slug(name, "scenario"), Name: name}
	for _, operation := range req.Operations {
		facts := w.facts.OperationFacts(operation)
		if !slices.ContainsFunc(facts, func(f knowledge.Fact) bool { return f.Kind == knowledge.KindOperation }) {
			return none, notFound("the project has no operation "+operation, "list the operations to see them")
		}
		out.Steps = append(out.Steps, b.step(operation, facts))
	}
	data, err := scenario.Encode(out)
	if err != nil {
		return none, wrap(err)
	}
	doc, err := scenario.Decode("scenario", data)
	if err != nil {
		return none, wrap(err)
	}
	return app.ScenarioView{
		ScenarioSummary: app.ScenarioSummary{ID: out.ID, Name: out.Name},
		Scenario:        doc.Scenario, YAML: string(data), Report: reportView(doc.Validate(w.facts)),
	}, nil
}

func (b builder) stepID(operation string) string {
	base := slug(operation, "step")
	id := base
	for n := 2; b.ids[id]; n++ {
		id = base + "-" + strconv.Itoa(n)
	}
	b.ids[id] = true
	return id
}

func (b builder) step(operation string, facts []knowledge.Fact) scenario.Step {
	step := scenario.Step{ID: b.stepID(operation), Operation: operation, Condition: knowledge.ConditionSuccess}
	declared := map[string]knowledge.Fact{}
	var success *knowledge.Fact
	for _, f := range facts {
		switch {
		case f.Kind == knowledge.KindParameter:
			declared[f.Value.Location+"."+f.Value.Name] = f
		case f.Kind == knowledge.KindOutcome && f.Value.Condition == knowledge.ConditionSuccess:
			if success == nil || better(f, *success) {
				success = &f
			}
		}
	}
	if success != nil {
		status := success.Value.Status
		step.Assert = []scenario.Assertion{{Status: &status, Evidence: success.ID}}
	}
	for _, m := range pathName.FindAllStringSubmatch(operation, -1) {
		if step.Request.Path == nil {
			step.Request.Path = map[string]any{}
		}
		name := m[1]
		if b.extracted[name] {
			step.Request.Path[name] = "{{" + name + "}}"
			continue
		}
		step.Request.Path[name] = b.parameter(declared["path."+name], name, facts)
	}
	for _, key := range slices.Sorted(maps.Keys(declared)) {
		f := declared[key]
		required := f.Value.Required != nil && *f.Value.Required
		switch {
		case f.Value.Location == "body" && typeOf(f.Value) != "":
			step.Request.Body = b.value("body", typeOf(f.Value), nil, 0, map[string]bool{})
		case required && f.Value.Location == "query":
			if step.Request.Query == nil {
				step.Request.Query = map[string]any{}
			}
			step.Request.Query[f.Value.Name] = b.parameter(f, f.Value.Name, facts)
		case required && f.Value.Location == "header":
			if step.Request.Headers == nil {
				step.Request.Headers = map[string]string{}
			}
			step.Request.Headers[f.Value.Name] = "example"
		}
	}
	b.extract(&step, facts)
	return step
}

// better prefers what the code says over another witness, then the lowest
// status.
func better(a, b knowledge.Fact) bool {
	read := func(f knowledge.Fact) bool {
		return slices.ContainsFunc(f.Evidence, func(e knowledge.Evidence) bool {
			return e.Type == knowledge.EvidenceSource || e.Type == knowledge.EvidenceRule
		})
	}
	if read(a) != read(b) {
		return read(a)
	}
	return a.Value.Status < b.Value.Status
}

// extract takes the id of a successful response, for the steps that follow.
func (b builder) extract(step *scenario.Step, facts []knowledge.Fact) {
	for _, f := range facts {
		if f.Kind != knowledge.KindResponseSchema || f.Value.Condition != knowledge.ConditionSuccess {
			continue
		}
		schema := referenced(typeOf(f.Value))
		if !strings.HasPrefix(typeOf(f.Value), knowledge.TypeRef+":") {
			return
		}
		if slices.ContainsFunc(b.facts.SchemaFacts(schema), func(field knowledge.Fact) bool {
			return field.Kind == knowledge.KindSchemaField && field.Subject == schema+".id"
		}) {
			step.Extract = map[string]string{"id": "body.id"}
			b.extracted["id"] = true
		}
		return
	}
}
