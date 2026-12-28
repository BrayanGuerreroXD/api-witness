package syntax

import (
	"cmp"
	"fmt"
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

// Query is a compiled tree query. It is immutable and safe for concurrent use.
type Query struct {
	lang Language
	raw  *ts.Query
}

// Match is one result of a query.
type Match struct {
	// Pattern is the index of the query pattern that matched.
	Pattern int
	// Captures holds the captured nodes by name, each list ordered by position.
	Captures map[string][]Node
}

// Capture returns the first node captured under name, or the zero Node.
func (m Match) Capture(name string) Node {
	if nodes := m.Captures[name]; len(nodes) > 0 {
		return nodes[0]
	}
	return Node{}
}

// Compile compiles a query written in the tree-sitter query language. The
// result only matches trees of the same language.
func Compile(lang Language, source string) (*Query, error) {
	g, err := grammar(lang)
	if err != nil {
		return nil, err
	}
	raw, err := ts.NewQuery(source, g)
	if err != nil {
		return nil, fmt.Errorf("syntax: compile %s query: %w", lang, err)
	}
	return &Query{lang: lang, raw: raw}, nil
}

// Matches returns the matches of the query in tree, ordered by the position of
// their captures and then by pattern. It returns nil for a closed tree or a
// tree of another language.
func (q *Query) Matches(tree *Tree) []Match {
	if q == nil || tree == nil || tree.raw == nil || tree.lang != q.lang {
		return nil
	}
	var found []ordered
	for _, m := range q.raw.Execute(tree.raw) {
		match := Match{Pattern: m.PatternIndex, Captures: map[string][]Node{}}
		var spans []Range
		for _, c := range m.Captures {
			node := tree.wrap(c.Node)
			if node.IsZero() {
				continue
			}
			match.Captures[c.Name] = append(match.Captures[c.Name], node)
			spans = append(spans, node.Range())
		}
		for _, nodes := range match.Captures {
			slices.SortStableFunc(nodes, func(a, b Node) int { return compareRanges(a.Range(), b.Range()) })
		}
		slices.SortFunc(spans, compareRanges)
		found = append(found, ordered{match: match, spans: spans})
	}
	slices.SortStableFunc(found, func(a, b ordered) int {
		return cmp.Or(
			slices.CompareFunc(a.spans, b.spans, compareRanges),
			cmp.Compare(a.match.Pattern, b.match.Pattern),
		)
	})
	var out []Match
	for _, f := range found {
		out = append(out, f.match)
	}
	return out
}

// ordered pairs a match with the sorted spans of its captures.
type ordered struct {
	match Match
	spans []Range
}

// compareRanges orders spans by start, then by end.
func compareRanges(a, b Range) int {
	return cmp.Or(cmp.Compare(a.StartByte, b.StartByte), cmp.Compare(a.EndByte, b.EndByte))
}
