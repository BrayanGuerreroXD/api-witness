package runner

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

const (
	userAgent   = "ApiWitness"
	formContent = "application/x-www-form-urlencoded"
	jsonContent = "application/json"
)

var (
	errMissing   = errors.New("a value is missing")
	pathVariable = regexp.MustCompile(`\{(?:[^{}]|\{[^{}]*\})*\}`)
	headerName   = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
	// reservedHeaders could change where a request goes or how it is framed.
	reservedHeaders = []string{"host", "content-length", "transfer-encoding", "connection", "upgrade", "trailer", "te", "expect"}
)

// credentials are the resolved authentication of an environment.
type credentials struct {
	header, headerValue string
	query, queryValue   string
}

// outgoing is a request that is ready to send.
type outgoing struct {
	method string
	url    *url.URL
	header http.Header
	body   []byte
	// secretQuery names the query parameter that holds the API key.
	secretQuery string
}

// buildRequest turns a resolved step into a request. The scheme and the host
// always come from the environment: nothing in a scenario can change them.
func buildRequest(base *url.URL, operation string, request scenario.Request, auth credentials) (*outgoing, error) {
	method, template, ok := strings.Cut(operation, " ")
	if !ok || !strings.HasPrefix(template, "/") {
		return nil, fmt.Errorf("%w: operation %q is not a method and a path", ErrBlocked, operation)
	}
	path, err := buildPath(template, request.Path)
	if err != nil {
		return nil, err
	}
	address := *base
	escaped := strings.TrimSuffix(base.EscapedPath(), "/") + path
	if address.Path, err = url.PathUnescape(escaped); err != nil {
		return nil, fmt.Errorf("build path: %w", err)
	}
	address.RawPath, address.Fragment, address.RawFragment = escaped, "", ""

	query, err := url.ParseQuery(base.RawQuery)
	if err != nil {
		return nil, fmt.Errorf("%w: the query of base_url is not valid", ErrBlocked)
	}
	for _, name := range slices.Sorted(maps.Keys(request.Query)) {
		values, isList := request.Query[name].([]any)
		if !isList {
			values = []any{request.Query[name]}
		}
		query.Del(name)
		for _, value := range values {
			if value != nil {
				query.Add(name, text(value))
			}
		}
	}

	out := &outgoing{method: method, url: &address, header: http.Header{}}
	out.header.Set("User-Agent", userAgent)
	for _, name := range slices.Sorted(maps.Keys(request.Headers)) {
		if err := addHeader(out.header, name, request.Headers[name]); err != nil {
			return nil, err
		}
	}
	if out.body, err = encodeBody(out.header, request.Body); err != nil {
		return nil, err
	}
	if auth.header != "" {
		if err := addHeader(out.header, auth.header, auth.headerValue); err != nil {
			return nil, err
		}
	}
	if auth.query != "" {
		query.Set(auth.query, auth.queryValue)
		out.secretQuery = auth.query
	}
	address.RawQuery = query.Encode()
	return out, nil
}

func addHeader(header http.Header, name, value string) error {
	lower := strings.ToLower(name)
	switch {
	case !headerName.MatchString(name):
		return fmt.Errorf("%w: invalid header name", ErrBlocked)
	case slices.Contains(reservedHeaders, lower) || strings.HasPrefix(lower, "proxy-"):
		return fmt.Errorf("%w: the header %s cannot be set", ErrBlocked, name)
	case strings.ContainsAny(value, "\r\n\x00"):
		return fmt.Errorf("%w: the header %s contains a line break", ErrBlocked, name)
	case lower == "accept-encoding":
		// Left to the transport, so that responses can be read and masked.
		return nil
	}
	header.Set(name, value)
	return nil
}

// buildPath fills the variables of a path template. A value is always one
// segment: it is escaped, and it cannot walk up the path.
func buildPath(template string, values map[string]any) (string, error) {
	segments := strings.Split(template, "/")
	for i, segment := range segments {
		var out strings.Builder
		done := 0
		for _, match := range pathVariable.FindAllStringIndex(segment, -1) {
			name, _, _ := strings.Cut(strings.TrimLeft(segment[match[0]+1:match[1]-1], "*"), ":")
			value := values[name]
			if value == nil || text(value) == "" {
				return "", fmt.Errorf("%w: no value for the path variable %q", errMissing, name)
			}
			out.WriteString(url.PathEscape(segment[done:match[0]]))
			out.WriteString(url.PathEscape(text(value)))
			done = match[1]
		}
		out.WriteString(url.PathEscape(segment[done:]))
		segments[i] = out.String()
		if segments[i] == "." || segments[i] == ".." {
			return "", fmt.Errorf("%w: a path segment may not be %q", ErrBlocked, segments[i])
		}
	}
	return strings.Join(segments, "/"), nil
}

func encodeBody(header http.Header, body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}
	contentType := strings.ToLower(header.Get("Content-Type"))
	if raw, ok := body.(string); ok && contentType != "" && !strings.Contains(contentType, "json") {
		return []byte(raw), nil
	}
	if fields, ok := body.(map[string]any); ok && strings.HasPrefix(contentType, formContent) {
		form := url.Values{}
		for name, value := range fields {
			form.Set(name, text(value))
		}
		return []byte(form.Encode()), nil
	}
	if contentType == "" {
		header.Set("Content-Type", jsonContent)
	}
	data, err := marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode the request body: %w", err)
	}
	return data, nil
}

// marshal writes JSON without escaping HTML characters.
func marshal(value any) ([]byte, error) {
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n")), nil
}

// text writes a value as it appears in a path, a query or a header.
func text(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case map[string]any, []any:
		data, err := marshal(v)
		if err == nil {
			return string(data)
		}
	}
	return fmt.Sprint(value)
}

// learnRequest makes known the sensitive values a request carries.
func learnRequest(r *redact.Redactor, out *outgoing, path map[string]any) {
	for name, value := range path {
		if r.Sensitive(name) {
			r.Learn(text(value))
		}
	}
	learnHeaders(r, out.header)
	for name, values := range out.url.Query() {
		if r.Sensitive(name) {
			for _, value := range values {
				r.Learn(value)
			}
		}
	}
	r.LearnBody(string(out.body))
}

// learnHeaders makes known the values of sensitive headers, without their
// scheme, and of each cookie.
func learnHeaders(r *redact.Redactor, header http.Header) {
	for name, values := range header {
		if !r.Sensitive(name) {
			continue
		}
		for _, value := range values {
			r.Learn(value)
			if _, token, ok := strings.Cut(value, " "); ok && !strings.Contains(name, "Cookie") {
				r.Learn(token)
			}
		}
	}
	for _, cookie := range (&http.Response{Header: header}).Cookies() {
		r.Learn(cookie.Value)
	}
	for _, cookie := range (&http.Request{Header: header}).Cookies() {
		r.Learn(cookie.Value)
	}
}
