package redact

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/url"
	"regexp"
	"strings"
)

var (
	// jsonKey finds a key in JSON that does not parse, such as a cut body.
	jsonKey = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"\s*:\s*`)
	// assignment finds name=value and name: value in other text.
	assignment = regexp.MustCompile(`([A-Za-z][A-Za-z0-9_.-]*)(\s*=\s*|:[ \t]*)("[^"\n]*"?|'[^'\n]*'?|[^\s&;,<>"']+)`)
	// element finds the text of a markup element.
	element  = regexp.MustCompile(`<([A-Za-z][A-Za-z0-9_.:-]*)(\s[^<>]*)?>([^<]+)`)
	formBody = regexp.MustCompile(`^[^=&\s<>{}]+=[^&\s]*(&[^=&\s<>{}]+=[^&\s]*)*$`)
)

// Header masks the value of one header.
func (r *Redactor) Header(name, value string) string {
	switch {
	case r.Sensitive(name):
		return Mask
	case strings.EqualFold(name, "Location") || strings.EqualFold(name, "Content-Location") ||
		strings.EqualFold(name, "Referer"):
		return r.URL(value)
	default:
		return r.String(value)
	}
}

// URL masks an address: user information, sensitive query parameters and
// known secrets.
func (r *Redactor) URL(address string) string {
	rest, fragment, hasFragment := strings.Cut(address, "#")
	rest, query, hasQuery := strings.Cut(rest, "?")
	out := rest
	if hasQuery {
		out += "?" + r.pairs(query)
	}
	if hasFragment {
		out += "#" + r.pairs(fragment)
	}
	return r.String(out)
}

// pairs masks the values of sensitive names in a query or form body.
func (r *Redactor) pairs(encoded string) string {
	parts := strings.Split(encoded, "&")
	for i, part := range parts {
		name, value, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		decoded, err := url.QueryUnescape(name)
		if err != nil {
			decoded = name
		}
		if r.Sensitive(decoded) {
			parts[i] = name + "=" + Mask
			continue
		}
		if plain, err := url.QueryUnescape(value); err == nil && r.Holds(plain) {
			parts[i] = name + "=" + Mask
		}
	}
	return strings.Join(parts, "&")
}

// Body masks a request or response body. JSON is decoded, so that every way of
// escaping a secret is found, and written again.
func (r *Redactor) Body(body string) string {
	if body == "" {
		return ""
	}
	if value, ok := decodeJSON(body); ok {
		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		encoder.SetEscapeHTML(false)
		if err := encoder.Encode(r.value(value)); err != nil {
			return Mask
		}
		return r.String(strings.TrimSuffix(buf.String(), "\n"))
	}
	if formBody.MatchString(body) {
		return r.String(r.pairs(body))
	}
	body = r.brokenJSON(body)
	body = assignment.ReplaceAllStringFunc(body, func(match string) string {
		parts := assignment.FindStringSubmatch(match)
		if !r.Sensitive(parts[1]) || strings.HasPrefix(parts[3], Mask[:len(Mask)-1]) {
			return match
		}
		return parts[1] + parts[2] + Mask
	})
	body = element.ReplaceAllStringFunc(body, func(match string) string {
		parts := element.FindStringSubmatch(match)
		if !r.Sensitive(parts[1]) {
			return match
		}
		return "<" + parts[1] + parts[2] + ">" + Mask
	})
	return r.String(body)
}

func decodeJSON(body string) (any, bool) {
	decoder := json.NewDecoder(strings.NewReader(body))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, false
	}
	return value, true
}

// value masks a decoded JSON document.
func (r *Redactor) value(v any) any {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			if r.Sensitive(key) && secretShaped(item) {
				out[r.String(key)] = Mask
			} else {
				out[r.String(key)] = r.value(item)
			}
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			out[i] = r.value(item)
		}
		return out
	case string:
		return r.String(v)
	case json.Number:
		if r.Holds(v.String()) {
			return Mask
		}
	}
	return v
}

// secretShaped reports whether a value can hold a secret: null and booleans
// cannot.
func secretShaped(v any) bool {
	switch v.(type) {
	case nil, bool:
		return false
	}
	return true
}

// LearnBody makes known the values of the sensitive fields of a body.
func (r *Redactor) LearnBody(body string) {
	if value, ok := decodeJSON(body); ok {
		r.learnValue(value, false)
		return
	}
	if !formBody.MatchString(body) {
		return
	}
	values, err := url.ParseQuery(body)
	if err != nil {
		return
	}
	for name, list := range values {
		if r.Sensitive(name) {
			for _, value := range list {
				r.Learn(value)
			}
		}
	}
}

func (r *Redactor) learnValue(v any, sensitive bool) {
	switch v := v.(type) {
	case map[string]any:
		for key, item := range v {
			r.learnValue(item, sensitive || r.Sensitive(key))
		}
	case []any:
		for _, item := range v {
			r.learnValue(item, sensitive)
		}
	case string:
		if sensitive {
			r.Learn(v)
		}
	}
}

// brokenJSON masks the values of sensitive keys in text that is not valid
// JSON. A value that does not end is masked to the end of the text.
func (r *Redactor) brokenJSON(body string) string {
	var out strings.Builder
	done := 0
	for _, match := range jsonKey.FindAllStringSubmatchIndex(body, -1) {
		if match[0] < done || !r.Sensitive(body[match[2]:match[3]]) {
			continue
		}
		end := valueEnd(body, match[1])
		if end == match[1] {
			continue
		}
		out.WriteString(body[done:match[1]])
		out.WriteString(`"` + Mask + `"`)
		done = end
	}
	out.WriteString(body[done:])
	return out.String()
}

// valueEnd returns where the JSON value starting at from ends.
func valueEnd(body string, from int) int {
	depth, inString := 0, false
	for i := from; i < len(body); i++ {
		c := body[i]
		if inString {
			switch c {
			case '\\':
				i++
			case '"':
				inString = false
				if depth == 0 {
					return i + 1
				}
			}
			continue
		}
		switch c {
		case '"':
			inString = true
		case '{', '[':
			depth++
		case '}', ']':
			if depth == 0 {
				return i
			}
			if depth--; depth == 0 {
				return i + 1
			}
		case ',', '\n':
			if depth == 0 {
				return i
			}
		}
	}
	return len(body)
}
