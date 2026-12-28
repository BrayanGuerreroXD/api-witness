package fastapi

import (
	"regexp"
	"strings"
)

// caughtAs reads the name an except clause gives to what it caught.
var caughtAs = regexp.MustCompile(`\bas\s+(\w+)\s*:`)

// passesLibraryStatus reports a raise that passes on the status of an
// exception that only code of a library can have raised: it sits in an except
// clause, reads the status of what was caught, and every call of the try block
// goes to a library. Any call that might be of the project makes it false.
func (c *code) passesLibraryStatus(s *scope, raise nodeT) bool {
	clause := raise.Parent()
	for clause.Kind() != "except_clause" {
		if clause.IsZero() || clause.Kind() == "function_definition" {
			return false
		}
		clause = clause.Parent()
	}
	name := caughtAs.FindStringSubmatch(clause.Text())
	if name == nil || !strings.Contains(raise.Text(), name[1]+".status_code") {
		return false
	}
	calls, library := 0, true
	walkBody(clause.Parent().Field("body"), func(n nodeT) {
		if n.Kind() != "call" || n.Field("function").Text() == "super" {
			return
		}
		calls++
		library = library && c.callsLibrary(s, n.Field("function"))
	})
	return calls > 0 && library
}

// callsLibrary reports a callee that is certainly of a library.
func (c *code) callsLibrary(s *scope, callee nodeT) bool {
	if method, ok := strings.CutPrefix(callee.Text(), "super()."); ok {
		class := s.enclosingClass()
		if class == nil || strings.Contains(method, ".") {
			return false
		}
		fromLibrary := false
		for _, base := range c.lineage(class)[1:] {
			if base.kind == defLibrary {
				fromLibrary = true
				continue
			}
			if _, defined := c.member(base, method, 0); defined {
				return false // the project defines it
			}
		}
		return fromLibrary
	}
	d, ok := c.denote(s, callee.Text())
	return ok && d.kind == defLibrary
}
