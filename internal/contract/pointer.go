package contract

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// maxRefChain bounds references that point at references.
const maxRefChain = 32

func statRegular(abs string) (fs.FileInfo, error) {
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	return info, nil
}

func escape(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

func unescape(part string) string {
	return strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
}

// loc is one node of one file of a contract.
type loc struct{ file, pointer string }

func (l loc) child(keys ...string) loc {
	for _, k := range keys {
		l.pointer += "/" + escape(k)
	}
	return l
}

// name is what a referenced node is called: the last part of its pointer, or
// the name of its file.
func (l loc) name() string {
	if i := strings.LastIndex(l.pointer, "/"); i >= 0 {
		return unescape(l.pointer[i+1:])
	}
	base := path.Base(l.file)
	return strings.TrimSuffix(base, path.Ext(base))
}

func (s *sources) node(l loc) any {
	node := s.docs[l.file]
	for _, part := range strings.Split(l.pointer, "/")[1:] {
		switch t := node.(type) {
		case map[string]any:
			node = t[unescape(part)]
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(t) {
				return nil
			}
			node = t[i]
		default:
			return nil
		}
	}
	return node
}

// target follows the references written at a node, to the node that holds the
// content. A reference that is not followed, or goes round, is left where it
// is; one that leads nowhere makes the contract invalid.
func (s *sources) target(l loc) loc {
	for range maxRefChain {
		m, ok := s.node(l).(map[string]any)
		if !ok {
			break
		}
		ref, ok := m["$ref"].(string)
		if !ok {
			break
		}
		next, why := s.destination(l.file, ref)
		if why != "" {
			break
		}
		if err := s.read(next.file); err != nil {
			s.fail(err)
			break
		}
		if s.node(next) == nil {
			s.fail(fmt.Errorf("%s: the reference %q leads nowhere: %w", l.file, ref, ErrInvalid))
			break
		}
		l = next
	}
	return l
}

// evidence cites a node and the hash of its content.
func (s *sources) evidence(l loc) []knowledge.Evidence {
	data, err := json.Marshal(s.node(l))
	if err != nil {
		data = nil // normalised values always marshal
	}
	pointer := l.pointer
	if pointer == "" {
		pointer = "/"
	}
	return []knowledge.Evidence{{Type: knowledge.EvidenceContract, Contract: &knowledge.ContractRef{
		Path: l.file, Pointer: pointer, Hash: knowledge.HashSnippet(string(data)),
	}}}
}

// object returns the mapping at a place, following references. It returns nil
// when nothing is there or the reference is not followed. A value of another
// shape makes the contract invalid.
func (b *builder) object(l loc) (map[string]any, loc) {
	l = b.src.target(l)
	switch node := b.src.node(l).(type) {
	case nil:
		return nil, l
	case map[string]any:
		if _, unfollowed := node["$ref"]; unfollowed {
			return nil, l
		}
		return node, l
	}
	b.src.fail(fmt.Errorf("%s %s: not an object: %w", l.file, l.pointer, ErrInvalid))
	return nil, l
}
