package investigate

import (
	"slices"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// telling reports whether a quoted range holds an identifier that is not part
// of an import or package line.
func telling(f *reader.File, q span) bool {
	return slices.ContainsFunc(nodes(f, q, isName), func(n syntax.Node) bool {
		for p := n.Parent(); !p.IsZero(); p = p.Parent() {
			switch p.Kind() {
			case "import_declaration", "import_statement", "import_from_statement", "package_declaration":
				return false
			}
		}
		return true
	})
}

// conclusion checks that the verified steps support what is concluded. Only
// what the steps can show is accepted.
func (c *checker) conclusion(trace Trace, links []*link) {
	k := trace.Conclusion
	last := links[len(links)-1]
	throws := slices.IndexFunc(links, func(l *link) bool { return l.step.Relation == RelThrows })
	if throws >= 0 {
		for i := throws + 1; i < len(links); i++ {
			r := links[i].step.Relation
			if r != RelHandledBy && (r != RelReturns || !links[i].to.same(links[i].from)) {
				c.fail(CheckChain, i+1, "after \"throws\" only \"handled_by\", or \"returns\" from a handler to itself, "+
					"may follow: remove the other steps")
				return
			}
		}
		c.escapes(links, throws)
	}
	extra := func(fields ...string) {
		if slices.ContainsFunc(fields, func(f string) bool { return f != "" }) {
			c.fail(CheckSchema, 0, "the conclusion of kind %q states more than the checker can verify: an outcome has "+
				"operation, condition and status; a call has from and to; a response_schema has operation, condition "+
				"success and schema", k.Kind)
		}
	}
	number := ""
	if k.Status != 0 {
		number = "status"
	}
	switch knowledge.FactKind(k.Kind) {
	case knowledge.KindOutcome:
		extra(k.Schema, k.From, k.To)
		c.condition(k, links, throws)
		c.status(k, links)
	case knowledge.KindCall:
		extra(k.Schema, k.Condition, number)
		if k.From == "" || k.To == "" || !c.names(k.From, links[0].from) || !c.names(k.To, last.to) ||
			slices.ContainsFunc(links, func(l *link) bool {
				return l.step.Relation != RelCalls && l.step.Relation != RelImplements
			}) {
			c.fail(CheckChain, 0, "set conclusion.from to the from of step 1 and conclusion.to to the to of the last "+
				"step, using only \"calls\" and \"implements\" steps")
		}
	case knowledge.KindResponseSchema:
		extra(k.From, k.To, number)
		if k.Condition != string(knowledge.ConditionSuccess) || k.Schema == "" || last.step.Relation != RelReturns ||
			last.to.same(last.from) || !isType(last.to.first()) || !c.names(k.Schema, last.to) {
			c.fail(CheckChain, len(links), "a response_schema conclusion has condition success, schema the type, and a "+
				"last step \"returns\" from a method to that type")
		}
	default:
		c.fail(CheckSchema, 0, "a trace cannot show a %q; conclude an outcome, a call or a response schema", k.Kind)
	}
}

func (c *checker) names(name string, t target) bool {
	got, err := c.p.lookup(name)
	return err == nil && got.same(t)
}

// escapes rejects a trace whose exception may be caught on the way.
func (c *checker) escapes(links []*link, throws int) {
	thrown := links[throws].to
	lineage := []ancestor{{name: thrown.qualified}}
	if len(thrown.decls) > 0 {
		lineage = c.p.lineage(thrown.first())
	}
	for i, l := range links[:throws+1] {
		if (l.step.Relation == RelCalls || l.step.Relation == RelThrows) && c.p.caught(l.file, l.quote, lineage) {
			c.fail(CheckChain, i+1, "the quoted statement is inside a try block that may catch the exception, so "+
				"this cannot be shown along this path")
		}
	}
}

func (c *checker) condition(k Conclusion, links []*link, throws int) {
	condition := knowledge.Condition(k.Condition)
	if symbol, ok := condition.ExceptionSymbol(); ok {
		if throws < 0 || !c.names(symbol, links[throws].to) {
			c.fail(CheckChain, 0, "no \"throws\" step shows the exception %q of the condition: add that step, or change "+
				"the condition", short(symbol))
			return
		}
		last := links[len(links)-1]
		if links[throws].to.external == "" && last.step.Relation == RelThrows {
			c.fail(CheckChain, len(links), "add the \"handled_by\" step that gives the exception its status")
		}
		return
	}
	if condition == knowledge.ConditionSuccess {
		if throws >= 0 || k.Status < 200 || k.Status > 299 {
			c.fail(CheckStatus, 0, "success is a 2xx status reached without an exception; for a thrown one use the "+
				"condition exception:Name")
		}
		return
	}
	if !slices.Contains(conditionStatuses[k.Condition], k.Status) {
		c.fail(CheckStatus, 0, "the condition %q does not go with status %d, only with %v", short(k.Condition), k.Status,
			conditionStatuses[k.Condition])
	}
}

// status checks that the last citation states the status, and that the code
// around it states no other one (IN-6).
func (c *checker) status(k Conclusion, links []*link) {
	n := len(links)
	last := links[n-1]
	quoted := codes(statuses(last.file, last.quote))
	if !slices.Equal(quoted, []int{k.Status}) {
		c.fail(CheckStatus, n, "status %d must be the one status in the quoted code of the last step: quote only "+
			"the statement that gives it, as a number or a known constant", k.Status)
		return
	}
	decl, headerEnd := declaration(last.within)
	switch last.step.Relation {
	case RelThrows:
		if last.to.external == "" {
			c.fail(CheckStatus, n, "throwing %q states no status: add a \"handled_by\" step to what handles it",
				short(last.step.To))
		} else if !given(last, "throw_statement", "raise_statement") {
			c.fail(CheckStatus, n, "quote the throw statement with the status written in it")
		}
		return
	case RelReturns:
		handled := slices.ContainsFunc(links, func(l *link) bool { return l.step.Relation == RelHandledBy })
		sent := given(last, "return_statement") ||
			slices.ContainsFunc(statuses(last.file, last.quote), func(u statusUse) bool { return u.setter })
		if sent && !handled {
			return
		}
		if !sent && !(span{decl.start, headerEnd}).holds(last.quote) {
			c.fail(CheckStatus, n, "quote the return statement or the annotation that states the status")
			return
		}
	case RelHandledBy:
	default:
		c.fail(CheckStatus, n, "end with the step that gives the status: \"returns\", \"handled_by\" or \"throws\"")
		return
	}
	// A handler or an annotation must leave no other status possible.
	if all := codes(statuses(last.file, decl)); len(all) != 1 && !isType(last.within) {
		c.fail(CheckStatus, n, "the code of %q states more than one status, so which one is sent cannot be "+
			"checked: do not claim it",
			short(last.within.Qualified))
	}
}

// given reports whether the quoted status is written in a statement of one of
// the kinds.
func given(l *link, kinds ...string) bool {
	decl, _ := declaration(l.within)
	statements := nodes(l.file, decl, func(n syntax.Node) bool { return slices.Contains(kinds, n.Kind()) })
	return slices.ContainsFunc(statuses(l.file, l.quote), func(u statusUse) bool {
		return slices.ContainsFunc(statements, func(s syntax.Node) bool { return spanOf(s).holds(u.at) })
	})
}

// symbolName is the short, readable name of a symbol, as facts use it.
func symbolName(t target) string {
	if len(t.decls) == 0 {
		return t.qualified
	}
	s := t.first()
	if s.Owner != "" {
		return lastName(s.Owner) + "." + s.Name
	}
	return s.Name
}
