package contract

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// BasePathHint is one prefix that would let most operations match. Exactly one
// of Add and Strip is set.
type BasePathHint struct {
	Add    string `json:"add,omitempty"`   // to put before the paths of the contract
	Strip  string `json:"strip,omitempty"` // to remove from the paths of the contract
	Shared int    `json:"shared"`          // operations of both sides under it
}

// Rebase returns a copy of the facts of a contract with a prefix removed from,
// and then one added to, the path of every operation. Either may be empty.
// A path that does not start with strip keeps its start.
func Rebase(facts []knowledge.Fact, strip, add string) []knowledge.Fact {
	strip, add = cleanPrefix(strip), cleanPrefix(add)
	if strip == "" && add == "" {
		return facts
	}
	move := func(path string) string {
		if rest, ok := strings.CutPrefix(path, strip); ok && strip != "" && (rest == "" || rest[0] == '/') {
			path = cmp.Or(rest, "/")
		}
		return add + path
	}
	out := slices.Clone(facts)
	for i, f := range out {
		if f.Operation == "" {
			continue
		}
		method, path, _ := strings.Cut(f.Operation, " ")
		f.Operation = knowledge.OperationID(method, move(path))
		if f.Kind == knowledge.KindOperation {
			f.Value.Path = move(f.Value.Path)
		}
		f.ID = knowledge.FactID(f.Kind, f.Operation, f.Subject, f.Value) + idSuffix
		out[i] = f
	}
	return out
}

// cleanPrefix writes a prefix as "/a/b", or "" for none.
func cleanPrefix(prefix string) string {
	if prefix = strings.Trim(prefix, "/"); prefix != "" {
		return "/" + prefix
	}
	return ""
}

// endings calls f for every way to split the path of an operation key into a
// literal prefix and the key of the rest.
func endings(key string, f func(prefix, rest string)) {
	method, path, _ := strings.Cut(key, " ")
	for i := 1; i < len(path); i++ {
		if path[i] != '/' {
			continue
		}
		if strings.Contains(path[:i], "{}") {
			return // a parameter is not part of a base path
		}
		f(path[:i], method+" "+path[i:])
	}
}

// best is the prefix under which most of the short keys are found in long.
func best(long, short map[string]bool) (prefix string, found int) {
	under := map[string]map[string]bool{}
	for key := range long {
		endings(key, func(prefix, rest string) {
			if short[rest] {
				if under[prefix] == nil {
					under[prefix] = map[string]bool{}
				}
				under[prefix][rest] = true
			}
		})
	}
	for _, p := range slices.Sorted(maps.Keys(under)) {
		if len(under[p]) > found {
			prefix, found = p, len(under[p])
		}
	}
	return prefix, found
}

// hint looks for a base path when few operations match: at least half of the
// smaller side must match under it, and at least twice as many as now.
func (c *comparison) hint(shared int) *BasePathHint {
	keys := func(operations []knowledge.Fact) map[string]bool {
		out := map[string]bool{}
		for _, f := range operations {
			out[operationKey(f)] = true
		}
		return out
	}
	code, declared := keys(c.code.operations), keys(c.contract.operations)
	smaller := min(len(code), len(declared))
	add, added := best(code, declared)
	strip, stripped := best(declared, code)
	h := BasePathHint{Add: add, Shared: added}
	if stripped > added {
		h = BasePathHint{Strip: strip, Shared: stripped}
	}
	if h.Shared == 0 || h.Shared*2 < smaller || h.Shared < 2*shared {
		return nil
	}
	return &h
}
