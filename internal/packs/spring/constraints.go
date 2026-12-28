package spring

import (
	"slices"
	"strings"
	"unicode"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// knownConstraints maps a validation annotation to its neutral rule and the
// arguments it keeps.
var knownConstraints = map[string]struct {
	rule string
	args []string
}{
	"NotNull": {rule: "not_null"}, "NotBlank": {rule: "not_blank"}, "NotEmpty": {rule: "not_empty"},
	"Null": {rule: "null"}, "Email": {rule: "email", args: []string{"regexp"}},
	"Size": {rule: "size", args: []string{"min", "max"}}, "Length": {rule: "size", args: []string{"min", "max"}},
	"Min": {rule: "min", args: []string{"value"}}, "Max": {rule: "max", args: []string{"value"}},
	"DecimalMin": {rule: "decimal_min", args: []string{"value", "inclusive"}},
	"DecimalMax": {rule: "decimal_max", args: []string{"value", "inclusive"}},
	"Pattern":    {rule: "pattern", args: []string{"regexp", "flags"}},
	"Positive":   {rule: "positive"}, "PositiveOrZero": {rule: "positive_or_zero"},
	"Negative": {rule: "negative"}, "NegativeOrZero": {rule: "negative_or_zero"},
	"Past": {rule: "past"}, "PastOrPresent": {rule: "past_or_present"},
	"Future": {rule: "future"}, "FutureOrPresent": {rule: "future_or_present"},
	"Digits":     {rule: "digits", args: []string{"integer", "fraction"}},
	"AssertTrue": {rule: "assert_true"}, "AssertFalse": {rule: "assert_false"},
	"URL": {rule: "url"}, "UUID": {rule: "uuid"},
}

var validationPackages = []string{"jakarta.validation", "javax.validation", "org.hibernate.validator"}

// constrained is a field or parameter that may carry constraints.
type constrained struct {
	scope     *class
	anns      annotations
	operation string
	subject   string
	symbol    string
	decl      knowledge.SourceRef
	typ       *rtype
	typeNode  syntax.Node
}

func (a *analysis) validationImport(file, name string) (known, other bool) {
	from := a.importOf(file, name)
	if from == "" {
		return false, false
	}
	ok := slices.ContainsFunc(validationPackages, func(p string) bool { return strings.HasPrefix(from, p) })
	return ok, !ok
}

func (a *analysis) constraints(t constrained) {
	file := t.scope.file
	for _, an := range t.anns {
		if an.name == "Valid" || an.name == "Validated" {
			continue
		}
		known, is := knownConstraints[an.name]
		fromValidation, fromElsewhere := a.validationImport(file, an.name)
		custom := a.resolve(file, an.full)
		ref := a.ref(file, an.node, t.symbol)
		switch {
		case custom != nil:
			if custom.kind == kindAnnotation && custom.anns.has("Constraint") {
				a.constraint(t, knowledge.Value{Rule: snake(an.name)}, sourceEvidence(ref))
				a.unsupported(an.name, "A custom validator is recorded by name only.", t.operation, ref)
			}
		case an.name == "Range" && !fromElsewhere:
			for _, bound := range []string{"min", "max"} {
				if n, ok := an.args[bound]; ok {
					if v, _, ok := a.text(t.scope, n, 0); ok {
						a.constraint(t, knowledge.Value{Rule: bound, Args: map[string]string{"value": v}}, sourceEvidence(ref))
					}
				}
			}
		case is && !fromElsewhere:
			value := knowledge.Value{Rule: known.rule}
			for _, key := range known.args {
				n, ok := an.args[key]
				if !ok {
					continue
				}
				v, _, ok := a.text(t.scope, n, 0)
				if !ok {
					a.unsupported(t.symbol, "A constraint argument is not a constant.", t.operation, ref)
					continue
				}
				if value.Args == nil {
					value.Args = map[string]string{}
				}
				value.Args[key] = v
			}
			if _, grouped := an.args["groups"]; grouped {
				a.unsupported(t.symbol, "The constraint applies to validation groups only.", t.operation, ref)
			}
			a.constraint(t, value, sourceEvidence(ref))
		case fromValidation:
			a.unsupported(an.name, "This validation annotation is not read.", t.operation, ref)
		}
	}
	if strings.Contains(t.typeNode.Text(), "@") {
		a.unsupported(t.symbol, "Constraints on type arguments are not read.", t.operation, t.decl)
	}
	if t.typ.kind != typeEnum {
		return
	}
	if values, declared := a.enumOf(t.typ); values != nil {
		a.constraint(t, knowledge.Value{Rule: "enum", Enum: values}, chain(t.decl, declared)...)
	}
}

func (a *analysis) constraint(t constrained, value knowledge.Value, evidence ...knowledge.Evidence) {
	a.fact(knowledge.KindConstraint, t.operation, t.subject, value, evidence...)
}

func snake(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if unicode.IsUpper(r) && i > 0 && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			b.WriteByte('_')
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
