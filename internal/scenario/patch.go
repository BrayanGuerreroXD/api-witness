package scenario

import (
	"slices"
	"strings"
)

// patcher rewrites the lines of a file. Positions of the old tree refer to
// these lines, which are never changed in place.
type patcher struct{ lines []string }

// patch changes the text of doc to hold s. It reports false when the change
// cannot be made while keeping the rest of the text.
func patch(doc *Document, original []byte, s Scenario) ([]byte, bool, error) {
	wanted, err := treeOf(s)
	if err != nil {
		return nil, false, err
	}
	text := strings.TrimSuffix(normalizeText(original), "\n")
	p := &patcher{lines: strings.Split(text, "\n")}
	if doc.root.kind != mapNode || doc.root.flow {
		return nil, false, nil
	}
	lines, ok := p.mapping(0, len(p.lines), doc.root, wanted)
	if !ok {
		return nil, false, nil
	}
	out := strings.Join(lines, "\n") + "\n"
	if strings.Contains(string(original), "\r\n") {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	if strings.HasPrefix(string(original), "\ufeff") {
		out = "\ufeff" + out
	}
	return []byte(out), true, nil
}

// segment is the lines of one entry of a block collection, from the comments
// above it to the line before the next entry's.
type segment struct{ start, end int }

// segments splits lines[start:end] among the entries of a block collection.
func (p *patcher) segments(start, end int, n *node) ([]segment, bool) {
	if len(n.entryLine) != len(n.items) || len(n.items) == 0 {
		return nil, false
	}
	out := make([]segment, len(n.items))
	for i := range n.items {
		at := n.entryLine[i] - 1
		if at < start || at >= end {
			return nil, false
		}
		if i == 0 {
			out[i].start = start
			continue
		}
		for at-1 > n.entryLine[i-1]-1 && blankOrComment(p.lines[at-1]) {
			at--
		}
		out[i].start = at
		out[i-1].end = at
	}
	out[len(out)-1].end = end
	return out, true
}

func blankOrComment(line string) bool {
	line = strings.TrimSpace(line)
	return line == "" || strings.HasPrefix(line, "#")
}

// contentEnd returns the line after the last one of the segment that is neither
// blank nor a comment.
func (p *patcher) contentEnd(s segment) int {
	end := s.end
	for end > s.start && blankOrComment(p.lines[end-1]) {
		end--
	}
	return end
}

// mapping patches a block mapping. Keys keep the order of the file; new keys
// follow the key that precedes them in the wanted order.
func (p *patcher) mapping(start, end int, old, wanted *node) ([]string, bool) {
	segs, ok := p.segments(start, end, old)
	if !ok {
		return nil, false
	}
	order := slices.Clone(old.keys)
	order = slices.DeleteFunc(order, func(key string) bool {
		return wanted.child(key) == nil && !isZero(old.child(key))
	})
	previous := ""
	for _, key := range wanted.keys {
		if !slices.Contains(order, key) {
			at := len(order)
			if i := slices.Index(order, previous); i >= 0 {
				at = i + 1
			} else if len(order) > 0 {
				at = 1
			}
			order = slices.Insert(order, at, key)
		}
		previous = key
	}
	// The first key may share its line with the dash of a sequence, so it
	// cannot move or go.
	dashed := strings.HasPrefix(strings.TrimSpace(p.lines[old.entryLine[0]-1]), "- ")
	if len(order) == 0 || (dashed && order[0] != old.keys[0]) {
		return nil, false
	}

	indent := old.entryCol[0] - 1
	var out []string
	tail := p.lines[p.contentEnd(segs[len(segs)-1]):end]
	for _, key := range order {
		i := slices.Index(old.keys, key)
		if i < 0 {
			out = append(out, emitEntry(key, wanted.child(key), indent)...)
			continue
		}
		seg := segs[i]
		if i == len(segs)-1 {
			seg.end = p.contentEnd(seg)
		}
		value := wanted.child(key)
		if value == nil { // an explicit zero value, such as always: false
			value = old.items[i]
		}
		out = append(out, p.entry(seg, old, i, value)...)
	}
	return append(out, tail...), true
}

// isZero reports values that a scenario omits when it is written.
func isZero(n *node) bool {
	if n.kind == scalarNode {
		return n.scalar == false || n.scalar == ""
	}
	return len(n.items) == 0
}

// sequence patches a block sequence: kept elements move with their comments,
// new ones are written, and removed ones are dropped.
func (p *patcher) sequence(start, end int, old, wanted *node) ([]string, bool) {
	segs, ok := p.segments(start, end, old)
	if !ok || len(wanted.items) == 0 {
		return nil, false
	}
	spaced := false
	for _, seg := range segs[1:] {
		spaced = spaced || strings.TrimSpace(p.lines[seg.start]) == ""
	}
	indent := old.entryCol[0] - 1
	var out []string
	tail := p.lines[p.contentEnd(segs[len(segs)-1]):end]
	for j, i := range match(old.items, wanted.items) {
		var lines []string
		if i < 0 {
			lines = emitItem(wanted.items[j], indent)
		} else {
			seg := segs[i]
			if i == len(segs)-1 {
				seg.end = p.contentEnd(seg)
			}
			lines = p.entry(seg, old, i, wanted.items[j])
		}
		for len(lines) > 0 && j == 0 && strings.TrimSpace(lines[0]) == "" {
			lines = lines[1:]
		}
		if spaced && j > 0 && len(lines) > 0 && strings.TrimSpace(lines[0]) != "" {
			out = append(out, "")
		}
		out = append(out, lines...)
	}
	return append(out, tail...), true
}

// match pairs each wanted element with an old one, or -1: first by id or equal
// content, then by subject, then by position.
func match(old, wanted []*node) []int {
	pairs := make([]int, len(wanted))
	used := make([]bool, len(old))
	for j := range pairs {
		pairs[j] = -1
	}
	rules := []func(i, j int) bool{
		func(i, j int) bool { return equalNodes(old[i], wanted[j]) },
		func(i, j int) bool {
			return slices.ContainsFunc([]string{"id", "status", "body", "header", "max_ms"}, func(key string) bool {
				a, b := old[i].child(key), wanted[j].child(key)
				return a != nil && b != nil && equalNodes(a, b)
			})
		},
		func(i, j int) bool { return i == j },
	}
	for _, rule := range rules {
		for j := range wanted {
			for i := 0; i < len(old) && pairs[j] < 0; i++ {
				if !used[i] && rule(i, j) {
					pairs[j], used[i] = i, true
				}
			}
		}
	}
	return pairs
}
