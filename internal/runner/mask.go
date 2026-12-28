package runner

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// maxReported bounds the expected and received values shown in a report. It is
// applied after masking, so that a cut never leaves part of a secret.
const maxReported = 500

// record turns a reply into what is kept of it. A body that is not text is not
// kept, because a secret could not be found in it.
func record(r *redact.Redactor, got *reply) *RecordedResponse {
	body := got.body
	if got.truncated {
		for i := 0; i < utf8.UTFMax-1 && len(body) > 0 && !utf8.Valid(body); i++ {
			body = body[:len(body)-1]
		}
	}
	kept := string(body)
	switch {
	case got.encoded || !utf8.Valid(body) || strings.ContainsRune(kept, 0):
		kept = fmt.Sprintf("[body of %d bytes not recorded: not readable text]", len(got.body))
	case got.truncated:
		kept = r.Cut(kept)
	}
	return &RecordedResponse{Status: got.status, Headers: got.header, Body: kept, Truncated: got.truncated}
}

// maskStep removes every secret from a step. It runs once the run has ended,
// so that a secret learned in a later step is also removed from earlier ones.
func maskStep(r *redact.Redactor, step *StepResult) {
	if request := step.Request; request != nil {
		request.URL = r.URL(request.URL)
		request.Headers = maskHeaders(r, request.Headers)
		request.Body = r.Body(request.Body)
	}
	if response := step.Response; response != nil {
		response.Headers = maskHeaders(r, response.Headers)
		response.Body = r.Body(response.Body)
	}
	if step.Extracted != nil {
		extracted, ok := maskValue(r, step.Extracted).(map[string]any)
		if !ok {
			extracted = nil
		}
		step.Extracted = extracted
	}
	var diagnoses []string
	for i := range step.Assertions {
		result := &step.Assertions[i]
		maskAssertion(r, result)
		if !result.Passed && result.Expected != "" {
			result.Message = meaning(result.Label)
			diagnoses = append(diagnoses, diagnose(*result))
		}
	}
	if step.State == StateAssertionFailed {
		step.Message = strings.Join(diagnoses, "\n")
	}
	step.Message = r.String(step.Message)
}

func maskHeaders(r *redact.Redactor, headers map[string][]string) map[string][]string {
	if headers == nil {
		return nil
	}
	out := http.Header{}
	for name, values := range headers {
		masked := make([]string, len(values))
		for i, value := range values {
			masked[i] = r.Header(name, value)
		}
		out[r.String(name)] = masked
	}
	return out
}

func maskAssertion(r *redact.Redactor, result *AssertionResult) {
	a := &result.Assertion
	sensitive := a.Header != "" && r.Sensitive(a.Header) ||
		slices.ContainsFunc(strings.FieldsFunc(a.Body, func(c rune) bool { return c == '.' || c == '[' || c == ']' }),
			r.Sensitive)
	// Presence and type names say nothing about the value.
	isValue := a.HasEquals || a.Equals != nil || a.In != nil
	if sensitive {
		if a.Equals != nil {
			a.Equals = redact.Mask
		}
		if a.In != nil {
			a.In = []any{redact.Mask}
		}
		if isValue && !result.Passed && result.Received != absent && result.Received != present {
			result.Expected, result.Received = redact.Mask, redact.Mask
		}
	} else {
		a.Equals = maskValue(r, a.Equals)
		if a.In != nil {
			if list, ok := maskValue(r, a.In).([]any); ok {
				a.In = list
			}
		}
		result.Expected, result.Received = r.Body(result.Expected), r.Body(result.Received)
	}
	result.Expected, result.Received = shorten(result.Expected), shorten(result.Received)
}

// maskValue masks a decoded value by way of its JSON form. A value that cannot
// be written is dropped.
func maskValue(r *redact.Redactor, value any) any {
	if value == nil {
		return nil
	}
	data, err := marshal(value)
	if err != nil {
		return redact.Mask
	}
	masked := r.Body(string(data))
	decoder := json.NewDecoder(strings.NewReader(masked))
	decoder.UseNumber()
	var out any
	if err := decoder.Decode(&out); err != nil {
		return redact.Mask
	}
	return out
}

func shorten(s string) string {
	if utf8.RuneCountInString(s) <= maxReported {
		return s
	}
	return string([]rune(s)[:maxReported]) + "..."
}

// cloneAssertion copies the lists of an assertion, so that masking a result
// never changes the scenario of the caller.
func cloneAssertion(a scenario.Assertion) scenario.Assertion {
	a.In = slices.Clone(a.In)
	return a
}
