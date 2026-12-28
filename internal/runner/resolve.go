package runner

import (
	"errors"
	"fmt"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/scenario"
)

// resolve replaces the variables of the request and of the expected values of
// a step. The scenario itself is not changed.
func (e *execution) resolve(step scenario.Step) (scenario.Request, []scenario.Assertion, error) {
	var failures []error
	value := func(v any) any {
		out, err := resolveTree(e.input.Resolver, v)
		if err != nil {
			failures = append(failures, err)
		}
		return out
	}
	object := func(m map[string]any) map[string]any {
		if m == nil {
			return nil
		}
		out, _ := value(m).(map[string]any)
		return out
	}

	request := scenario.Request{
		Path: object(step.Request.Path), Query: object(step.Request.Query), Body: value(step.Request.Body),
	}
	if step.Request.Headers != nil {
		request.Headers = map[string]string{}
		for name, header := range step.Request.Headers {
			request.Headers[name] = text(value(header))
		}
	}
	assertions := make([]scenario.Assertion, len(step.Assert))
	for i, a := range step.Assert {
		a.Equals = value(a.Equals)
		if a.In != nil {
			a.In, _ = value(a.In).([]any)
		}
		assertions[i] = a
	}
	if err := errors.Join(failures...); err != nil {
		return scenario.Request{}, nil, fmt.Errorf("%w: %w", errMissing, err)
	}
	return request, assertions, nil
}

// resolveTree walks objects and lists and hands every other value to the
// resolver.
func resolveTree(resolver Resolver, v any) (any, error) {
	switch v := v.(type) {
	case nil:
		return nil, nil
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			resolved, err := resolveTree(resolver, item)
			if err != nil {
				return nil, err
			}
			out[key] = resolved
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			resolved, err := resolveTree(resolver, item)
			if err != nil {
				return nil, err
			}
			out[i] = resolved
		}
		return out, nil
	default:
		return resolver.Resolve(v)
	}
}

// extractValue reads "status", "header.<name>" or "body.<path>".
func extractValue(source string, got answer) (any, error) {
	if source == "status" {
		return got.reply.status, nil
	}
	if name, ok := strings.CutPrefix(source, "header."); ok {
		if value := got.reply.header.Get(name); value != "" {
			return value, nil
		}
		return nil, fmt.Errorf("the response has no header %q", name)
	}
	path, ok := strings.CutPrefix(source, "body.")
	if !ok {
		return nil, fmt.Errorf("%q is not status, header.<name> or body.<path>", source)
	}
	if got.bodyErr != nil {
		return nil, got.bodyErr
	}
	value, found, err := lookup(got.document, path)
	if err != nil {
		return nil, err
	}
	if !found || value == nil {
		return nil, fmt.Errorf("the response has no value at %q", source)
	}
	return value, nil
}
