package core

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// planned writes the requests of a scenario as a person reviews them: masked,
// with variables left as written and without authentication.
func planned(baseURL string, sc scenario.Scenario) []app.RecordedRequest {
	out := make([]app.RecordedRequest, 0, len(sc.Steps))
	for _, step := range sc.Steps {
		r := redact.New()
		method, path, _ := strings.Cut(step.Operation, " ")
		for name, value := range step.Request.Path {
			path = strings.ReplaceAll(path, "{"+name+"}", shown(value))
		}
		var query []string
		for _, name := range slices.Sorted(maps.Keys(step.Request.Query)) {
			query = append(query, name+"="+shown(step.Request.Query[name]))
		}
		address := strings.TrimSuffix(baseURL, "/") + path
		if len(query) > 0 {
			address += "?" + strings.Join(query, "&")
		}
		request := app.RecordedRequest{Method: method, URL: r.URL(address)}
		for name, value := range step.Request.Headers {
			if request.Headers == nil {
				request.Headers = map[string][]string{}
			}
			request.Headers[name] = []string{r.Header(name, value)}
		}
		if step.Request.Body != nil {
			request.Body = r.Body(shown(step.Request.Body))
		}
		out = append(out, request)
	}
	return out
}

// shown writes a value as text: a string as it is, anything else as JSON.
func shown(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(data)
}
