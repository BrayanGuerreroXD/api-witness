package scenario

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// The severities of an issue.
const (
	SeverityError   = "error"
	SeverityWarning = "warning"
)

// The issue codes.
const (
	CodeDuplicateStep    = "duplicate_step"
	CodeUnknownOperation = "unknown_operation"
	CodeUndefined        = "undefined_variable"
	CodeUnknownGenerator = "unknown_generator"
	CodeInvalidPath      = "invalid_path"
	CodePathParameter    = "path_parameter"
	CodeUnknownField     = "unknown_field"
	CodeConstraint       = "constraint"
	CodeSecret           = "literal_secret"
	CodeUnknownFact      = "unknown_evidence"
	CodeMismatch         = "evidence_mismatch"
	CodeUnbacked         = "unbacked_assertion"
)

// Issue is one validation finding.
type Issue struct {
	Severity   string
	Code       string
	StepID     string
	Path       string // place in the file, such as steps[0].assert[1]
	Line       int    // 0 when the scenario was not read from a file
	Message    string
	Suggestion string // for an unbacked assertion, the id of a matching fact
}

// AssertionLabel is the computed label of one assertion. Labels are never
// written to a file (SC-1).
type AssertionLabel struct {
	StepID   string
	Index    int // position in the step, from 0
	Label    knowledge.Label
	Evidence string // the cited fact
}

// Report is the result of validating a scenario. Valid means it has no error.
type Report struct {
	Valid  bool
	Issues []Issue
	Labels []AssertionLabel
}

type validator struct {
	facts   FactSource
	report  Report
	defined map[string]bool

	step      Step
	path      string
	condition knowledge.Condition
}

// Validate checks a scenario against what is known about the API. It uses no
// AI and treats every author alike.
func Validate(s Scenario, facts FactSource) Report {
	v := &validator{facts: facts, defined: map[string]bool{}}
	v.vars(s.Vars)
	seen := map[string]bool{}
	for i, step := range s.Steps {
		v.step, v.path = step, fmt.Sprintf("steps[%d]", i)
		v.condition = step.Condition
		if v.condition == "" {
			v.condition = knowledge.ConditionSuccess
		}
		if seen[step.ID] {
			v.fail(CodeDuplicateStep, v.path+".id", "step id %q is used twice", step.ID)
		}
		seen[step.ID] = true
		v.operation()
		v.secrets()
		v.assertions()
		v.extract()
	}
	v.report.Valid = !slices.ContainsFunc(v.report.Issues, func(i Issue) bool { return i.Severity == SeverityError })
	return v.report
}

// Validate checks the document and gives each issue the line it refers to.
func (d *Document) Validate(facts FactSource) Report {
	r := Validate(d.Scenario, facts)
	for i := range r.Issues {
		r.Issues[i].Line = d.Line(r.Issues[i].Path)
	}
	return r
}

func (v *validator) add(issue Issue) {
	if strings.HasPrefix(issue.Path, "steps[") {
		issue.StepID = v.step.ID
	}
	v.report.Issues = append(v.report.Issues, issue)
}

func (v *validator) fail(code, path, format string, args ...any) {
	v.add(Issue{Severity: SeverityError, Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
}

func (v *validator) warn(code, path, format string, args ...any) {
	v.add(Issue{Severity: SeverityWarning, Code: code, Path: path, Message: fmt.Sprintf(format, args...)})
}

// references checks that every reference in value can have a value here.
func (v *validator) references(value any, path string) {
	for _, ref := range References(value) {
		switch {
		case ref.Kind == RefGenerator && !slices.Contains(Generators(), ref.Name):
			v.fail(CodeUnknownGenerator, path, "%s is not a generator; use one of $%s", ref, strings.Join(Generators(), ", $"))
		case ref.Kind == RefVariable && !v.defined[ref.Name]:
			v.fail(CodeUndefined, path, "%s is used before an earlier step extracts it or vars declares it", ref)
		}
	}
}

// vars checks the top level values, which may use only generators and the
// environment.
func (v *validator) vars(vars map[string]any) {
	for name, value := range vars {
		v.references(value, "vars."+name)
	}
	slices.SortFunc(v.report.Issues, func(a, b Issue) int { return strings.Compare(a.Path, b.Path) })
	for name := range vars {
		v.defined[name] = true
	}
}

var extractSource = regexp.MustCompile(`^(body(\[|\.)|header\.).+`)

func (v *validator) extract() {
	for _, name := range sortedKeys(v.step.Extract) {
		source, path := v.step.Extract[name], v.path+".extract."+name
		body, isBody := strings.CutPrefix(source, "body.")
		if !isBody {
			body, isBody = strings.CutPrefix(source, "body")
		}
		valid := extractSource.MatchString(source)
		if valid && isBody {
			_, err := ParsePath(body)
			valid = err == nil
		}
		if !valid {
			v.fail(CodeInvalidPath, path, "%q is not a source; use body.<path> or header.<name>", source)
		}
		v.defined[name] = true
	}
}

// secrets warns about credentials written in the file (SC-3).
func (v *validator) secrets() {
	for _, name := range sortedKeys(v.step.Request.Headers) {
		lower := strings.ToLower(name)
		sensitive := slices.Contains([]string{"authorization", "proxy-authorization", "cookie", "x-api-key"}, lower)
		if sensitive && len(References(v.step.Request.Headers[name])) == 0 {
			v.warn(CodeSecret, v.path+".request.headers."+name,
				"do not write credentials in a scenario; they come from the environment")
		}
	}
}
