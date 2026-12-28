package contract

import (
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// idSuffix keeps the id of a contract fact apart from that of the code fact
// that says the same thing.
const idSuffix = "@contract"

// builder turns a loaded document into facts.
type builder struct {
	file  string
	src   *sources
	root  map[string]any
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

func (b *builder) document() {
	root := loc{file: b.file}
	b.root, _ = b.object(root)
	base := b.basePath(list(b.root, "servers"), root.child("servers"), "")
	items, _ := b.object(root.child("paths"))
	for _, route := range keys(items) {
		if !strings.HasPrefix(route, "/") {
			continue
		}
		item, at := b.object(root.child("paths", route))
		prefix := b.basePath(list(item, "servers"), at.child("servers"), base)
		for _, method := range methods {
			op, opAt := b.object(at.child(method))
			if op == nil {
				continue
			}
			full := b.basePath(list(op, "servers"), opAt.child("servers"), prefix)
			b.operation(strings.ToUpper(method), joinPath(full, route), item, op, at, opAt)
		}
	}
}

// methods are the keys of a path item that are operations.
var methods = []string{"delete", "get", "head", "options", "patch", "post", "put", "trace"}

// basePath is the path the servers add to every route. It is fallback when
// none are listed, and "" when they do not state one plain path.
func (b *builder) basePath(servers []any, at loc, fallback string) string {
	if len(servers) == 0 {
		return fallback
	}
	var found []string
	for i, entry := range servers {
		server, ok := entry.(map[string]any)
		if !ok {
			continue
		}
		address := text(server, "url")
		raw := address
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
			b.note(at.child(strconv.Itoa(i)), "The server URL "+strconv.Quote(address)+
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

func (b *builder) operation(method, path string, item, op map[string]any, itemAt, at loc) {
	id := knowledge.OperationID(method, path)
	b.fact(knowledge.KindOperation, id, "", knowledge.Value{Method: method, Path: path}, at)

	// Parameters of the operation replace those of the path with one name.
	seen := map[string]bool{}
	for _, group := range []struct {
		params []any
		at     loc
	}{{list(op, "parameters"), at.child("parameters")}, {list(item, "parameters"), itemAt.child("parameters")}} {
		for i := range group.params {
			p, pAt := b.object(group.at.child(strconv.Itoa(i)))
			if text(p, "name") == "" {
				continue
			}
			subject := text(p, "in") + "." + text(p, "name")
			if !seen[subject] {
				seen[subject] = true
				b.parameter(id, subject, p, pAt)
			}
		}
	}
	if body, bodyAt := b.object(at.child("requestBody")); body != nil {
		b.requestBody(id, body, bodyAt)
	}
	b.responses(id, at.child("responses"))
	b.auth(id, op, at)
}

func (b *builder) parameter(id, subject string, p map[string]any, at loc) {
	in := text(p, "in")
	required := flag(p, "required") || in == "path"
	value := knowledge.Value{Location: in, Name: text(p, "name"), Required: &required, Type: "unknown"}
	var t typed
	if p["schema"] != nil {
		t = b.typeOf(at.child("schema"), inlineName(id, subject), 0)
		value.Type, value.Schema, value.Enum = t.name, t.ref, t.enum
	}
	b.fact(knowledge.KindParameter, id, subject, value, at)
	if t.schema != nil {
		b.constraints(id, subject, t)
	}
}

func (b *builder) requestBody(id string, body map[string]any, at loc) {
	_, schemaAt, ok := b.jsonMedia(at.child("content"))
	if !ok {
		return
	}
	t := b.typeOf(schemaAt, inlineName(id, "request"), 0)
	required := flag(body, "required")
	b.fact(knowledge.KindParameter, id, "body", knowledge.Value{Location: "body", Name: "body",
		Type: t.name, Schema: t.ref, Required: &required}, at)
}

// jsonMedia picks the JSON content, or else the first by name, and returns the
// place of its schema, false when it has none.
func (b *builder) jsonMedia(at loc) (string, loc, bool) {
	content, at := b.object(at)
	names := keys(content)
	if len(names) == 0 {
		return "", at, false
	}
	chosen := names[0]
	if i := slices.IndexFunc(names, func(k string) bool { return strings.Contains(k, "json") }); i >= 0 {
		chosen = names[i]
	}
	media, mediaAt := b.object(at.child(chosen))
	return chosen, mediaAt.child("schema"), media["schema"] != nil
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

func (b *builder) responses(id string, at loc) {
	responses, at := b.object(at)
	described := false
	for _, code := range keys(responses) {
		status, err := strconv.Atoi(code)
		if err != nil {
			continue // "default" and ranges name no status
		}
		c, ok := condition(status)
		if !ok {
			continue
		}
		response, respAt := b.object(at.child(code))
		b.fact(knowledge.KindOutcome, id, "", knowledge.Value{Condition: c, Status: status}, respAt)
		if c != knowledge.ConditionSuccess || described || response == nil {
			continue
		}
		_, schemaAt, ok := b.jsonMedia(respAt.child("content"))
		if !ok {
			continue
		}
		described = true
		t := b.typeOf(schemaAt, inlineName(id, "response"), 0)
		b.fact(knowledge.KindResponseSchema, id, "", knowledge.Value{Condition: c, Type: t.name,
			Schema: t.ref, Enum: t.enum}, schemaAt)
	}
}

// auth records that an operation requires a scheme. An empty requirement among
// the alternatives makes it optional.
func (b *builder) auth(id string, op map[string]any, at loc) {
	requirements, from := list(b.root, "security"), loc{file: b.file}.child("security")
	if _, own := op["security"]; own {
		requirements, from = list(op, "security"), at.child("security")
	}
	optional := slices.ContainsFunc(requirements, func(r any) bool {
		m, ok := r.(map[string]any)
		return !ok || len(m) == 0
	})
	if len(requirements) == 0 || optional {
		return
	}
	scheme := keys(requirements[0].(map[string]any))[0]
	declared, _ := b.object(loc{file: b.file}.child("components", "securitySchemes", scheme))
	if kind := text(declared, "type"); kind != "" {
		scheme = kind
		if kind == "http" && text(declared, "scheme") != "" {
			scheme = strings.ToLower(text(declared, "scheme"))
		}
	}
	b.fact(knowledge.KindAuth, id, "", knowledge.Value{Scheme: scheme}, from)
}
