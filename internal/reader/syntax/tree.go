package syntax

import (
	"context"
	"fmt"
	"sync/atomic"

	ts "github.com/odvcencio/gotreesitter"
)

// Range is a span of source text. Lines are 1-based and both ends are
// inclusive. Bytes are offsets into the source, and EndByte is exclusive.
type Range struct {
	StartLine, EndLine int
	StartByte, EndByte int
}

// Tree is the parse result of one source file. A Tree and its nodes must be
// used by one goroutine at a time.
type Tree struct {
	lang    Language
	grammar *ts.Language
	src     []byte
	raw     *ts.Tree
}

// Parse parses src. A source with syntax errors is not an error: the tree holds
// what could be read and HasErrors reports true. The tree refers to src, which
// the caller must not change while the tree is in use. Call Close when done.
func Parse(ctx context.Context, lang Language, src []byte) (*Tree, error) {
	g, err := grammar(lang)
	if err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("syntax: parse %s: %w", lang, err)
	}

	// The parser polls the flag atomically, so cancellation stops a long parse.
	var cancelled uint32
	stop := context.AfterFunc(ctx, func() { atomic.StoreUint32(&cancelled, 1) })
	defer stop()

	parser := ts.NewParser(g)
	parser.SetCancellationFlag(&cancelled)
	raw, err := parser.Parse(src)
	if ctxErr := ctx.Err(); ctxErr != nil {
		raw.Release()
		return nil, fmt.Errorf("syntax: parse %s: %w", lang, ctxErr)
	}
	if err != nil {
		return nil, fmt.Errorf("syntax: parse %s: %w", lang, err)
	}
	return &Tree{lang: lang, grammar: g, src: src, raw: raw}, nil
}

// Close releases the memory of the tree. Nodes taken from the tree must not be
// used afterwards. Calling Close more than once is safe.
func (t *Tree) Close() {
	if t == nil || t.raw == nil {
		return
	}
	t.raw.Release()
	t.raw, t.src = nil, nil
}

// Root returns the root node, or the zero Node when there is none.
func (t *Tree) Root() Node {
	if t == nil || t.raw == nil {
		return Node{}
	}
	return t.wrap(t.raw.RootNode())
}

// HasErrors reports whether some part of the source could not be read, either
// because of a syntax error or because the parser stopped before the end.
func (t *Tree) HasErrors() bool {
	if t == nil || t.raw == nil {
		return false
	}
	root := t.raw.RootNode()
	return t.raw.ParseStoppedEarly() || (root != nil && root.HasError())
}

// Errors returns the spans that could not be read, ordered by position. It is
// not empty when HasErrors is true.
func (t *Tree) Errors() []Range {
	if !t.HasErrors() {
		return nil
	}
	var out []Range
	var walk func(n *ts.Node)
	walk = func(n *ts.Node) {
		if n.IsError() || n.IsMissing() {
			out = append(out, t.wrap(n).Range())
			return
		}
		for i := range n.ChildCount() {
			if c := n.Child(i); c != nil && (c.HasError() || c.IsError() || c.IsMissing()) {
				walk(c)
			}
		}
	}
	root := t.raw.RootNode()
	if root != nil {
		walk(root)
	}
	if len(out) == 0 {
		// The damage has no node of its own: report the whole file.
		out = append(out, Range{StartLine: 1, EndLine: lineCount(t.src), EndByte: len(t.src)})
	}
	return out
}

func (t *Tree) wrap(n *ts.Node) Node {
	if n == nil {
		return Node{}
	}
	return Node{tree: t, raw: n}
}

// lineCount returns the number of lines in src, at least one.
func lineCount(src []byte) int {
	lines := 1
	for i, b := range src {
		if b == '\n' && i < len(src)-1 {
			lines++
		}
	}
	return lines
}

// Node is one element of a Tree. The zero Node means "no node": all its methods
// return zero values, so lookups can be chained without checks.
type Node struct {
	tree *Tree
	raw  *ts.Node
}

// IsZero reports whether n refers to no node, or to a node of a closed tree.
func (n Node) IsZero() bool { return n.raw == nil || n.tree == nil || n.tree.raw == nil }

// Kind returns the grammar name of the node, such as "method_declaration".
func (n Node) Kind() string {
	if n.IsZero() {
		return ""
	}
	return n.raw.Type(n.tree.grammar)
}

// Text returns the source text covered by the node.
func (n Node) Text() string {
	if n.IsZero() {
		return ""
	}
	return n.raw.Text(n.tree.src)
}

// Field returns the child stored under a grammar field, such as "name".
func (n Node) Field(name string) Node {
	if n.IsZero() {
		return Node{}
	}
	return n.tree.wrap(n.raw.ChildByFieldName(name, n.tree.grammar))
}

// Children returns all children, including punctuation and keywords.
func (n Node) Children() []Node {
	if n.IsZero() {
		return nil
	}
	var out []Node
	for i := range n.raw.ChildCount() {
		if c := n.raw.Child(i); c != nil {
			out = append(out, n.tree.wrap(c))
		}
	}
	return out
}

// NamedChildren returns the children that are named grammar elements.
func (n Node) NamedChildren() []Node {
	if n.IsZero() {
		return nil
	}
	var out []Node
	for i := range n.raw.NamedChildCount() {
		if c := n.raw.NamedChild(i); c != nil {
			out = append(out, n.tree.wrap(c))
		}
	}
	return out
}

// Parent returns the parent node, or the zero Node for the root.
func (n Node) Parent() Node {
	if n.IsZero() {
		return Node{}
	}
	return n.tree.wrap(n.raw.Parent())
}

// Range returns the span of the node.
func (n Node) Range() Range {
	if n.IsZero() {
		return Range{}
	}
	start, end := n.raw.StartPoint(), n.raw.EndPoint()
	r := Range{
		StartLine: int(start.Row) + 1,
		EndLine:   int(end.Row) + 1,
		StartByte: int(n.raw.StartByte()),
		EndByte:   int(n.raw.EndByte()),
	}
	// A node that ends with a line break does not reach the next line.
	if end.Column == 0 && r.EndByte > r.StartByte {
		r.EndLine--
	}
	return r
}
