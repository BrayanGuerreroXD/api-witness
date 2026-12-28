package scenario

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"strconv"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/ast"
	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/parser"
	"github.com/goccy/go-yaml/token"
)

// maxDepth bounds the nesting of a document.
const maxDepth = 64

var jsonNumber = regexp.MustCompile(`^-?(0|[1-9][0-9]*)(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)

// parseTree turns one YAML document into a tree.
func parseTree(text string) (root *node, problem *Problem) {
	// The parser must never take the process down on a hostile file.
	defer func() {
		if r := recover(); r != nil {
			root, problem = nil, &Problem{Message: "the file is not valid YAML"}
		}
	}()
	tokens := lexer.Tokenize(text)
	if p := screen(tokens); p != nil {
		return nil, p
	}
	file, err := parser.Parse(tokens, parser.ParseComments)
	if err != nil {
		return nil, syntaxProblem(err)
	}
	var bodies []ast.Node
	for _, doc := range file.Docs {
		if doc.Body != nil && doc.Body.Type() != ast.CommentType {
			bodies = append(bodies, doc.Body)
		}
	}
	if len(bodies) != 1 {
		return nil, &Problem{Line: 1, Column: 1, Message: "the file must hold exactly one YAML document"}
	}
	root, err = convert(bodies[0], 0)
	if err != nil {
		var located *locatedError
		if errors.As(err, &located) {
			return nil, &located.problem
		}
		return nil, &Problem{Message: err.Error()}
	}
	return root, nil
}

// screen rejects, before parsing, what a scenario never needs and could be used
// to exhaust memory: anchors, aliases, tags and very deep nesting.
func screen(tokens token.Tokens) *Problem {
	depth, lastLine := 0, 0
	for _, tk := range tokens {
		at := Problem{Line: tk.Position.Line, Column: tk.Position.Column}
		first := at.Line != lastLine
		lastLine = at.Line
		switch tk.Type {
		case token.AnchorType, token.AliasType, token.MergeKeyType:
			at.Message = "anchors, aliases and merge keys are not allowed"
		case token.TagType:
			at.Message = "tags are not allowed"
		case token.MappingKeyType:
			at.Message = "complex keys are not allowed"
		case token.SequenceStartType, token.MappingStartType:
			depth++
		case token.SequenceEndType, token.MappingEndType:
			depth--
		}
		deepBlock := at.Column > 2*maxDepth && (first || tk.Type == token.SequenceEntryType)
		if at.Message == "" && (depth > maxDepth || deepBlock) {
			at.Message = "the document is nested too deeply"
		}
		if at.Message != "" {
			return &at
		}
	}
	return nil
}

func syntaxProblem(err error) *Problem {
	var yamlErr yaml.Error
	if errors.As(err, &yamlErr) {
		p := &Problem{Message: yamlErr.GetMessage()}
		if tk := yamlErr.GetToken(); tk != nil {
			p.Line, p.Column = tk.Position.Line, tk.Position.Column
		}
		return p
	}
	return &Problem{Message: err.Error()}
}

type locatedError struct{ problem Problem }

func (e *locatedError) Error() string { return e.problem.Message }

func errorAt(n ast.Node, format string, args ...any) error {
	p := Problem{Message: fmt.Sprintf(format, args...)}
	if tk := n.GetToken(); tk != nil {
		p.Line, p.Column = tk.Position.Line, tk.Position.Column
	}
	return &locatedError{p}
}

func convert(n ast.Node, depth int) (*node, error) {
	if depth > maxDepth {
		return nil, errorAt(n, "the document is nested too deeply")
	}
	switch v := n.(type) {
	case *ast.MappingNode:
		return convertMapping(n, v.Values, v.IsFlowStyle, depth)
	case *ast.MappingValueNode:
		return convertMapping(n, []*ast.MappingValueNode{v}, false, depth)
	case *ast.SequenceNode:
		return convertSequence(v, depth)
	}
	out := &node{kind: scalarNode}
	tk := n.GetToken()
	out.line, out.col = tk.Position.Line, tk.Position.Column
	switch v := n.(type) {
	case *ast.StringNode:
		out.scalar = v.Value
		// Integers too large for the parser arrive as plain strings.
		if tk.Type == token.StringType && jsonNumber.MatchString(v.Value) {
			out.scalar = json.Number(v.Value)
		}
	case *ast.LiteralNode:
		out.scalar = v.Value.Value
	case *ast.IntegerNode:
		out.scalar = number(tk.Value, fmt.Sprint(v.Value))
	case *ast.FloatNode:
		if math.IsInf(v.Value, 0) || math.IsNaN(v.Value) {
			return nil, errorAt(n, "infinity and not-a-number are not allowed")
		}
		out.scalar = number(tk.Value, strconv.FormatFloat(v.Value, 'g', -1, 64))
	case *ast.BoolNode:
		out.scalar = v.Value
	case *ast.NullNode:
	default:
		return nil, errorAt(n, "this kind of YAML value is not allowed")
	}
	if num, ok := out.scalar.(json.Number); ok {
		if _, ok := rat(num); !ok {
			return nil, errorAt(n, "the number is out of range")
		}
	}
	return out, nil
}

// number keeps the text of a number as written when JSON accepts it, so that no
// precision is lost.
func number(written, parsed string) json.Number {
	if jsonNumber.MatchString(written) {
		return json.Number(written)
	}
	return json.Number(parsed)
}

func convertMapping(n ast.Node, values []*ast.MappingValueNode, flow bool, depth int) (*node, error) {
	out := &node{kind: mapNode, flow: flow}
	if flow {
		out.line, out.col = n.GetToken().Position.Line, n.GetToken().Position.Column
	}
	seen := map[string]bool{}
	for _, entry := range values {
		tk := entry.Key.GetToken()
		key := tk.Value
		if seen[key] {
			return nil, errorAt(entry.Key, "key %q is written twice", key)
		}
		seen[key] = true
		value, err := convert(entry.Value, depth+1)
		if err != nil {
			return nil, err
		}
		out.keys = append(out.keys, key)
		out.items = append(out.items, value)
		out.entryLine = append(out.entryLine, tk.Position.Line)
		out.entryCol = append(out.entryCol, tk.Position.Column)
	}
	return out, nil
}

func convertSequence(v *ast.SequenceNode, depth int) (*node, error) {
	out := &node{kind: seqNode, flow: v.IsFlowStyle}
	if v.IsFlowStyle {
		out.line, out.col = v.Start.Position.Line, v.Start.Position.Column
	}
	for i, item := range v.Values {
		value, err := convert(item, depth+1)
		if err != nil {
			return nil, err
		}
		out.items = append(out.items, value)
		if !v.IsFlowStyle && i < len(v.Entries) && v.Entries[i].Start != nil {
			out.entryLine = append(out.entryLine, v.Entries[i].Start.Position.Line)
			out.entryCol = append(out.entryCol, v.Entries[i].Start.Position.Column)
		}
	}
	return out, nil
}
