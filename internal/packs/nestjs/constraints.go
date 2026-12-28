package nestjs

import (
	"slices"
	"strings"
	"unicode"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const validatorPackage = "class-validator"

// validators maps a class-validator decorator to its neutral rules and the
// position of the argument each keeps; -1 keeps none.
var validators = map[string][]struct {
	rule, key string
	at        int
}{
	"IsNotEmpty": {{rule: "not_empty", at: -1}}, "ArrayNotEmpty": {{rule: "not_empty", at: -1}},
	"IsDefined": {{rule: "not_null", at: -1}}, "IsEmail": {{rule: "email", at: -1}},
	"MinLength": {{"min_length", "value", 0}}, "MaxLength": {{"max_length", "value", 0}},
	"Length":       {{"min_length", "value", 0}, {"max_length", "value", 1}},
	"ArrayMinSize": {{"min_length", "value", 0}}, "ArrayMaxSize": {{"max_length", "value", 0}},
	"Min": {{"min", "value", 0}}, "Max": {{"max", "value", 0}},
	"IsPositive": {{rule: "positive", at: -1}}, "IsNegative": {{rule: "negative", at: -1}},
	"IsUUID": {{rule: "uuid", at: -1}}, "IsUrl": {{rule: "url", at: -1}}, "IsURL": {{rule: "url", at: -1}},
	"Matches": {{"pattern", "regexp", 0}}, "IsEnum": {{rule: "enum", at: -1}}, "IsIn": {{rule: "enum", at: -1}},
}

// typeOnly state a type or how to validate, not a rule on the value.
var typeOnly = []string{
	"IsString", "IsInt", "IsArray", "IsBoolean", "IsNumber", "IsObject", "IsDate", "IsDateString", "IsISO8601",
	"IsOptional", "ValidateNested", "Allow",
}

func find(d decorators, module, name string) (decorator, bool) {
	i := slices.IndexFunc(d, func(x decorator) bool { return x.module == module && x.name == name })
	if i < 0 {
		return decorator{}, false
	}
	return d[i], true
}

func validator(d decorators, name string) (decorator, bool) { return find(d, validatorPackage, name) }

// constrained is a field or parameter that may carry constraints.
type constrained struct {
	file                       string
	decs                       decorators
	operation, subject, symbol string
	decl                       knowledge.SourceRef
	typ                        *rtype
	links                      []knowledge.SourceRef
}

// custom reports a project decorator that validates.
func (a *analysis) custom(file string, d decorator) bool {
	if d.module != "" {
		return false
	}
	at, body, ok := a.function(file, d.name)
	if !ok {
		return false
	}
	found := false
	visit(body, func(n syntax.Node) bool {
		if n.Kind() == "call_expression" {
			module, _ := a.origin(at, n.Field("function").Text())
			found = found || module == validatorPackage
		}
		return !found
	})
	return found
}

func (a *analysis) constraints(c constrained) {
	emit := func(v knowledge.Value, links ...knowledge.SourceRef) {
		a.fact(knowledge.KindConstraint, c.operation, c.subject, v, chain(append(links, c.links...)...)...)
	}
	if _, conditional := validator(c.decs, "ValidateIf"); conditional {
		a.unsupported(c.symbol, "Its constraints apply only under a condition; none is recorded.", c.operation, c.decl)
		return
	}
	enumerated := false
	for _, d := range c.decs {
		ref := a.ref(c.file, d.node, c.symbol)
		if a.custom(c.file, d) {
			emit(knowledge.Value{Rule: snake(d.name)}, ref)
			a.unsupported(d.name, "A custom validator is recorded by name only.", c.operation, ref)
			continue
		}
		if d.module == validatorPackage && d.name == "Validate" {
			emit(knowledge.Value{Rule: snake(d.arg(0).Text())}, ref)
			a.unsupported(d.arg(0).Text(), "A custom validator is recorded by name only.", c.operation, ref)
			continue
		}
		if d.module != validatorPackage || slices.Contains(typeOnly, d.name) {
			continue
		}
		rules, known := validators[d.name]
		if !known {
			a.unsupported(d.name, "This validation decorator is not read.", c.operation, ref)
			continue
		}
		options := d.arg(len(d.args) - 1)
		if options.Kind() == "object" {
			if groups, _ := property(options, "groups"); !groups.IsZero() {
				a.unsupported(c.symbol, "The constraint applies to validation groups only.", c.operation, ref)
				continue
			}
			if each, _ := property(options, "each"); each.Text() == "true" && d.name != "IsEnum" && d.name != "IsIn" {
				a.unsupported(c.symbol, "Constraints on each element are not recorded.", c.operation, ref)
				continue
			}
		}
		for _, r := range rules {
			switch {
			case r.rule == "enum":
				values, declared := a.allowed(c, d)
				if values == nil {
					a.unsupported(c.symbol, "The allowed values cannot be read.", c.operation, ref)
					continue
				}
				enumerated = true
				emit(knowledge.Value{Rule: r.rule, Enum: values}, ref, declared)
			case r.at < 0:
				emit(knowledge.Value{Rule: r.rule}, ref)
			default:
				n := d.arg(r.at)
				text := n.Text()
				if n.Kind() != "regex" {
					v := a.text(c.file, n, nil, 0)
					if !v.known || v.setting != "" {
						a.unsupported(c.symbol, "A constraint argument is not a constant.", c.operation, ref)
						continue
					}
					text = v.text
				}
				emit(knowledge.Value{Rule: r.rule, Args: map[string]string{r.key: text}}, ref)
			}
		}
	}
	// A type that is an enum restricts the value without a decorator. A
	// parameter typed with an enum is not converted or checked.
	t := c.typ
	if t.kind == knowledge.TypeArray {
		t = t.elem
	}
	if c.operation == "" && !enumerated && t.kind == typeEnum {
		emit(knowledge.Value{Rule: "enum", Enum: t.enum}, c.decl, t.enumRef)
	}
}

// allowed reads the values of @IsEnum or @IsIn and where they are declared.
func (a *analysis) allowed(c constrained, d decorator) ([]string, knowledge.SourceRef) {
	n, file := unwrap(d.arg(0)), c.file
	if d.name == "IsEnum" {
		t := a.typeOf(file, n, nil, 0)
		return t.enum, t.enumRef
	}
	if n.Kind() == "identifier" {
		if at, v, ok := a.constant(file, n.Text()); ok {
			n, file = unwrap(v), at
		}
	}
	if n.Kind() != "array" {
		return nil, knowledge.SourceRef{}
	}
	var out []string
	for _, e := range n.NamedChildren() {
		v := a.text(file, e, nil, 0)
		if !v.known {
			return nil, knowledge.SourceRef{}
		}
		out = append(out, v.text)
	}
	return out, knowledge.SourceRef{}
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
