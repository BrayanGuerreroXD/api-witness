package investigate

import (
	"slices"
	"strconv"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// statusUse is one status written in code; 0 is a status that cannot be read.
type statusUse struct {
	code   int
	at     span
	setter bool // given to a status method of a response, as in "res.status(x)"
}

// takenBy returns the name of the call, annotation or key that takes a value,
// when the value is given to it directly.
func takenBy(n syntax.Node) string {
	parent := n.Parent()
	for parent.Kind() == "field_access" || parent.Kind() == "member_expression" ||
		parent.Kind() == "attribute" || parent.Kind() == "scoped_identifier" {
		n, parent = parent, parent.Parent()
	}
	switch parent.Kind() {
	case "argument_list", "arguments", "annotation_argument_list":
		holder := parent.Parent()
		if c, ok := asCall(holder); ok {
			return c.name
		}
		return lastName(holder.Field("name").Text())
	case "element_value_pair": // @ResponseStatus(code = ...)
		return lastName(parent.Parent().Parent().Field("name").Text())
	case "keyword_argument":
		return parent.Field("name").Text()
	case "assignment", "assignment_expression": // only "response.statusCode = x"
		if left := parent.Field("left"); left.Kind() != "identifier" {
			return lastName(left.Text())
		}
	}
	return ""
}

// constant returns the status a name stands for in a file, if it is one of the
// known constants of a library.
func constant(f *reader.File, n syntax.Node) (int, bool) {
	name := n.Text()
	object := n.Parent().Field("object")
	q := object.Text()
	member := n.Parent().Field("field")
	if member.IsZero() {
		member = n.Parent().Field("property")
	}
	if member.IsZero() {
		member = n.Parent().Field("attribute")
	}
	isMember := !member.IsZero() && spanOf(member) == spanOf(n)

	if m := numberedConstant.FindStringSubmatch(name); m != nil {
		code, _ := strconv.Atoi(m[1])
		known := isMember && q == pythonStatusMember && imports(f, q, pythonStatusModules...) ||
			!isMember && imports(f, name, pythonStatusModules...)
		return code, known
	}
	if code, ok := statusNames[name]; ok {
		if isMember {
			switch q {
			case javaStatusType:
				return code, imports(f, q, javaStatusModule, nestModule) || wildcard(f, javaStatusModule)
			case pythonStatusType:
				return code, imports(f, q, pythonHTTPModule)
			case javaStatusModule + "." + javaStatusType:
				return code, true
			}
			return 0, false
		}
		full := javaStatusModule + "." + javaStatusType
		return code, f.Language == "java" && (imports(f, name, full) || wildcard(f, full))
	}
	if code, ok := statusExceptions[name]; ok {
		return code, imports(f, name, nestModule) && takenBy(n) == "" &&
			(n.Parent().Kind() == "new_expression")
	}
	return 0, false
}

func wildcard(f *reader.File, module string) bool {
	return slices.ContainsFunc(f.Imports, func(i reader.Import) bool { return i.Wildcard && i.Module == module })
}

// statuses returns the statuses written in a range of code. Comments and
// strings hold none, and a number counts only where a status is taken.
func statuses(f *reader.File, in span) []statusUse {
	var out []statusUse
	for _, n := range nodes(f, in, func(syntax.Node) bool { return true }) {
		kind := n.Kind()
		switch {
		case kind == "decimal_integer_literal" || kind == "integer" || kind == "number":
			if code, err := strconv.Atoi(n.Text()); err == nil && code >= 100 && code <= 599 && statusContexts[takenBy(n)] {
				out = append(out, statusUse{code, spanOf(n), isSetter(n)})
			}
		case isName(n):
			if code, ok := constant(f, n); ok {
				if statusExceptions[n.Text()] != 0 || statusContexts[takenBy(n)] {
					out = append(out, statusUse{code, spanOf(n), isSetter(n)})
				}
			}
		}
		if c, ok := asCall(n); ok && statusSetters[c.name] {
			args := n.Field("arguments").NamedChildren()
			if len(args) == 1 && len(statuses(f, spanOf(args[0]))) == 0 && !readable(f, args[0]) {
				out = append(out, statusUse{code: 0, at: spanOf(args[0])})
			}
		}
		// A response built without a readable status sends one all the same.
		if c, ok := asCall(n); ok && builds(c) && len(statuses(f, spanOf(n.Field("arguments")))) == 0 {
			out = append(out, statusUse{code: 0, at: spanOf(n)})
		}
	}
	return out
}

// builds reports whether a call makes a response other than through "status".
func builds(c call) bool {
	if c.creates {
		return c.name == responseType
	}
	return c.receiver.Text() == responseType && !statusSetters[c.name]
}

// isSetter reports whether a value is given to a status method of an object.
func isSetter(n syntax.Node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		if c, ok := asCall(p); ok {
			return (c.name == "status" || c.name == "sendStatus") && !c.receiver.IsZero() &&
				c.receiver.Text() != responseType
		}
	}
	return false
}

// readable reports whether an argument of a status setter is itself a status.
func readable(f *reader.File, arg syntax.Node) bool {
	switch arg.Kind() {
	case "decimal_integer_literal", "integer", "number":
		return true
	case "identifier":
		_, ok := constant(f, arg)
		return ok
	case "field_access", "member_expression", "attribute":
		c := arg.NamedChildren()
		_, ok := constant(f, c[len(c)-1])
		return ok
	}
	return false
}

func codes(uses []statusUse) []int {
	var out []int
	for _, u := range uses {
		out = append(out, u.code)
	}
	slices.Sort(out)
	return slices.Compact(out)
}
