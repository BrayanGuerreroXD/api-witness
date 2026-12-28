package express

import (
	"math"
	"regexp"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var authName = regexp.MustCompile(`(?i)^((require|ensure|verify|check|is)_?)?(auth([A-Z_]\w*)?|authenticat\w*|authoriz\w*|jwt\w*|token|logged_?in|login|signed_?in|admin|role\w*|permission\w*)$|(?i)auth(enticate|orize|middleware|guard|required)?$|^protect$`)

var authLibs = []string{"passport.authenticate", "express-jwt", "express-oauth2-jwt-bearer", "express-basic-auth"}

var validationLibs = []string{"express-validator", "celebrate", "express-joi-validation", "express-openapi-validator", "express-json-validator-middleware"}

// run is what the functions of one operation were seen to do.
type run struct {
	a  *analysis
	op operation

	validations []validation
	reads       []read
	thrown      []thrown
	// preset is set when a middleware states the status of the response.
	preset bool
	// walked holds the errors each followed function raised, so that it is read
	// once per operation.
	walked   map[string]walkedBody
	followed int
	// cut is the earliest caller a recursion was cut at while the function
	// being read was walked.
	cut int
	// truncated is set while the function being read lies above something the
	// depth limit stopped at; tooDeep holds those, by function.
	truncated bool
	tooDeep   map[string]tooDeep
	reached   map[string]bool // functions that were read
}

// libraryStep reads a step that comes from a library or cannot be read.
func (r *run) libraryStep(s step, final bool) {
	a := r.a
	name := s.fn.text
	source := a.ref(s.fn.file, s.fn.node, "")
	for _, l := range authLibs {
		if strings.HasPrefix(name, l) {
			r.auth(s, strings.TrimSuffix(strings.SplitN(name, ".", 2)[0], "()"))
			return
		}
	}
	if r.celebrate(s) {
		return
	}
	if strings.HasPrefix(name, "celebrate.errors") {
		return
	}
	for _, l := range validationLibs {
		if strings.HasPrefix(name, l) {
			a.unsupported(l, "Validation by this library is not read.", r.op.id, source)
			return
		}
	}
	switch {
	case s.fn.kind == vUnknown:
		if authName.MatchString(shortName(name)) {
			r.auth(s, shortName(name))
		}
		a.unsupported(name, "This middleware or handler could not be read.", r.op.id, source)
	case final:
		a.unsupported(name, "The handler of this route belongs to a library.", r.op.id, source)
	case authName.MatchString(shortName(name)):
		r.auth(s, shortName(name))
	}
}

// shortName is the last identifier of an expression or library call.
func shortName(name string) string {
	if i := strings.Index(name, "("); i >= 0 {
		name = name[:i]
	}
	return name[strings.LastIndex(name, ".")+1:]
}

func (r *run) auth(s step, name string) {
	scheme := "unknown"
	text := strings.ToLower(name + " " + s.fn.node.Text())
	switch {
	case strings.Contains(text, "jwt") || strings.Contains(text, "bearer"):
		scheme = "bearer"
	case strings.Contains(text, "basic"):
		scheme = "basic"
	}
	r.a.fact(knowledge.KindAuth, r.op.id, name, knowledge.Value{Name: name, Scheme: scheme}, chain(s.applied))
}

// handle reads the chain of one operation and emits what it states.
func (a *analysis) handle(op operation, at knowledge.SourceRef) {
	r := &run{a: a, op: op, walked: map[string]walkedBody{}, tooDeep: map[string]tooDeep{}, reached: map[string]bool{},
		cut: math.MaxInt}
	if len(op.chain) == 0 {
		a.unsupported(op.id, "No handler of this route could be read.", op.id, at)
		return
	}
	for i, s := range op.chain {
		final := i == len(op.chain)-1
		if s.fn.kind != vFunc {
			r.libraryStep(s, final)
			continue
		}
		symbol := s.fn.text
		if symbol == "" {
			symbol = op.id
		}
		w := r.walk(s, symbol, final)
		if !final && authName.MatchString(shortName(symbol)) {
			r.auth(s, shortName(symbol))
		}
		r.respond(w, s, final)
	}
	r.reportDepth()
	r.failures()
	r.params()
}

// respond emits the statuses one function of the chain states.
func (r *run) respond(w *walker, s step, final bool) {
	a, id := r.a, r.op.id
	computed, pending, stated := false, false, len(w.responses) > 0
	for _, res := range w.responses {
		if res.computed {
			computed = true
			a.unsupported(w.symbol, "The status is computed at run time.", id, res.ref)
			continue
		}
		if res.status == 0 {
			continue
		}
		pending = pending || res.pending
		if res.pending && !final {
			r.preset = true
			a.unsupported(w.symbol, "A middleware sets the status before the handler answers.", id, res.ref)
		}
		condition, ok := namedCondition(res.status)
		if !ok {
			if !res.caught || res.status < 500 {
				a.unsupported(w.symbol, "A status without a named condition is not recorded.", id, res.ref)
			}
			continue
		}
		if !final && res.status >= 300 && res.status < 400 {
			a.unsupported(w.symbol, "A middleware may redirect before the handler runs.", id, res.ref)
			continue
		}
		evidence := chain(res.ref)
		if !final {
			evidence = chain(res.ref, s.applied)
		}
		r.outcome(condition, res.status, evidence)
	}
	if !final {
		return
	}
	for _, caught := range []bool{false, true} {
		for _, res := range w.responses {
			if res.status == 0 && res.caught == caught && !computed && !pending && !r.preset {
				r.defaultStatus(res)
				return
			}
		}
	}
	if !stated && len(r.thrown) == 0 && !w.forwarded {
		a.unsupported(w.symbol, "The response of this handler could not be read.", id, a.line(s.fn.file, s.fn.node, w.symbol))
	}
}

func (r *run) outcome(condition knowledge.Condition, status int, evidence []knowledge.Evidence) {
	r.a.fact(knowledge.KindOutcome, r.op.id, "", knowledge.Value{Condition: condition, Status: status}, evidence)
}

func (r *run) defaultStatus(res response) {
	for _, rule := range r.a.rules {
		if rule.ID != ruleDefaultStatus {
			continue
		}
		version := r.op.major
		if ok, err := matches(rule.VersionRange, version); err != nil || !ok {
			version = ""
		}
		r.outcome(knowledge.ConditionSuccess, rule.Status, []knowledge.Evidence{{Type: knowledge.EvidenceRule, Rule: &knowledge.RuleRef{
			ID: rule.ID, Framework: rule.Framework, VersionRange: rule.VersionRange, DetectedVersion: version,
			DocURL: rule.DocURL, Trigger: res.ref,
		}}})
	}
}

func namedCondition(status int) (knowledge.Condition, bool) {
	switch {
	case status >= 200 && status < 400:
		return knowledge.ConditionSuccess, true
	case status == 400 || status == 422:
		return knowledge.ConditionInvalidInput, true
	case status == 401:
		return knowledge.ConditionUnauthenticated, true
	case status == 403:
		return knowledge.ConditionForbidden, true
	case status == 404:
		return knowledge.ConditionNotFound, true
	case status == 409:
		return knowledge.ConditionConflict, true
	}
	return "", false
}
