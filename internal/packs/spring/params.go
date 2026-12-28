package spring

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// injectedTypes are filled in by the framework and are not part of a request.
var injectedTypes = []string{
	"HttpServletRequest", "HttpServletResponse", "ServletRequest", "ServletResponse", "ServerWebExchange",
	"ServerHttpRequest", "ServerHttpResponse", "Principal", "Authentication", "BindingResult", "Errors",
	"Locale", "TimeZone", "ZoneId", "UriComponentsBuilder", "ServletUriComponentsBuilder", "Model",
	"ModelMap", "RedirectAttributes", "HttpSession", "WebSession", "WebRequest", "NativeWebRequest",
	"SessionStatus", "OutputStream", "Writer", "Jwt", "JwtAuthenticationToken", "OAuth2User", "OidcUser",
}

// plainAnnotations say nothing about where a parameter comes from.
var plainAnnotations = []string{
	"Valid", "Validated", "NonNull", "Nullable", "Parameter", "ApiParam", "Schema", "DateTimeFormat",
	"NumberFormat", "Deprecated", "SuppressWarnings", "JsonFormat",
}

var skippedAnnotations = []string{"AuthenticationPrincipal", "CurrentSecurityContext", "Value", "Autowired", "RequestAttribute", "SessionAttribute"}

var locations = []struct{ annotation, location string }{
	{"PathVariable", "path"}, {"RequestParam", "query"}, {"RequestHeader", "header"}, {"RequestBody", "body"},
}

// body is what is known about the request body of a handler.
type body struct {
	valid     knowledge.SourceRef // the line of @Valid or @Validated
	collected bool                // validation errors are handed to the handler
}

// params reads the parameters of an operation.
func (a *analysis) params(e endpoint, operation string) body {
	var out body
	for i, p := range e.method.params {
		owner, anns := e.method, p.anns
		if e.declared != e.method && i < len(e.declared.params) {
			other := e.declared.params[i]
			if len(p.anns) == 0 {
				owner, p = e.declared, other
			}
			anns = append(append(annotations{}, anns...), other.anns...)
		}
		typeName := simpleName(p.typ.Text())
		if typeName == "BindingResult" || typeName == "Errors" {
			out.collected = true
		}
		a.param(e.controller, owner, p, anns, operation, &out)
	}
	return out
}

func (a *analysis) param(controller *class, m *method, p param, anns annotations, operation string, out *body) {
	scope := m.owner
	symbol := m.symbol()
	ref := a.ref(scope.file, p.node, symbol)
	unsupported := func(message string) { a.unsupported(symbol, message, operation, ref) }
	t := a.typeOf(scope, p.typ, a.envOf(controller, scope), 0)
	location, source := "", annotation{}
	for _, l := range locations {
		if an, ok := anns.find(l.annotation); ok {
			location, source = l.location, an
			break
		}
	}
	if location == "" {
		switch {
		case anns.has(skippedAnnotations...) || slices.Contains(injectedTypes, t.external):
			return
		case t.external == "Pageable" || t.external == "Sort":
			a.externalGap(t, operation)
			return
		}
		for _, an := range anns {
			if _, known := knownConstraints[an.name]; !known && !slices.Contains(plainAnnotations, an.name) {
				unsupported("A parameter filled by a custom argument resolver is not read.")
				return
			}
		}
		isEnum := t.kind == typeEnum
		if !isEnum && (t.class != nil || t.external != "" || t.kind == knowledge.TypeMap || t.kind == "object") {
			unsupported("A parameter without a binding annotation is not read.")
			return
		}
		location = "query"
	}
	name := p.name
	if n, ok := source.arg("value", "name"); ok {
		if s, _, ok := a.text(scope, n, 0); ok {
			name = s
		}
	}
	required := location == "body" || location == "path" || source.name != ""
	if n, ok := source.args["required"]; ok && n.Text() == "false" {
		required = false
	}
	if _, ok := source.args["defaultValue"]; ok || simpleName(p.typ.Text()) == "Optional" || anns.has("Nullable") {
		required = false
	}
	subject := location + "." + name
	if location == "body" {
		name, subject = "body", "body"
		for _, an := range anns {
			if an.name == "Valid" || an.name == "Validated" {
				out.valid = a.ref(scope.file, an.node, symbol)
			}
		}
	} else if t.kind == knowledge.TypeMap || t.kind == "binary" || t.class != nil && t.class.kind != reader.KindEnum {
		unsupported("This parameter binds several values or a file; it is not read.")
		return
	}
	value := knowledge.Value{Location: location, Name: name, Type: a.neutral(t), Schema: a.schemaOf(t), Required: &required}
	value.Enum, _ = a.enumOf(t)
	_, _, wrapped := a.settingsOf(controller.file)
	wrapped = wrapped && location == "body"
	if wrapped {
		// The body holds the schema under a root element, so it is not the schema.
		value.Type, value.Schema = "object", ""
		unsupported("The request body is wrapped in a root element; its shape is not described.")
	}
	a.fact(knowledge.KindParameter, operation, subject, value, sourceEvidence(ref))
	if location == "body" {
		a.schema(t, operation, 0)
		return
	}
	a.constraints(constrained{
		scope: scope, anns: anns, operation: operation, subject: subject, symbol: symbol, decl: ref,
		typ: t, typeNode: p.typ,
	})
}

// envOf binds the type parameters of a base controller to the arguments the
// controller gives it.
func (a *analysis) envOf(controller, owner *class) map[string]*rtype {
	env := map[string]*rtype{}
	for c, depth := controller, 0; c != nil && c != owner && depth < maxTypeDepth; depth++ {
		var next *class
		for _, s := range c.supers {
			t := a.typeOf(c, s, env, 0)
			if t.class == nil || next != nil && t.class != owner {
				continue
			}
			next = t.class
			bound := map[string]*rtype{}
			for i, p := range t.class.params {
				if i < len(t.args) {
					bound[p] = t.args[i]
				}
			}
			env = bound
		}
		c = next
	}
	return env
}
