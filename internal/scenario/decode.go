package scenario

import (
	"encoding/json"
	"fmt"
	"strings"
)

// MaxFileSize is the largest scenario file that is read.
const MaxFileSize = 1 << 20

// Problem is one reason a file cannot be read.
type Problem struct {
	Line    int // starting at 1; 0 when unknown
	Column  int
	Path    string // place in the document, such as steps[0].assert[1]
	Message string
}

// DecodeError reports why a scenario file cannot be read. Its messages name the
// file, line and column.
type DecodeError struct {
	File     string
	Problems []Problem
}

func (e *DecodeError) Error() string {
	lines := make([]string, len(e.Problems))
	for i, p := range e.Problems {
		at := e.File
		if p.Line > 0 {
			at += fmt.Sprintf(":%d:%d", p.Line, p.Column)
		}
		lines[i] = at + ": " + p.Message
	}
	return strings.Join(lines, "\n")
}

// Document is a scenario together with where each part of it was written.
type Document struct {
	Scenario Scenario
	root     *node
	lines    map[string]position
}

type position struct{ line, col int }

// Line returns the line where the part at path, such as "steps[0].assert[1]",
// is written, or that of the closest enclosing part.
func (d *Document) Line(path string) int {
	for {
		if p, ok := d.lines[path]; ok {
			return p.line
		}
		cut := strings.LastIndexAny(path, ".[")
		if cut < 0 {
			return d.lines[""].line
		}
		path = path[:cut]
	}
}

// Decode reads a scenario file strictly: unknown keys, duplicate keys, aliases,
// tags and more than one document are errors. file is used in messages only.
// Every error is a *DecodeError.
func Decode(file string, data []byte) (*Document, error) {
	fail := func(problems ...Problem) (*Document, error) {
		return nil, &DecodeError{File: file, Problems: problems}
	}
	if len(data) > MaxFileSize {
		return fail(Problem{Message: fmt.Sprintf("the file is larger than %d bytes", MaxFileSize)})
	}
	root, problem := parseTree(normalizeText(data))
	if problem != nil {
		return fail(*problem)
	}
	doc := &Document{root: root, lines: map[string]position{}}
	doc.index(root, "", position{1, 1})

	plain := root.plain()
	problems, err := checkSchema(doc, plain)
	if err != nil {
		return fail(Problem{Message: err.Error()})
	}
	if len(problems) > 0 {
		return fail(problems...)
	}
	encoded, err := json.Marshal(plain)
	if err != nil {
		return fail(Problem{Message: fmt.Sprintf("convert the document: %v", err)})
	}
	if err := decodeJSON(encoded, &doc.Scenario); err != nil {
		return fail(Problem{Line: 1, Column: 1, Message: fmt.Sprintf("decode the scenario: %v", err)})
	}
	return doc, nil
}

func (d *Document) index(n *node, path string, at position) {
	d.lines[path] = at
	for i, item := range n.items {
		next := position{item.line, item.col}
		if i < len(n.entryLine) {
			next = position{n.entryLine[i], n.entryCol[i]}
		}
		if next.line == 0 {
			next = at
		}
		if n.kind == mapNode {
			d.index(item, joinKey(path, n.keys[i]), next)
		} else {
			d.index(item, fmt.Sprintf("%s[%d]", path, i), next)
		}
	}
}

func joinKey(path, key string) string {
	if path == "" {
		return key
	}
	return path + "." + key
}

// normalizeText removes a byte order mark and uses "\n" line endings.
func normalizeText(data []byte) string {
	text := strings.TrimPrefix(string(data), "\ufeff")
	return strings.ReplaceAll(text, "\r\n", "\n")
}
