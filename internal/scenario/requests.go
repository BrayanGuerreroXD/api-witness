package scenario

import (
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

var pathParameter = regexp.MustCompile(`\{([^{}/]+)\}`)

func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// operation checks that the operation exists and that the request matches it.
func (v *validator) operation() {
	facts := v.facts.OperationFacts(v.step.Operation)
	exists := slices.ContainsFunc(facts, func(f knowledge.Fact) bool { return f.Kind == knowledge.KindOperation })
	if !exists {
		v.fail(CodeUnknownOperation, v.path+".operation", "the project has no operation %q", v.step.Operation)
	}
	request := v.step.Request
	v.references(request.Path, v.path+".request.path")
	v.references(request.Query, v.path+".request.query")
	v.references(request.Headers, v.path+".request.headers")
	v.references(request.Body, v.path+".request.body")
	v.pathParameters()
	if !exists {
		return
	}
	v.parameters(facts, "path", request.Path)
	v.parameters(facts, "query", request.Query)
	headers := map[string]any{}
	for name, value := range request.Headers {
		headers[name] = value
	}
	v.parameters(facts, "header", headers)
	v.body(facts)
}

// pathParameters compares request.path with the {names} of the operation.
func (v *validator) pathParameters() {
	var names []string
	for _, m := range pathParameter.FindAllStringSubmatch(v.step.Operation, -1) {
		names = append(names, m[1])
		if _, ok := v.step.Request.Path[m[1]]; !ok {
			v.fail(CodePathParameter, v.path+".request", "request.path has no value for {%s}", m[1])
		}
	}
	for _, name := range sortedKeys(v.step.Request.Path) {
		if !slices.Contains(names, name) {
			v.fail(CodePathParameter, v.path+".request.path."+name, "the operation has no path parameter %q", name)
		}
	}
}

// parameters checks the values of one location against the parameter facts.
func (v *validator) parameters(facts []knowledge.Fact, location string, given map[string]any) {
	declared := map[string]knowledge.Fact{}
	for _, f := range facts {
		if f.Kind == knowledge.KindParameter && f.Value.Location == location {
			name := f.Value.Name
			if location == "header" {
				name = strings.ToLower(name)
			}
			declared[name] = f
		}
	}
	found := map[string]bool{}
	for _, key := range sortedKeys(given) {
		name, path := key, v.path+".request."+location+"."+key
		if location == "header" {
			name, path = strings.ToLower(key), v.path+".request.headers."+key
		}
		f, ok := declared[name]
		if !ok {
			// Clients send many headers no code declares, and missing path
			// parameter facts are covered by the operation's own path.
			if location == "query" {
				v.fail(CodeUnknownField, path, "the operation declares no query parameter %q", key)
			}
			continue
		}
		found[name] = true
		var rules []knowledge.Fact
		for _, c := range facts {
			if c.Kind == knowledge.KindConstraint && (c.Subject == location+"."+f.Value.Name || c.Subject == f.Value.Name) {
				rules = append(rules, c)
			}
		}
		v.constraints(given[key], path, rules)
	}
	for _, name := range sortedKeys(declared) {
		required := declared[name].Value.Required
		if location != "path" && !found[name] && required != nil && *required {
			v.broken(v.path+".request", "required "+location+" parameter "+declared[name].Value.Name+" is missing")
		}
	}
}

// broken reports a value that breaks a rule, which is right only for a step
// that expects invalid input (SC-15).
func (v *validator) broken(path, message string) {
	if v.condition != knowledge.ConditionInvalidInput {
		v.fail(CodeConstraint, path, "%s; only a step with condition invalid_input may do this", message)
	}
}

func (v *validator) body(facts []knowledge.Fact) {
	path := v.path + ".request.body"
	typ := ""
	var required bool
	for _, f := range facts {
		if f.Kind == knowledge.KindParameter && f.Value.Location == "body" {
			typ, required = valueType(f.Value), f.Value.Required != nil && *f.Value.Required
		}
	}
	body := v.step.Request.Body
	switch {
	case body == nil && required:
		v.broken(v.path+".request", "the required request body is missing")
	case body != nil && typ == "":
		v.warn(CodeUnknownField, path, "nothing is known about a request body of this operation")
	case body != nil:
		v.value(body, path, typ, 0)
	}
}

// value checks one part of a request body against its type.
func (v *validator) value(value any, path, typ string, depth int) {
	t, err := knowledge.ParseType(typ)
	if err != nil || depth > maxDepth {
		return
	}
	switch list := value.(type) {
	case []any:
		if t.Kind == knowledge.TypeArray {
			for _, item := range list {
				v.value(item, path, t.Elem.String(), depth+1)
			}
		}
	case map[string]any:
		if t.Kind == knowledge.TypeMap {
			for _, key := range sortedKeys(list) {
				v.value(list[key], path+"."+key, t.Elem.String(), depth+1)
			}
		}
		if t.Kind == knowledge.TypeRef {
			v.object(list, path, t.Ref, depth)
		}
	}
}

func (v *validator) object(object map[string]any, path, schema string, depth int) {
	facts := v.facts.SchemaFacts(schema)
	fields := map[string]knowledge.Fact{}
	for _, f := range facts {
		if f.Kind == knowledge.KindSchemaField {
			fields[fieldName(f)] = f
		}
	}
	if len(fields) == 0 {
		return
	}
	for _, key := range sortedKeys(object) {
		f, ok := fields[key]
		if !ok {
			message := "schema " + schema + " has no field " + key
			if v.condition == knowledge.ConditionInvalidInput {
				v.warn(CodeUnknownField, path+"."+key, "%s", message)
			} else {
				v.fail(CodeUnknownField, path+"."+key, "%s", message)
			}
			continue
		}
		var rules []knowledge.Fact
		for _, c := range facts {
			if c.Kind == knowledge.KindConstraint && fieldName(c) == key {
				rules = append(rules, c)
			}
		}
		v.constraints(object[key], path+"."+key, rules)
		v.value(object[key], path+"."+key, valueType(f.Value), depth+1)
	}
	for _, name := range sortedKeys(fields) {
		required := fields[name].Value.Required
		if _, given := object[name]; !given && required != nil && *required {
			v.broken(path, "required field "+name+" is missing")
		}
	}
}

// constraints checks a value written in the file. Values with references are
// known only when the scenario runs.
func (v *validator) constraints(value any, path string, rules []knowledge.Fact) {
	if len(References(value)) > 0 {
		return
	}
	for _, rule := range rules {
		if why := breaks(value, rule.Value); why != "" {
			v.broken(path, why+" (rule "+rule.Value.Rule+")")
		}
	}
}

// numberValue reads a value as a number, including one written as text.
func numberValue(value any) (json.Number, bool) {
	switch n := value.(type) {
	case json.Number:
		return n, true
	case string:
		return json.Number(n), jsonNumber.MatchString(n)
	}
	return "", false
}
