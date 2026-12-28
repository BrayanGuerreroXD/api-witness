package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

const entityExceptionHandler = "ResponseEntityExceptionHandler"

// standardOverrides are the exceptions that the library handler answers, with
// the method a subclass overrides for each. The one of handleBindException is
// not listed: a body that fails validation never reaches it.
var standardOverrides = []struct{ exception, method string }{
	{"MethodArgumentNotValidException", "handleMethodArgumentNotValid"},
	{"WebExchangeBindException", "handleWebExchangeBindException"},
	{"ServerWebInputException", "handleServerWebInputException"},
	{"ErrorResponseException", "handleErrorResponseException"},
}

// statusArgument is where each method of the library handler takes a status.
var statusArgument = map[string]int{
	"handleExceptionInternal": 3, "createResponseEntity": 2, "handleMethodArgumentNotValid": 2,
	"handleWebExchangeBindException": 2, "handleServerWebInputException": 2, "handleErrorResponseException": 2,
}

func (a *analysis) extendsEntityHandler(c *class) bool {
	return slices.ContainsFunc(a.lineage(c), func(t *class) bool {
		return slices.ContainsFunc(t.extends, func(n syntax.Node) bool {
			return strings.HasSuffix(n.Text(), entityExceptionHandler)
		})
	})
}

func (a *analysis) override(c *class, names ...string) *method {
	for _, t := range a.lineage(c) {
		for _, m := range t.methods {
			if slices.Contains(names, m.name) {
				return m
			}
		}
	}
	return nil
}

// libraryHandlers adds what an advice inherits from the library handler: one
// handler for each standard exception, overridden or not.
func (a *analysis) libraryHandlers(c *class, order int) {
	internal := a.override(c, "handleExceptionInternal", "createResponseEntity")
	for _, o := range standardOverrides {
		a.handlers = append(a.handlers, &handler{
			class: c, method: a.override(c, o.method), internal: internal,
			types: []string{o.exception}, advice: true, order: order,
		})
	}
}
