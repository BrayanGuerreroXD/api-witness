package scenario

import (
	"encoding/json"
	"math"
	"math/big"
	"slices"
	"strconv"
	"strings"
)

type nodeKind int

const (
	scalarNode nodeKind = iota
	mapNode
	seqNode
)

// node is a document value that keeps the order of its entries and, when it was
// read from a file, where it was written. Line and column numbers start at 1;
// zero means the value was not read from a file.
type node struct {
	kind   nodeKind
	scalar any // string, json.Number, bool or nil
	keys   []string
	items  []*node // values of a mapping or elements of a sequence

	line, col int  // of a scalar, or of the opening bracket of a flow value
	flow      bool // written as {...} or [...]
	// entryLine and entryCol locate each key of a block mapping, or each dash
	// of a block sequence.
	entryLine, entryCol []int
}

// plain converts the tree to the values encoding/json produces.
func (n *node) plain() any {
	switch n.kind {
	case mapNode:
		m := make(map[string]any, len(n.keys))
		for i, key := range n.keys {
			m[key] = n.items[i].plain()
		}
		return m
	case seqNode:
		s := make([]any, len(n.items))
		for i, item := range n.items {
			s[i] = item.plain()
		}
		return s
	default:
		return n.scalar
	}
}

// child returns the value of a mapping key, or nil.
func (n *node) child(key string) *node {
	if i := slices.Index(n.keys, key); n.kind == mapNode && i >= 0 {
		return n.items[i]
	}
	return nil
}

// equalNodes compares two trees. The order of mapping keys does not matter and
// numbers are compared by value.
func equalNodes(a, b *node) bool {
	if a.kind != b.kind || len(a.items) != len(b.items) {
		return false
	}
	switch a.kind {
	case mapNode:
		for i, key := range a.keys {
			other := b.child(key)
			if other == nil || !equalNodes(a.items[i], other) {
				return false
			}
		}
		return true
	case seqNode:
		return slices.EqualFunc(a.items, b.items, equalNodes)
	default:
		return equalScalars(a.scalar, b.scalar)
	}
}

func equalScalars(a, b any) bool {
	x, xNumber := a.(json.Number)
	y, yNumber := b.(json.Number)
	if xNumber != yNumber {
		return false
	}
	if !xNumber {
		return a == b
	}
	p, ok := rat(x)
	q, ok2 := rat(y)
	if !ok || !ok2 {
		return x == y
	}
	return p.Cmp(q) == 0
}

// maxExponent keeps a number such as 1e999999999 from using all the memory.
const maxExponent = 1000

func rat(n json.Number) (*big.Rat, bool) {
	s := string(n)
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		exp, err := strconv.Atoi(s[i+1:])
		if err != nil || math.Abs(float64(exp)) > maxExponent {
			return nil, false
		}
	}
	return new(big.Rat).SetString(s)
}
