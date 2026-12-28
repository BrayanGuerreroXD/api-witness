package scenario

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

// assertionOrder puts the subject of an assertion first and its evidence last.
var assertionOrder = []string{"status", "body", "header", "max_ms", "exists", "type", "in", "equals", "evidence"}

// Encode writes a scenario with a stable key order. Comments and layout of an
// earlier file are not considered; use Update to keep them.
func Encode(s Scenario) ([]byte, error) {
	root, err := treeOf(s)
	if err != nil {
		return nil, err
	}
	var lines []string
	for i, key := range root.keys {
		if key != "steps" {
			lines = append(lines, emitEntry(key, root.items[i], 0)...)
			continue
		}
		lines = append(lines, "steps:")
		for j, step := range root.items[i].items {
			if j > 0 {
				lines = append(lines, "")
			}
			lines = append(lines, emitItem(step, 2)...)
		}
		if len(root.items[i].items) == 0 {
			lines[len(lines)-1] = "steps: []"
		}
	}
	return []byte(strings.Join(lines, "\n") + "\n"), nil
}

// treeOf converts a scenario to a tree in the order files are written. Values
// of any Go type are normalised to the ones a decoded file holds.
func treeOf(s Scenario) (*node, error) {
	data, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encode the scenario: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	root, err := readNode(dec)
	if err != nil {
		return nil, fmt.Errorf("encode the scenario: %w", err)
	}
	orderAssertions(root)
	return root, nil
}

func readNode(dec *json.Decoder) (*node, error) {
	tk, err := dec.Token()
	if err != nil {
		return nil, err
	}
	open, ok := tk.(json.Delim)
	if !ok {
		return &node{kind: scalarNode, scalar: tk}, nil
	}
	out := &node{kind: seqNode}
	if open == '{' {
		out.kind = mapNode
	}
	for dec.More() {
		if out.kind == mapNode {
			key, err := dec.Token()
			if err != nil {
				return nil, err
			}
			name, ok := key.(string)
			if !ok {
				return nil, errors.New("object key is not a string")
			}
			out.keys = append(out.keys, name)
		}
		item, err := readNode(dec)
		if err != nil {
			return nil, err
		}
		out.items = append(out.items, item)
	}
	if _, err := dec.Token(); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	return out, nil
}

func orderAssertions(root *node) {
	steps := root.child("steps")
	if steps == nil {
		return
	}
	for _, step := range steps.items {
		assertions := step.child("assert")
		if assertions == nil {
			continue
		}
		for _, a := range assertions.items {
			ordered := &node{kind: mapNode}
			for _, key := range assertionOrder {
				if v := a.child(key); v != nil {
					ordered.keys = append(ordered.keys, key)
					ordered.items = append(ordered.items, v)
				}
			}
			if len(ordered.keys) == len(a.keys) {
				*a = *ordered
			}
		}
	}
}

// sameScenario reports whether two scenarios say the same thing.
func sameScenario(a, b Scenario) (bool, error) {
	x, err := treeOf(a)
	if err != nil {
		return false, err
	}
	y, err := treeOf(b)
	if err != nil {
		return false, err
	}
	return equalNodes(x, y), nil
}

// Update returns the content of a file changed to hold s. When nothing changed
// it returns original itself. Otherwise it rewrites only the changed parts, so
// that comments and layout survive; when that is not possible, the whole file
// is encoded again. Use CommentsPreserved to learn whether comments were lost.
func Update(original []byte, s Scenario) ([]byte, error) {
	doc, err := Decode("scenario", original)
	if err != nil {
		return Encode(s)
	}
	same, err := sameScenario(doc.Scenario, s)
	if err != nil {
		return nil, err
	}
	if same {
		return slices.Clone(original), nil
	}
	patched, ok, err := patch(doc, original, s)
	if err != nil {
		return nil, err
	}
	if ok {
		// The patch is used only when it reads back as exactly what was asked.
		if got, err := Decode("scenario", patched); err == nil {
			if same, err := sameScenario(got.Scenario, s); err == nil && same {
				return patched, nil
			}
		}
	}
	return Encode(s)
}
