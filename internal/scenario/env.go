package scenario

import (
	"fmt"
	"slices"
)

// envPlace is a value that may refer to the environment, and where it is.
type envPlace struct {
	stepID, path string
	value        any
}

func envPlaces(s Scenario) []envPlace {
	var out []envPlace
	for _, name := range sortedKeys(s.Vars) {
		out = append(out, envPlace{path: "vars." + name, value: s.Vars[name]})
	}
	for i, step := range s.Steps {
		add := func(path string, value any) {
			out = append(out, envPlace{step.ID, fmt.Sprintf("steps[%d].%s", i, path), value})
		}
		add("request.path", step.Request.Path)
		add("request.query", step.Request.Query)
		add("request.headers", step.Request.Headers)
		add("request.body", step.Request.Body)
		for j, a := range step.Assert {
			add(fmt.Sprintf("assert[%d]", j), []any{a.In, a.Equals})
		}
	}
	return out
}

// EnvNames returns the names a scenario reads as {{env.name}}, sorted.
func EnvNames(s Scenario) []string {
	var out []string
	for _, place := range envPlaces(s) {
		for _, ref := range References(place.value) {
			if ref.Kind == RefEnv {
				out = append(out, ref.Name)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// CheckEnvironment reports every {{env.name}} that the chosen environment does
// not declare. It applies only once an environment is known.
func (d *Document) CheckEnvironment(environment string, declared []string) []Issue {
	var out []Issue
	for _, place := range envPlaces(d.Scenario) {
		for _, ref := range References(place.value) {
			if ref.Kind != RefEnv || slices.Contains(declared, ref.Name) {
				continue
			}
			out = append(out, Issue{
				Severity: SeverityError, Code: CodeUndefined, StepID: place.stepID, Path: place.path,
				Line:    d.Line(place.path),
				Message: fmt.Sprintf("environment %s has no variable %s for %s", environment, ref.Name, ref),
			})
		}
	}
	return out
}
