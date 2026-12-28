package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"math"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/brayanguerrero/apiwitness/internal/reader"
	"github.com/brayanguerrero/apiwitness/internal/yamlguard"
	"go.yaml.in/yaml/v4"
)

// The limits of a contract. They bound what a hostile file can cost.
const (
	maxFileSize = 10 << 20
	maxFiles    = 100
	maxDepth    = 100
	maxNodes    = 1_000_000
	maxRefs     = 20_000
)

// unresolvedKey marks a reference that is not followed.
const unresolvedKey = "x-apiwitness-unresolved"

// sources reads the files of one contract, confined to one folder.
type sources struct {
	ctx         context.Context
	root        *project.Root
	docs        map[string]any // parsed files, as written
	clean       map[string][]byte
	notes       []Note
	nodes, refs int
}

func newSources(ctx context.Context, root *project.Root) *sources {
	return &sources{ctx: ctx, root: root, docs: map[string]any{}, clean: map[string][]byte{}}
}

// read returns a file as JSON in which the references that may not be followed
// are replaced by a marker.
func (s *sources) read(rel string) ([]byte, error) {
	if err := s.ctx.Err(); err != nil {
		return nil, err
	}
	if data, ok := s.clean[rel]; ok {
		return data, nil
	}
	if len(s.clean) >= maxFiles {
		return nil, fmt.Errorf("more than %d files: %w", maxFiles, ErrTooLarge)
	}
	raw, err := s.bytes(rel)
	if err != nil {
		return nil, err
	}
	var parsed any
	if trimmed := bytes.TrimSpace(raw); len(trimmed) > 0 && trimmed[0] == '{' {
		err = json.Unmarshal(raw, &parsed)
	} else if err = yamlguard.Check(string(raw)); err == nil {
		err = yaml.Unmarshal(raw, &parsed)
	}
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w: %w", rel, ErrInvalid, err)
	}
	doc, err := s.normalise(parsed, 0)
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w", rel, err)
	}
	s.docs[rel] = doc
	data, err := json.Marshal(s.sanitise(doc, rel, ""))
	if err != nil {
		return nil, fmt.Errorf("parse %q: %w: %w", rel, ErrInvalid, err)
	}
	s.clean[rel] = data
	return data, nil
}

func (s *sources) bytes(rel string) ([]byte, error) {
	abs, err := s.root.Resolve(rel)
	if err != nil {
		return nil, err
	}
	// Environment files and keys are never read, whatever refers to them (SE-4).
	// The reader tells them by name; its other reasons do not apply here.
	if _, reason, err := reader.ReadFile(s.root, rel, reader.Options{}); err == nil && reason == reader.SkipSecret {
		return nil, fmt.Errorf("%q: %w", rel, ErrSecretFile)
	}
	info, err := statRegular(abs)
	if err != nil {
		return nil, fmt.Errorf("%q: %w", rel, err)
	}
	if info.Size() > maxFileSize {
		return nil, fmt.Errorf("%q: %w of %d bytes", rel, ErrTooLarge, maxFileSize)
	}
	f, err := s.root.Open(rel)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read only
	data, err := io.ReadAll(io.LimitReader(f, maxFileSize+1))
	if err != nil {
		return nil, fmt.Errorf("read %q: %w", rel, err)
	}
	if len(data) > maxFileSize {
		return nil, fmt.Errorf("%q: %w of %d bytes", rel, ErrTooLarge, maxFileSize)
	}
	return data, nil
}

// normalise gives maps string keys and counts every value, shared ones each
// time they appear, so that aliases cannot multiply a small file.
func (s *sources) normalise(v any, depth int) (any, error) {
	if s.nodes++; s.nodes > maxNodes {
		return nil, fmt.Errorf("too many values: %w", ErrTooLarge)
	}
	if depth > maxDepth {
		return nil, fmt.Errorf("nested deeper than %d levels: %w", maxDepth, ErrInvalid)
	}
	switch t := v.(type) {
	case map[any]any:
		m := make(map[string]any, len(t))
		for k, value := range t {
			m[fmt.Sprint(k)] = value
		}
		return s.normalise(m, depth)
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, value := range t {
			n, err := s.normalise(value, depth+1)
			if err != nil {
				return nil, err
			}
			out[k] = n
		}
		return out, nil
	case []any:
		out := make([]any, len(t))
		for i, value := range t {
			n, err := s.normalise(value, depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = n
		}
		return out, nil
	case float64:
		if math.IsInf(t, 0) || math.IsNaN(t) {
			return strconv.FormatFloat(t, 'g', -1, 64), nil
		}
	}
	return v, nil
}

// sanitise copies a document, replacing the references that are not followed.
func (s *sources) sanitise(v any, file, pointer string) any {
	switch t := v.(type) {
	case map[string]any:
		if ref, ok := t["$ref"].(string); ok {
			if why := s.refused(file, ref); why != "" {
				s.notes = append(s.notes, Note{File: file, Pointer: pointer,
					Message: "The reference " + strconv.Quote(ref) + " " + why})
				return map[string]any{unresolvedKey: ref}
			}
		}
		out := make(map[string]any, len(t))
		for _, k := range slices.Sorted(maps.Keys(t)) {
			out[k] = s.sanitise(t[k], file, pointer+"/"+escape(k))
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, value := range t {
			out[i] = s.sanitise(value, file, pointer+"/"+strconv.Itoa(i))
		}
		return out
	}
	return v
}

// refused says why a reference is not followed, "" when it is.
func (s *sources) refused(file, ref string) string {
	if s.refs++; s.refs > maxRefs {
		return "is not followed: the contract has too many references."
	}
	u, err := url.Parse(ref)
	switch {
	case err != nil:
		return "is not a valid reference."
	case u.Scheme != "" || u.Host != "":
		return "is remote and is not fetched."
	case u.Path == "":
		return ""
	case strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, `\`):
		return "is not a relative path and is not followed."
	}
	target := path.Join(path.Dir(file), u.Path)
	if _, err := s.root.Resolve(target); err != nil {
		return "leaves the allowed folder or cannot be read, and is not followed."
	}
	return ""
}
