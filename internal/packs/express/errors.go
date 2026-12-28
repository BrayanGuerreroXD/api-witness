package express

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// The ways an error handler can end.
type ending int

const (
	fell ending = iota // runs on without answering
	answered
	passed
	unreadable
)

type result struct {
	ending ending
	status int
	ref    knowledge.SourceRef
	err    thrown // what is passed on
}

// handler reads how a function treats one error.
type handler struct {
	a        *analysis
	f        *file
	env      env
	symbol   string
	err, res string
	next     string
	t        thrown
	numbers  map[string]result
	aliases  map[string]bool // other names of the error
}

func (h *handler) run(n node) result {
	switch n.Kind() {
	case "call_expression": // the body of an arrow without braces
		return h.expression(n)
	case "statement_block", "else_clause":
		for _, s := range n.NamedChildren() {
			if out := h.run(s); out.ending != fell {
				return out
			}
		}
	case "if_statement":
		switch h.test(n.Field("condition")) {
		case yes:
			return h.run(n.Field("consequence"))
		case no:
			return h.run(n.Field("alternative"))
		}
		then, otherwise := h.run(n.Field("consequence")), h.run(n.Field("alternative"))
		if then.ending != otherwise.ending || then.status != otherwise.status {
			return result{ending: unreadable}
		}
		return then
	case "return_statement":
		for _, c := range n.NamedChildren() {
			if out := h.expression(c); out.ending != fell {
				return out
			}
		}
		return result{ending: answered}
	case "expression_statement":
		for _, c := range n.NamedChildren() {
			return h.expression(c)
		}
	case "throw_statement":
		out := result{ending: passed, err: h.t}
		for _, c := range n.NamedChildren() {
			if t, ok := h.a.errorOf(h.f, c, h.env); ok {
				t.ref, t.statusRef = h.t.ref, h.a.line(h.f, n, h.symbol)
				out.err = t
			}
		}
		return out
	case "lexical_declaration", "variable_declaration":
		for _, d := range n.NamedChildren() {
			if d.Kind() == "variable_declarator" {
				h.declare(d.Field("name"), d.Field("value"))
			}
		}
	case "switch_statement":
		if strings.Contains(n.Text(), h.res+".") {
			return result{ending: unreadable}
		}
	}
	return result{ending: fell}
}

// expression reads a response or a hand over to the next handler.
func (h *handler) expression(n node) result {
	if n.Kind() == "await_expression" {
		for _, c := range n.NamedChildren() {
			return h.expression(c)
		}
	}
	if n.Kind() != "call_expression" {
		return result{ending: fell}
	}
	fn, args := n.Field("function"), arguments(n)
	if fn.Text() == h.next && h.next != "" {
		out := result{ending: passed, err: h.t}
		if len(args) == 1 && !h.isError(args[0]) {
			if t, ok := h.a.errorOf(h.f, args[0], h.env); ok {
				t.ref, t.statusRef = h.t.ref, h.a.line(h.f, n, h.symbol)
				out.err = t
			}
		}
		return out
	}
	bare := false
	for c := n; c.Kind() == "call_expression" && c.Field("function").Kind() == "member_expression"; {
		member := c.Field("function")
		method, object := member.Field("property").Text(), member.Field("object")
		values := arguments(c)
		if object.Kind() == "identifier" && object.Text() != h.res {
			break
		}
		switch {
		case (method == "status" || method == "sendStatus") && len(values) > 0:
			if strings.HasPrefix(c.Field("function").Field("object").Text(), h.res) {
				out := h.number(values[0])
				if out.ending == unreadable {
					return out
				}
				out.ending, out.ref = answered, h.a.line(h.f, member.Field("property"), h.symbol)
				return out
			}
		case method == "json" || method == "send" || method == "end":
			bare = object.Text() == h.res
		}
		c = object
	}
	if bare {
		return result{ending: unreadable}
	}
	return result{ending: fell}
}

