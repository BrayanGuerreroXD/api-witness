package nestjs

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// configSource is an object that ConfigService reads keys from.
type configSource struct {
	namespace string // of registerAs; empty for a factory listed in "load"
	file      string
	object    syntax.Node
}

// configSources finds the factories of the project: those of registerAs and
// those that ConfigModule.forRoot loads.
func (a *analysis) configSources() []configSource {
	if a.configs != nil {
		return a.configs
	}
	a.configs = []configSource{}
	add := func(namespace, file string, factory syntax.Node) {
		if object := returned(factory); !object.IsZero() && object.Kind() == "object" {
			a.configs = append(a.configs, configSource{namespace, file, object})
		}
	}
	a.eachCall(func(file string, n syntax.Node) {
		fn, args := callee(n), arguments(n)
		if module, name := a.origin(file, fn.Text()); module == "@nestjs/config" && name == "registerAs" && len(args) == 2 {
			if v := a.text(file, args[0], nil, 0); v.known {
				add(v.text, file, args[1])
			}
			return
		}
		if module, name := a.origin(file, fn.Field("object").Text()); module != "@nestjs/config" || name != "ConfigModule" ||
			len(args) == 0 {
			return
		}
		load, _ := property(args[0], "load")
		for _, f := range load.NamedChildren() {
			if at, body, ok := a.function(file, f.Text()); ok {
				add("", at, body.Parent())
			}
		}
		if schema, _ := property(args[0], "validationSchema"); !schema.IsZero() {
			a.joiDefaults(file, schema)
		}
	})
	return a.configs
}

// eachCall visits the calls of the project outside test code.
func (a *analysis) eachCall(fn func(string, syntax.Node)) {
	for _, file := range a.idx.Files() {
		f, ok := a.idx.File(file)
		if !ok || f.Tree == nil || f.Language != syntax.TypeScript || isTestFile(file) {
			continue
		}
		visit(f.Tree.Root(), func(n syntax.Node) bool {
			if n.Kind() == "call_expression" {
				fn(file, n)
			}
			return true
		})
	}
}

// returned is the value a factory function returns.
func returned(factory syntax.Node) syntax.Node {
	body := factory.Field("body")
	if body.Kind() != "statement_block" {
		return unwrap(body)
	}
	values := returns(body)
	if len(values) != 1 {
		return syntax.Node{}
	}
	return values[0]
}

// joiDefaults reads "KEY: Joi.string().default('value')".
func (a *analysis) joiDefaults(file string, schema syntax.Node) {
	visit(schema, func(n syntax.Node) bool {
		if n.Kind() != "pair" {
			return true
		}
		key := unquote(n.Field("key").Text())
		for call := n.Field("value"); call.Kind() == "call_expression"; call = callee(call).Field("object") {
			if args := arguments(call); callee(call).Field("property").Text() == "default" && len(args) == 1 {
				a.schemaDefaults[key] = configSource{file: file, object: args[0]}
			}
		}
		return false
	})
}

// classDefault reads the default of a validated class of environment variables.
func (a *analysis) classDefault(key string) (configSource, bool) {
	for _, c := range a.ordered {
		for _, m := range a.members(c, "public_field_definition") {
			if m.name != key || m.node.Field("value").IsZero() {
				continue
			}
			for _, d := range m.decorators {
				if d.module == validatorPackage {
					return configSource{file: c.file, object: m.node.Field("value")}, true
				}
			}
		}
	}
	return configSource{}, false
}

// configured computes what ConfigService answers for a key. found is false when
// the project does not say.
func (a *analysis) configured(key string, depth int) (value, bool) {
	sources := a.configSources()
	parts := strings.Split(key, ".")
	for _, s := range sources {
		path := parts
		if s.namespace != "" {
			if parts[0] != s.namespace || len(parts) == 1 {
				continue
			}
			path = parts[1:]
		}
		object, file := s.object, s.file
		for i, part := range path {
			next, _ := property(object, part)
			if next.IsZero() {
				break
			}
			if i == len(path)-1 {
				return a.text(file, next, nil, depth+1), true
			}
			object = unwrap(next)
		}
	}
	s, ok := a.schemaDefaults[key]
	if !ok {
		s, ok = a.classDefault(key)
	}
	if !ok {
		return value{}, false
	}
	v := a.text(s.file, s.object, nil, depth+1)
	v.setting = key
	return v, true
}
