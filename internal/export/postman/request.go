package postman

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

var pathParameter = regexp.MustCompile(`\{[^{}/]+\}`)

// sensitiveHeaders may hold credentials, so literal values are not exported.
var sensitiveHeaders = []string{"authorization", "proxy-authorization", "cookie", "x-api-key"}

func (b *builder) request(step scenario.Step) (Request, error) {
	method, path, ok := strings.Cut(step.Operation, " ")
	if !ok || !strings.HasPrefix(path, "/") {
		return Request{}, fmt.Errorf("operation %q: want a form such as GET /users", step.Operation)
	}
	address, err := b.address(step, path)
	if err != nil {
		return Request{}, err
	}
	out := Request{Method: method, URL: address, Header: []Header{}, Description: b.describe(step)}

	hasType := false
	for _, name := range slices.Sorted(maps.Keys(step.Request.Headers)) {
		value := step.Request.Headers[name]
		lower := strings.ToLower(name)
		hasType = hasType || lower == "content-type"
		if slices.Contains(sensitiveHeaders, lower) && len(scenario.References(value)) == 0 {
			b.note(step.ID, "header "+name, "a literal credential is not exported; the value is empty")
			value = ""
		}
		if lower == "authorization" {
			out.Auth = &Auth{Type: "noauth"}
		}
		out.Header = append(out.Header, Header{Key: name, Value: b.text(step.ID, value, keep, false)})
	}

	if step.Request.Body == nil {
		return out, nil
	}
	raw, err := b.jsonBody(step.ID, step.Request.Body, "")
	if err != nil {
		return Request{}, err
	}
	out.Body = &Body{Mode: "raw", Raw: raw, Options: map[string]any{"raw": map[string]string{"language": "json"}}}
	if !hasType {
		out.Header = append(out.Header, Header{Key: "Content-Type", Value: "application/json"})
	}
	return out, nil
}

// address builds the URL from the operation path and the request values.
func (b *builder) address(step scenario.Step, path string) (string, error) {
	var missing error
	path = pathParameter.ReplaceAllStringFunc(path, func(placeholder string) string {
		name := strings.Trim(placeholder, "{}")
		value, ok := step.Request.Path[name]
		if !ok {
			missing = errors.New("no value for path parameter " + name)
			return placeholder
		}
		text, err := plain(value)
		if err != nil {
			missing = err
		}
		return b.text(step.ID, text, url.PathEscape, false)
	})
	if missing != nil {
		return "", missing
	}

	var query []string
	for _, name := range slices.Sorted(maps.Keys(step.Request.Query)) {
		values, isList := step.Request.Query[name].([]any)
		if !isList {
			values = []any{step.Request.Query[name]}
		}
		for _, value := range values {
			text, err := plain(value)
			if err != nil {
				return "", err
			}
			query = append(query, url.QueryEscape(name)+"="+b.text(step.ID, text, url.QueryEscape, false))
		}
	}
	address := "{{" + varBaseURL + "}}" + path
	if len(query) > 0 {
		address += "?" + strings.Join(query, "&")
	}
	return address, nil
}

// plain writes a value as it appears in a URL.
func plain(value any) (string, error) {
	if s, ok := value.(string); ok {
		return s, nil
	}
	return jsonText(value)
}
