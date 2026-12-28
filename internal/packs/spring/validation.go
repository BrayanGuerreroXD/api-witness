package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// validated is a component whose method arguments are checked on each call.
type validated struct {
	class      *class
	methods    []string
	operations []string
}

// methodValidation notes a call that validates its arguments, which adds a
// failure that the outcomes do not show.
func (a *analysis) methodValidation(c *class, m *method, operation string) {
	if !c.anns.has("Validated") || operation == "" {
		return
	}
	checked := slices.ContainsFunc(m.params, func(p param) bool {
		return slices.ContainsFunc(p.anns, func(an annotation) bool {
			_, known := knownConstraints[an.name]
			custom := a.resolve(m.owner.file, an.full)
			// The body of a request is checked before the handler runs.
			body := p.anns.has("RequestBody") && (an.name == "Valid" || an.name == "Validated")
			return !body && (an.name == "Valid" || known || custom != nil && custom.anns.has("Constraint"))
		})
	})
	if !checked {
		return
	}
	i := slices.IndexFunc(a.validated, func(v *validated) bool { return v.class == c })
	if i < 0 {
		i = len(a.validated)
		a.validated = append(a.validated, &validated{class: c})
	}
	v := a.validated[i]
	if !slices.Contains(v.methods, m.name) {
		v.methods = append(v.methods, m.name)
	}
	if !slices.Contains(v.operations, operation) {
		v.operations = append(v.operations, operation)
	}
}

// validationGaps reports each validated component once.
func (a *analysis) validationGaps() {
	for _, v := range a.validated {
		slices.Sort(v.methods)
		symbol := a.typeName(v.class)
		source := a.ref(v.class.file, v.class.node.Field("name"), v.class.short)
		message := "Arguments are validated when these methods are called, and the failure is not recorded: " +
			strings.Join(v.methods, ", ") + "."
		for _, operation := range v.operations {
			a.gap(knowledge.GapUnsupportedSyntax, symbol, message, operation, source)
		}
	}
}
