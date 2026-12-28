package nestjs

import (
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

var locations = map[string]string{"Param": "path", "Query": "query", "Headers": "header", "Body": "body"}

var parsePipes = map[string]string{
	"ParseIntPipe": "integer", "ParseFloatPipe": "number", "ParseBoolPipe": "boolean", "ParseUUIDPipe": "uuid",
	"ParseDatePipe": "datetime", "ParseEnumPipe": "string", "ParseArrayPipe": "array<string>",
}

// input is what the parameters of a handler say about its outcomes.
type input struct {
	pipes     []pipeUse // in the order they run
	ownsReply bool      // the handler writes the response itself
	passed    string    // the name of a response object it receives
}

// params reads the parameters of an operation.
func (a *analysis) params(r route, operation, path string) input {
	var in input
	file := r.method.owner.file
	symbol := r.method.symbol()
	for _, p := range r.method.node.Field("parameters").NamedChildren() {
		var decs decorators
		for _, d := range childrenOfKind(p, "decorator") {
			decs = append(decs, a.decorator(file, d))
		}
		ref := a.ref(file, p, symbol)
		d, ok := decs.find("Param", "Query", "Headers", "Body", "Res", "Response", "Next", "UploadedFile", "UploadedFiles")
		if !ok {
			a.customParam(file, decs, operation, ref)
			continue
		}
		switch d.name {
		case "Res", "Response", "Next":
			if v, _ := property(d.arg(0), "passthrough"); v.Text() == "true" {
				in.passed = p.Field("pattern").Text()
			} else {
				in.ownsReply = true
			}
		case "UploadedFile", "UploadedFiles":
			a.unsupported(symbol, "An uploaded file is not read.", operation, ref)
		default:
			a.param(r, p, d, operation, path, ref, &in)
		}
	}
	return in
}

// customParam reports a decorator of the project that reads the request.
func (a *analysis) customParam(file string, decs decorators, operation string, ref knowledge.SourceRef) {
	for _, d := range decs {
		if d.module != "" {
			continue
		}
		s, ok := a.idx.Resolve(file, d.name)
		if !ok {
			continue
		}
		text := s.Node.Text()
		if slices.ContainsFunc([]string{".body", ".query", ".params", ".headers"}, func(part string) bool {
			return strings.Contains(text, part)
		}) {
			a.unsupported(d.name, "A parameter filled by a custom decorator is not read.", operation, ref)
		}
	}
}

// pipesOf reads the pipes given to a parameter decorator.
func (a *analysis) pipesOf(file string, args []syntax.Node, ref knowledge.SourceRef) []component {
	var out []component
	for _, n := range args {
		out = append(out, a.component(file, n, nil, ref, 0))
	}
	return out
}

func (a *analysis) param(r route, p syntax.Node, d decorator, operation, path string, ref knowledge.SourceRef, in *input) {
	file, symbol := r.method.owner.file, r.method.symbol()
	location := locations[d.name]
	name, rest := "", d.args
	if len(d.args) > 0 {
		if v := a.text(file, d.args[0], nil, 0); v.known {
			name, rest = v.text, d.args[1:]
		}
	}
	decorated := a.ref(file, d.node, symbol)
	pipes := a.pipesOf(file, rest, decorated)
	t := a.typeOf(file, annotation(p.Field("type")), a.envOf(r), 0)
	parsed, parser, defaulted := "", component{}, false
	for _, c := range pipes {
		switch {
		case c.name == "DefaultValuePipe" || strings.HasPrefix(c.name, "DefaultValuePipe("):
			defaulted = true
		case c.module == "@nestjs/common" && parsePipes[c.name] != "":
			parsed, parser = c.name, c
		case c.module == "@nestjs/common" && c.name == "ValidationPipe":
		default:
			a.unsupported(symbol, "What the pipe "+c.name+" does is not read.", operation, decorated)
		}
	}
	if parsed != "" {
		in.pipes = append(in.pipes, pipeUse{parser, ruleParsePipe, ref})
		t = a.parsedType(file, parsed, parser, t)
	}
	if location == "body" {
		a.body(r, p, name, t, pipes, operation, ref, in)
		return
	}
	// The whole object of query, path or header values.
	if name == "" {
		a.wholeObject(r, location, t, pipes, operation, path, ref, in)
		return
	}
	required := location == "path"
	if parsed != "" {
		v, _ := property(parser.options, "optional")
		required = !defaulted && v.Text() != "true"
	}
	value := knowledge.Value{Location: location, Name: name, Type: a.neutral(t), Schema: a.schemaOf(t),
		Enum: enumOf(t), Required: &required}
	a.fact(knowledge.KindParameter, operation, location+"."+name, value, sourceEvidence(ref))
}

// parsedType is the type a built-in parse pipe turns a value into.
func (a *analysis) parsedType(file, name string, c component, declared *rtype) *rtype {
	switch name {
	case "ParseEnumPipe":
		return declared
	case "ParseArrayPipe":
		elem := scalar("string")
		if items, _ := property(c.options, "items"); !items.IsZero() {
			switch items.Text() {
			case "Number":
				elem = scalar("number")
			case "Boolean":
				elem = scalar("boolean")
			case "String":
			default:
				elem = a.typeOf(file, items, nil, 0)
			}
		}
		return &rtype{kind: knowledge.TypeArray, elem: elem}
	}
	return scalar(parsePipes[name])
}

// body emits the request body, or one field of it.
func (a *analysis) body(r route, p syntax.Node, name string, t *rtype, pipes []component, operation string,
	ref knowledge.SourceRef, in *input) {
	symbol := r.method.symbol()
	subject, shown := "body", "body"
	required := true
	if name != "" {
		subject, shown = "body."+name, name
		required = p.Kind() != "optional_parameter"
	}
	value := knowledge.Value{Location: "body", Name: shown, Type: a.neutral(t), Schema: a.schemaOf(t),
		Enum: enumOf(t), Required: &required}
	a.fact(knowledge.KindParameter, operation, subject, value, sourceEvidence(ref))
	a.schema(t, operation, ref, 0)
	if name != "" {
		return
	}
	if t.class == nil && t.elem == nil && t.external == "" && (t.kind == "object" || t.kind == typeUnknown) ||
		t.kind == knowledge.TypeMap {
		a.unsupported(symbol, "The body has no DTO class; its shape is not described.", operation, ref)
	}
	a.validated(r, t, pipes, operation, ref, in)
}

// wholeObject reads "@Query() filter: FilterDto".
func (a *analysis) wholeObject(r route, location string, t *rtype, pipes []component, operation, path string,
	ref knowledge.SourceRef, in *input) {
	symbol := r.method.symbol()
	switch {
	case location == "path":
		a.validated(r, t, pipes, operation, ref, in)
		for part := range strings.SplitSeq(path, "/") {
			name, ok := strings.CutPrefix(part, "{")
			if !ok {
				continue
			}
			name = strings.TrimSuffix(name, "}")
			required := true
			a.fact(knowledge.KindParameter, operation, "path."+name,
				knowledge.Value{Location: "path", Name: name, Type: "string", Required: &required}, sourceEvidence(ref))
		}
	case t.class == nil && t.external != "":
		a.externalType(t, operation, ref)
	case t.class == nil:
		if location == "query" {
			a.unsupported(symbol, "The handler takes the whole query; its parameters are not described.", operation, ref)
		}
	default:
		validated := a.validated(r, t, pipes, operation, ref, in)
		for _, p := range a.propsOf(t.class, t.args, operation, 0) {
			pt := a.propType(p)
			_, optional := validator(p.decs, "IsOptional")
			required := validated && !p.optional && !optional && p.node.Field("value").IsZero()
			subject := location + "." + p.name
			value := knowledge.Value{Location: location, Name: p.name, Type: a.neutral(pt), Schema: a.schemaOf(pt),
				Enum: enumOf(pt), Required: &required}
			decl := a.declRef(p)
			a.fact(knowledge.KindParameter, operation, subject, value, chain(append([]knowledge.SourceRef{ref, decl}, p.links...)...)...)
			a.constraints(constrained{file: p.owner.file, decs: p.decs, operation: operation, subject: subject,
				symbol: p.owner.name + "." + p.name, decl: decl, typ: pt, links: p.links})
		}
	}
}