// number reads a status, possibly taken from the error.
func (h *handler) number(n node) result {
	if status, ok := h.a.eval(h.f, n, h.env, 0).number(); ok {
		return result{ending: answered, status: status}
	}
	if status, ok := statusConstant(n); ok {
		return result{ending: answered, status: status}
	}
	failed := result{ending: unreadable}
	switch n.Kind() {
	case "identifier":
		if out, ok := h.numbers[n.Text()]; ok {
			return out
		}
	case "member_expression":
		property := n.Field("property").Text()
		if h.isError(n.Field("object")) && (property == "status" || property == "statusCode") && h.t.status != 0 {
			return result{ending: answered, status: h.t.status}
		}
		if status, ok := h.t.numbers[property]; ok && h.isError(n.Field("object")) {
			return result{ending: answered, status: status}
		}
	case "parenthesized_expression", "as_expression", "non_null_expression":
		for _, c := range n.NamedChildren() {
			return h.number(c)
		}
	case "binary_expression":
		if op := n.Field("operator").Text(); op == "||" || op == "??" {
			left := h.number(n.Field("left"))
			// An error of a project class without a status takes the fallback.
			if left.ending == unreadable && h.t.known && h.t.status == 0 {
				return h.number(n.Field("right"))
			}
			return left
		}
	case "ternary_expression":
		switch h.test(n.Field("condition")) {
		case yes:
			return h.number(n.Field("consequence"))
		case no:
			return h.number(n.Field("alternative"))
		}
	}
	return failed
}

func (h *handler) isError(n node) bool {
	for n.Kind() == "parenthesized_expression" || n.Kind() == "as_expression" {
		parts := n.NamedChildren()
		if len(parts) == 0 {
			break
		}
		n = parts[0]
	}
	return n.Text() == h.err || h.aliases[n.Text()]
}

// declare records what a variable of an error handler holds.
func (h *handler) declare(name, value node) {
	switch {
	case name.Kind() == "identifier" && h.isError(value):
		h.aliases[name.Text()] = true
	case name.Kind() == "object_pattern" && h.isError(value):
		each(name, func(n node) bool {
			if k := n.Kind(); k == "shorthand_property_identifier_pattern" && (n.Text() == "status" || n.Text() == "statusCode") {
				if h.t.status != 0 {
					h.numbers[n.Text()] = result{ending: answered, status: h.t.status}
				}
			}
			return true
		})
	default:
		h.numbers[name.Text()] = h.number(value)
	}
}

type truth int

const (
	maybe truth = iota
	yes
	no
)

func asTruth(b bool) truth {
	if b {
		return yes
	}
	return no
}

// test decides a condition on the error when the source does.
func (h *handler) test(n node) truth {
	switch n.Kind() {
	case "parenthesized_expression":
		for _, c := range n.NamedChildren() {
			return h.test(c)
		}
	case "identifier":
		if h.isError(n) {
			return yes
		}
	case "unary_expression":
		if n.Field("operator").Text() == "!" {
			switch h.test(n.Field("argument")) {
			case yes:
				return no
			case no:
				return yes
			}
		}
	case "member_expression":
		property := n.Field("property").Text()
		if n.Field("object").Text() == h.res && property == "headersSent" {
			return no
		}
		if h.isError(n.Field("object")) && (property == "status" || property == "statusCode") && h.t.known {
			return asTruth(h.t.status != 0)
		}
		if _, set := h.t.numbers[property]; h.isError(n.Field("object")) && h.t.project {
			return asTruth(set)
		}
	case "binary_expression":
		return h.binary(n)
	}
	return maybe
}

func (h *handler) binary(n node) truth {
	left, right := n.Field("left"), n.Field("right")
	switch op := n.Field("operator").Text(); op {
	case "instanceof":
		if h.isError(left) {
			return asTruth(h.t.is(shortName(right.Text())))
		}
	case "&&", "||":
		x, y := h.test(left), h.test(right)
		stop := no
		if op == "||" {
			stop = yes
		}
		if x == stop || y == stop {
			return stop
		}
		if x != maybe && y != maybe {
			return x
		}
	case "===", "==", "!==", "!=":
		if left.Kind() == "member_expression" && h.isError(left.Field("object")) && right.Kind() == "string" {
			property, wanted := left.Field("property").Text(), literal(right)
			negated := strings.HasPrefix(op, "!")
			if property == "name" && h.t.name != "Error" {
				return asTruth((h.t.name == wanted) != negated)
			}
			if (property == "code" || property == "type") && (h.t.project || h.t.schema) {
				return asTruth(negated)
			}
		}
	}
	return maybe
}
