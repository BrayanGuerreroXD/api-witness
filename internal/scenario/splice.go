package scenario

import (
	"cmp"
	"slices"
	"strings"
)

// entry returns the lines of element i of parent, changed to hold wanted.
func (p *patcher) entry(seg segment, parent *node, i int, wanted *node) []string {
	old := parent.items[i]
	lines := slices.Clone(p.lines[seg.start:seg.end])
	if equalNodes(old, wanted) {
		return lines
	}
	at := parent.entryLine[i] - 1
	if old.kind == wanted.kind && old.kind != scalarNode && !old.flow && len(old.entryLine) > 0 {
		if out, ok := p.block(seg, at, parent.kind, old, wanted); ok {
			return out
		}
	} else if edits, ok := p.edits(old, wanted); ok && p.apply(lines, seg, edits) {
		return lines
	}

	// Rewrite the whole element, keeping the comments around it.
	prefix := string([]rune(p.lines[at])[:parent.entryCol[i]-1])
	indent := len([]rune(prefix))
	var written []string
	if parent.kind == mapNode {
		written = emitEntry(parent.keys[i], wanted, indent)
	} else {
		written = emitItem(wanted, indent)
	}
	written[0] = prefix + written[0][indent:]
	out := append(slices.Clone(p.lines[seg.start:at]), written...)
	return append(out, p.lines[max(at+1, p.contentEnd(seg)):seg.end]...)
}

// block patches a nested block collection in place.
func (p *patcher) block(seg segment, at int, parent nodeKind, old, wanted *node) ([]string, bool) {
	start := seg.start
	var head []string
	if parent == mapNode {
		// The collection starts below its key.
		if old.entryLine[0]-1 <= at {
			return nil, false
		}
		start = at + 1
		head = p.lines[seg.start:start]
	}
	var out []string
	var ok bool
	if old.kind == mapNode {
		out, ok = p.mapping(start, seg.end, old, wanted)
	} else {
		out, ok = p.sequence(start, seg.end, old, wanted)
	}
	return append(slices.Clone(head), out...), ok
}

// edit replaces one value written on one line. Columns count characters from 1.
type edit struct {
	line, col int
	old       *node
	text      string
}

// edits lists the replacements that turn a scalar or a flow collection into
// wanted without touching anything else.
func (p *patcher) edits(old, wanted *node) ([]edit, bool) {
	if equalNodes(old, wanted) {
		return nil, true
	}
	if old.line == 0 {
		return nil, false
	}
	if old.kind == scalarNode && wanted.kind == scalarNode {
		return []edit{{old.line, old.col, old, scalarText(wanted.scalar)}}, true
	}
	if old.kind != wanted.kind || !old.flow {
		return nil, false
	}
	if len(old.items) == len(wanted.items) && (old.kind == seqNode || sameKeys(old, wanted)) {
		var all []edit
		for i, item := range old.items {
			other := wanted.items[i]
			if old.kind == mapNode {
				other = wanted.child(old.keys[i])
			}
			some, ok := p.edits(item, other)
			if !ok {
				return nil, false
			}
			all = append(all, some...)
		}
		return all, true
	}
	return []edit{{old.line, old.col, old, jsonText(wanted.plain())}}, true
}

// apply makes the edits on the lines of a segment, from right to left.
func (p *patcher) apply(lines []string, seg segment, edits []edit) bool {
	slices.SortFunc(edits, func(a, b edit) int { return cmp.Or(a.line-b.line, b.col-a.col) })
	for _, e := range edits {
		i := e.line - 1 - seg.start
		if i < 0 || i >= len(lines) {
			return false
		}
		line := []rune(lines[i])
		from := e.col - 1
		if from < 0 || from >= len(line) {
			return false
		}
		to, ok := valueEnd(line, from, e.old)
		if !ok {
			return false
		}
		text := e.text
		// A plain scalar inside a flow collection cannot hold its separators.
		if e.old.kind == scalarNode && strings.ContainsAny(text, "{}[],") && !strings.HasPrefix(text, `"`) {
			text = jsonText(text)
		}
		lines[i] = string(line[:from]) + text + string(line[to:])
	}
	return true
}

// valueEnd finds where the value that starts at from ends on its line.
func valueEnd(line []rune, from int, old *node) (int, bool) {
	first := line[from]
	if old.kind != scalarNode || first == '"' || first == '\'' {
		depth := 0
		var quote rune
		for i := from; i < len(line); i++ {
			switch c := line[i]; {
			case quote == '"' && c == '\\':
				i++
				continue
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case c == '"' || c == '\'':
				quote = c
				continue
			case c == '{' || c == '[':
				depth++
			case c == '}' || c == ']':
				depth--
			}
			if quote == 0 && depth == 0 {
				return i + 1, true
			}
		}
		return 0, false
	}
	if first == '|' || first == '>' {
		return 0, false
	}
	// A plain scalar ends before a comment or, in a flow collection, before a
	// separator. The result of the patch is verified by reading it back.
	flow := strings.ContainsAny(string(line[:from]), "{[")
	end := from
	for end < len(line) {
		c := line[end]
		comment := c == '#' && end > from && (line[end-1] == ' ' || line[end-1] == '\t')
		if comment || (flow && strings.ContainsRune(",}]", c)) {
			break
		}
		end++
	}
	for end > from && (line[end-1] == ' ' || line[end-1] == '\t') {
		end--
	}
	return end, end > from
}

// sameKeys reports whether two mappings have the same keys, in any order.
func sameKeys(a, b *node) bool {
	return !slices.ContainsFunc(a.keys, func(key string) bool { return b.child(key) == nil })
}
