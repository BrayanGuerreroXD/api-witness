package postman

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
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

	authHeader, _ := authNames(b.in.Environment.Auth)
	contentType := ""
	for _, name := range slices.Sorted(maps.Keys(step.Request.Headers)) {
		value := step.Request.Headers[name]
		lower := strings.ToLower(name)
		if authHeader != "" && lower == strings.ToLower(authHeader) {
			b.note(step.ID, "header "+name, "the authentication of the environment replaces it, as in a run")
			continue
		}
		if lower == "content-type" {
			contentType = strings.ToLower(value)
		}
		if slices.Contains(sensitiveHeaders, lower) && len(scenario.References(value)) == 0 {
			b.note(step.ID, "header "+name, "a literal credential is not exported; the value is empty")
			value = ""
		}
		out.Header = append(out.Header, Header{Key: name, Value: b.text(step.ID, value, keep, asIs)})
	}

	if step.Request.Body == nil {
		return out, nil
	}
	if out.Body, err = b.body(step.ID, step.Request.Body, contentType); err != nil {
		return Request{}, err
	}
	if contentType == "" {
		out.Header = append(out.Header, Header{Key: "Content-Type", Value: "application/json"})
	}
	return out, nil
}

// body encodes a request body the way the runner does for its content type.
func (b *builder) body(step string, value any, contentType string) (*Body, error) {
	if s, ok := value.(string); ok && contentType != "" && !strings.Contains(contentType, "json") {
		return &Body{Mode: "raw", Raw: b.text(step, s, keep, asIs)}, nil
	}
	if fields, ok := value.(map[string]any); ok && strings.HasPrefix(contentType, "application/x-www-form-urlencoded") {
		var pairs []string
		for _, name := range slices.Sorted(maps.Keys(fields)) {
			text, err := plain(fields[name])
			if err != nil {
				return nil, err
			}
			pairs = append(pairs, url.QueryEscape(name)+"="+b.text(step, text, url.QueryEscape, inURL))
		}
		return &Body{Mode: "raw", Raw: strings.Join(pairs, "&")}, nil
	}
	raw, err := b.jsonBody(step, value, "")
	if err != nil {
		return nil, err
	}
	return &Body{Mode: "raw", Raw: raw, Options: map[string]any{"raw": map[string]string{"language": "json"}}}, nil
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
		return b.text(step.ID, text, url.PathEscape, inURL)
	})
	if missing != nil {
		return "", missing
	}

	var query []string
	_, authQuery := authNames(b.in.Environment.Auth)
	for _, name := range slices.Sorted(maps.Keys(step.Request.Query)) {
		if name == authQuery {
			b.note(step.ID, "query "+name, "the authentication of the environment replaces it, as in a run")
			continue
		}
		values, isList := step.Request.Query[name].([]any)
		if !isList {
			values = []any{step.Request.Query[name]}
		}
		for _, value := range values {
			if value == nil {
				continue // a run sends nothing for it
			}
			text, err := plain(value)
			if err != nil {
				return "", err
			}
			query = append(query, url.QueryEscape(name)+"="+b.text(step.ID, text, url.QueryEscape, inURL))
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
