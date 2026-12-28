package contract

import (
	"maps"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/getkin/kin-openapi/openapi3"
)

// idSuffix keeps the id of a contract fact apart from that of the code fact
// that says the same thing.
const idSuffix = "@contract"

// builder turns a loaded document into facts.
type builder struct {
	file  string
	src   *sources
	doc   *openapi3.T
	facts []knowledge.Fact
	notes []Note
	seen  map[string]bool // fact ids
	names map[loc]string  // schema names by the node that defines them
	taken map[string]loc  // the node behind each name
	done  map[loc]bool    // schemas whose fields are emitted
}

func newBuilder(file string, src *sources) *builder {
	return &builder{file: file, src: src, seen: map[string]bool{}, names: map[loc]string{},
		taken: map[string]loc{}, done: map[loc]bool{}}
}

func (b *builder) fact(kind knowledge.FactKind, operation, subject string, value knowledge.Value, at loc) {
	id := knowledge.FactID(kind, operation, subject, value) + idSuffix
	if b.seen[id] {
		return
	}
	b.seen[id] = true
	b.facts = append(b.facts, knowledge.Fact{ID: id, Kind: kind, Operation: operation, Subject: subject,
		Value: value, Evidence: b.src.evidence(at)})
}

func (b *builder) note(at loc, message string) {
	b.notes = append(b.notes, Note{File: at.file, Pointer: at.pointer, Message: message})
}

func (b *builder) document(doc *openapi3.T) {
	b.doc = doc
	if doc.Paths == nil {
		return
	}
	root := loc{file: b.file}
	base := b.basePath(doc.Servers, root.child("servers"), "")
	items := doc.Paths.Map()
	for _, route := range slices.Sorted(maps.Keys(items)) {
		item := items[route]
		if item == nil {
			continue
		}
		at := b.src.target(root.child("paths", route))
		prefix := b.basePath(item.Servers, at.child("servers"), base)
		operations := item.Operations()
		for _, method := range slices.Sorted(maps.Keys(operations)) {
			op := operations[method]
			opAt := at.child(strings.ToLower(method))
			full := prefix
			if op.Servers != nil {
				full = b.basePath(*op.Servers, opAt.child("servers"), prefix)
			}
			b.operation(method, joinPath(full, route), item, op, at, opAt)
		}
	}
}

// basePath is the path the servers add to every route. It is fallback when
// none are listed, and "" when they do not state one plain path.
func (b *builder) basePath(servers openapi3.Servers, at loc, fallback string) string {
	if len(servers) == 0 {
		return fallback
	}
	var found []string
	for i, server := range servers {
		if server == nil {
			continue
		}
		raw := server.URL
		if _, after, ok := strings.Cut(raw, "://"); ok {
			_, rest, _ := strings.Cut(after, "/")
			raw = "/" + rest
		} else if rest, ok := strings.CutPrefix(raw, "{"); ok {
			// A variable that stands for the scheme and host.
			_, rest, _ = strings.Cut(rest, "}")
			raw = rest
		}
		u, err := url.Parse(raw)
		if err != nil || strings.ContainsAny(raw, "{}") {
			b.note(at.child(strconv.Itoa(i)), "The server URL "+strconv.Quote(server.URL)+
				" has no plain path; no base path is added.")
			return ""
		}
		p := strings.Trim(u.Path, "/")
		if p != "" {
			p = "/" + p
		}
		if !slices.Contains(found, p) {
			found = append(found, p)
		}
	}
	if len(found) != 1 {
		b.note(at, "The servers state different base paths; no base path is added.")
		return ""
	}
	return found[0]
}

func joinPath(base, route string) string {
	return base + "/" + strings.TrimPrefix(route, "/")
}

func (b *builder) operation(method, path string, item *openapi3.PathItem, op *openapi3.Operation, itemAt, at loc) {
	id := knowledge.OperationID(method, path)
	b.fact(knowledge.KindOperation, id, "", knowledge.Value{Method: method, Path: path}, at)

	// Parameters of the operation replace those of the path with one name.
	seen := map[string]bool{}
	for _, list := range []struct {
		params openapi3.Parameters
		at     loc
	}{{op.Parameters, at.child("parameters")}, {item.Parameters, itemAt.child("parameters")}} {
		for i, ref := range list.params {
			if ref == nil || ref.Value == nil || ref.Value.Name == "" {
				continue
			}
			p := ref.Value
			subject := p.In + "." + p.Name
			if !seen[subject] {
				seen[subject] = true
				b.parameter(id, subject, p, b.src.target(list.at.child(strconv.Itoa(i))))
			}
		}
	}
	if op.RequestBody != nil && op.RequestBody.Value != nil {
		b.requestBody(id, op.RequestBody.Value, b.src.target(at.child("requestBody")))
	}
	b.responses(id, op, at.child("responses"))
	b.auth(id, op, at)
}

