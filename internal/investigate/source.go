package investigate

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// SourceIndex is what the checker reads of a project; *reader.Index is one.
// Excluded and secret files are in Skipped and nowhere else.
type SourceIndex interface {
	Files() []string
	File(path string) (*reader.File, bool)
	TextFile(path string) (string, bool)
	Snippet(path string, start, end int) (string, bool)
	Resolve(fromFile, name string) (reader.Symbol, bool)
	Skipped() []reader.Skipped
}

// span is a range of bytes of a file; end is exclusive.
type span struct{ start, end int }

func (s span) holds(o span) bool { return o.start >= s.start && o.end <= s.end }

func spanOf(n syntax.Node) span {
	r := n.Range()
	return span{r.StartByte, r.EndByte}
}

// nodes returns the nodes of a file that lie inside a range, in source order.
func nodes(f *reader.File, in span, keep func(syntax.Node) bool) []syntax.Node {
	var out []syntax.Node
	var visit func(syntax.Node)
	visit = func(n syntax.Node) {
		at := spanOf(n)
		if at.start >= in.end || at.end <= in.start {
			return // nothing below lies inside either
		}
		if in.holds(at) && keep(n) {
			out = append(out, n)
		}
		for _, c := range n.Children() {
			visit(c)
		}
	}
	visit(f.Tree.Root())
	return out
}

// isName reports whether a node is an identifier of code; comments and string
// contents hold none.
func isName(n syntax.Node) bool { return strings.HasSuffix(n.Kind(), "identifier") }

func lastName(text string) string {
	if i := strings.LastIndexAny(text, ".#"); i >= 0 {
		text = text[i+1:]
	}
	return text
}

type lexeme struct {
	text string
	at   span
}

// lex splits text into words and single other characters, dropping all white
// space, so that quotes are compared ignoring only white space.
func lex(text string, offset int) []lexeme {
	word := func(r rune) bool {
		return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
	}
	var out []lexeme
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		end := i + size
		switch {
		case unicode.IsSpace(r) || r == '\uFEFF':
			i = end
			continue
		case word(r):
			for end < len(text) {
				next, n := utf8.DecodeRuneInString(text[end:])
				if !word(next) {
					break
				}
				end += n
			}
		}
		out = append(out, lexeme{text[i:end], span{offset + i, offset + end}})
		i = end
	}
	return out
}

// find returns the bytes of the first place where the quote stands in text.
func find(text []lexeme, quote []lexeme) (span, bool) {
	for i := 0; len(quote) > 0 && i+len(quote) <= len(text); i++ {
		if slices.EqualFunc(text[i:i+len(quote)], quote, func(a, b lexeme) bool { return a.text == b.text }) {
			return span{text[i].at.start, text[i+len(quote)-1].at.end}, true
		}
	}
	return span{}, false
}

// lineSpan returns the bytes of lines start to end, which must exist.
func lineSpan(text string, start, end int) span {
	at, line, out := 0, 1, span{0, len(text)}
	for {
		if line == start {
			out.start = at
		}
		i := strings.IndexByte(text[at:], '\n')
		if i < 0 {
			return out
		}
		at += i + 1
		if line == end {
			out.end = at
			return out
		}
		line++
	}
}

// declaration returns the bytes of a symbol with its decorators, and where its
// header ends: the start of the body, or the end.
func declaration(s reader.Symbol) (all span, headerEnd int) {
	node := s.Node
	if node.Kind() == "variable_declarator" {
		node = node.Parent()
	}
	switch parent := node.Parent(); parent.Kind() {
	case "decorated_definition", "export_statement":
		node = parent
	}
	all = spanOf(node)
	siblings := node.Parent().Children()
	for i, sibling := range siblings {
		if spanOf(sibling) != spanOf(node) || sibling.Kind() != node.Kind() {
			continue
		}
		for j := i - 1; j >= 0; j-- {
			if k := siblings[j].Kind(); k == "decorator" {
				all.start = spanOf(siblings[j]).start
			} else if !strings.HasSuffix(k, "comment") {
				break
			}
		}
		break
	}
	body := s.Node.Field("body")
	if body.IsZero() {
		body = s.Node.Field("value").Field("body")
	}
	if body.IsZero() {
		return all, all.end
	}
	return all, spanOf(body).start
}

// marker is an annotation or a decorator.
type marker struct {
	name string
	args syntax.Node // zero when it has none
	at   span
}

func markers(f *reader.File, in span) []marker {
	var out []marker
	for _, n := range nodes(f, in, func(n syntax.Node) bool {
		k := n.Kind()
		return k == "annotation" || k == "marker_annotation" || k == "decorator"
	}) {
		m := marker{at: spanOf(n)}
		if n.Kind() == "decorator" {
			expr := syntax.Node{}
			if c := n.NamedChildren(); len(c) > 0 {
				expr = c[0]
			}
			if fn := expr.Field("function"); !fn.IsZero() {
				m.args, expr = expr.Field("arguments"), fn
			}
			m.name = lastName(expr.Text())
		} else {
			m.name, m.args = lastName(n.Field("name").Text()), n.Field("arguments")
		}
		out = append(out, m)
	}
	return out
}
