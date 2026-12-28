package reader

import (
	"bytes"
	"path"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/reader/syntax"
)

// Symbol returns the declaration with a qualified name. When several share it,
// the first by path and position is returned.
func (ix *Index) Symbol(qualified string) (Symbol, bool) {
	if found := ix.symbols[qualified]; len(found) > 0 {
		return found[0], true
	}
	return Symbol{}, false
}

// TextFile returns the content of an indexed file, such as a build or property
// file. Environment, key and credential files are never indexed.
func (ix *Index) TextFile(path string) (string, bool) {
	f, ok := ix.files[path]
	if !ok {
		return "", false
	}
	return string(f.content), true
}

// Snippet returns lines start to end of a file, 1-based and inclusive, joined
// by "\n".
func (ix *Index) Snippet(path string, start, end int) (string, bool) {
	f, ok := ix.files[path]
	if !ok || start < 1 || end < start {
		return "", false
	}
	lines := bytes.SplitAfter(f.content, []byte("\n"))
	if len(lines) > 1 && len(lines[len(lines)-1]) == 0 {
		lines = lines[:len(lines)-1]
	}
	if end > len(lines) {
		return "", false
	}
	text := string(bytes.Join(lines[start-1:end], nil))
	return strings.TrimRight(strings.ReplaceAll(text, "\r\n", "\n"), "\r\n"), true
}

// Ref returns a reference to the lines of a node. An empty symbol becomes the
// file name. It returns the zero reference for a zero node or an unknown file.
func (ix *Index) Ref(path string, node syntax.Node, symbol string) knowledge.SourceRef {
	if node.IsZero() {
		return knowledge.SourceRef{}
	}
	r := node.Range()
	return ix.RefLines(path, r.StartLine, r.EndLine, symbol)
}

// RefLines is Ref for lines of a file without a tree.
func (ix *Index) RefLines(file string, start, end int, symbol string) knowledge.SourceRef {
	end = max(start, end)
	snippet, ok := ix.Snippet(file, start, end)
	if !ok {
		return knowledge.SourceRef{}
	}
	if symbol == "" {
		symbol = path.Base(file)
	}
	return knowledge.SourceRef{
		Path: file, StartLine: start, EndLine: end, Symbol: symbol, Hash: knowledge.HashSnippet(snippet),
	}
}

// ParseGaps returns one gap for each file with syntax errors (RD-4), in path
// order. Its source spans every damaged part and Candidates lists them when
// there are several.
func (ix *Index) ParseGaps() []knowledge.Gap {
	var gaps []knowledge.Gap
	for _, p := range ix.paths {
		f := ix.files[p]
		if f.Tree == nil || !f.Tree.HasErrors() {
			continue
		}
		var parts []knowledge.SourceRef
		start, end := 0, 0
		for _, r := range damaged(f) {
			if start == 0 || r.StartLine < start {
				start = r.StartLine
			}
			end = max(end, r.EndLine)
			parts = append(parts, ix.RefLines(p, r.StartLine, max(r.StartLine, r.EndLine), p))
		}
		gap := knowledge.Gap{
			ID:      knowledge.GapID(knowledge.GapParseError, "", p, p),
			Reason:  knowledge.GapParseError,
			Symbol:  p,
			Message: "Some of this file could not be parsed; declarations in it may be missing or misread.",
			Source:  ix.RefLines(p, start, end, p),
		}
		if len(parts) > 1 {
			gap.Candidates = parts
		}
		gaps = append(gaps, gap)
	}
	return gaps
}

// damaged returns the unreadable spans of a file. JavaScript and TypeScript
// recovery can fold later declarations into the broken statement, so there a
// span grows to the whole top-level statement.
func damaged(f *File) []syntax.Range {
	spans := f.Tree.Errors()
	if f.Language == syntax.Java || f.Language == syntax.Python {
		return spans
	}
	statements := f.Tree.Root().NamedChildren()
	for i, span := range spans {
		for _, s := range statements {
			if r := s.Range(); r.StartByte <= span.StartByte && span.EndByte <= r.EndByte {
				spans[i] = r
				break
			}
		}
	}
	return spans
}