func (b *builder) parameter(id, subject string, p *openapi3.Parameter, at loc) {
	required := p.Required || p.In == openapi3.ParameterInPath
	value := knowledge.Value{Location: p.In, Name: p.Name, Required: &required, Type: "unknown"}
	var t typed
	if p.Schema != nil {
		t = b.typeOf(p.Schema, at.child("schema"), inlineName(id, subject), 0)
		value.Type, value.Schema, value.Enum = t.name, t.ref, t.enum
	}
	b.fact(knowledge.KindParameter, id, subject, value, at)
	if t.schema != nil {
		b.constraints(id, subject, t)
	}
}

func (b *builder) requestBody(id string, body *openapi3.RequestBody, at loc) {
	mediaType, media := jsonMedia(body.Content)
	if media == nil || media.Schema == nil {
		return
	}
	t := b.typeOf(media.Schema, at.child("content", mediaType, "schema"), inlineName(id, "request"), 0)
	required := body.Required
	b.fact(knowledge.KindParameter, id, "body", knowledge.Value{Location: "body", Name: "body",
		Type: t.name, Schema: t.ref, Required: &required}, at)
}

// jsonMedia picks the JSON content, or else the first by name.
func jsonMedia(content openapi3.Content) (string, *openapi3.MediaType) {
	keys := slices.Sorted(maps.Keys(content))
	for _, k := range keys {
		if strings.Contains(k, "json") {
			return k, content[k]
		}
	}
	if len(keys) == 0 {
		return "", nil
	}
	return keys[0], content[keys[0]]
}

// condition names the situation of a status, false for those without one.
func condition(status int) (knowledge.Condition, bool) {
	switch {
	case status >= 200 && status < 300:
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

func (b *builder) responses(id string, op *openapi3.Operation, at loc) {
	if op.Responses == nil {
		return
	}
	responses := op.Responses.Map()
	described := false
	for _, code := range slices.Sorted(maps.Keys(responses)) {
		status, err := strconv.Atoi(code)
		if err != nil {
			continue // "default" and ranges name no status
		}
		c, ok := condition(status)
		if !ok {
			continue
		}
		respAt := b.src.target(at.child(code))
		b.fact(knowledge.KindOutcome, id, "", knowledge.Value{Condition: c, Status: status}, respAt)
		ref := responses[code]
		if c != knowledge.ConditionSuccess || described || ref == nil || ref.Value == nil {
			continue
		}
		mediaType, media := jsonMedia(ref.Value.Content)
		if media == nil || media.Schema == nil {
			continue
		}
		described = true
		schemaAt := respAt.child("content", mediaType, "schema")
		t := b.typeOf(media.Schema, schemaAt, inlineName(id, "response"), 0)
		b.fact(knowledge.KindResponseSchema, id, "", knowledge.Value{Condition: c, Type: t.name,
			Schema: t.ref, Enum: t.enum}, schemaAt)
	}
}

// auth records that an operation requires a scheme. An empty requirement among
// the alternatives makes it optional.
func (b *builder) auth(id string, op *openapi3.Operation, at loc) {
	requirements, from := b.doc.Security, loc{file: b.file}.child("security")
	if op.Security != nil {
		requirements, from = *op.Security, at.child("security")
	}
	if len(requirements) == 0 || slices.ContainsFunc(requirements, func(r openapi3.SecurityRequirement) bool { return len(r) == 0 }) {
		return
	}
	names := slices.Sorted(maps.Keys(requirements[0]))
	scheme := names[0]
	if b.doc.Components != nil {
		if ref := b.doc.Components.SecuritySchemes[scheme]; ref != nil && ref.Value != nil {
			scheme = ref.Value.Type
			if ref.Value.Type == "http" && ref.Value.Scheme != "" {
				scheme = strings.ToLower(ref.Value.Scheme)
			}
		}
	}
	b.fact(knowledge.KindAuth, id, "", knowledge.Value{Scheme: scheme}, from)
}
