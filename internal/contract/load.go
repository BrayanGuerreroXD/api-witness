// Package contract reads an OpenAPI description and compares what it says with
// what the code says. A contract is never required and never overrides the
// code: its statements are facts of their own, with contract evidence.
package contract

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/getkin/kin-openapi/openapi3"
)

// The errors that reading a contract reports, wrapped with the file concerned.
var (
	ErrSwagger    = errors.New("the file is Swagger 2.0, which is not supported; use OpenAPI 3.0 or 3.1")
	ErrVersion    = errors.New("not an OpenAPI 3.0 or 3.1 document")
	ErrInvalid    = errors.New("the contract is not valid")
	ErrTooLarge   = errors.New("the contract is larger than the limit")
	ErrSecretFile = errors.New("the file holds secrets by its name and is not read")
)

// Note is something in a contract that was not read, such as a remote
// reference.
type Note struct {
	File    string `json:"file"`
	Pointer string `json:"pointer,omitempty"`
	Message string `json:"message"`
}

// Contract is what one description states.
type Contract struct {
	File    string           `json:"file"`
	Version string           `json:"version"`
	Facts   []knowledge.Fact `json:"facts"`
	Notes   []Note           `json:"notes,omitempty"`
}

// LoadProject reads the description at rel, a path inside the project.
// References to other files are followed only inside the project.
func LoadProject(ctx context.Context, root *project.Root, rel string) (*Contract, error) {
	return load(ctx, root, filepath.ToSlash(rel))
}

// LoadFile reads a file the user chose. References to other files are followed
// only inside its folder, and evidence paths are relative to that folder.
func LoadFile(ctx context.Context, file string) (*Contract, error) {
	root, err := project.NewRoot(filepath.Dir(file))
	if err != nil {
		return nil, fmt.Errorf("read contract %q: %w", file, err)
	}
	return load(ctx, root, filepath.Base(file))
}

func load(ctx context.Context, root *project.Root, rel string) (result *Contract, err error) {
	defer func() {
		// The library must not take the program down on a hostile file.
		if r := recover(); r != nil {
			result, err = nil, fmt.Errorf("read contract %q: %v: %w", rel, r, ErrInvalid)
		}
	}()
	rel = path.Clean(rel)
	files := newSources(ctx, root)
	data, err := files.read(rel)
	if err != nil {
		return nil, fmt.Errorf("read contract %q: %w", rel, err)
	}
	version, err := checkVersion(files.docs[rel])
	if err != nil {
		return nil, fmt.Errorf("read contract %q: %w", rel, err)
	}
	loader := openapi3.NewLoader()
	loader.Context = ctx
	loader.ReadFromURIFunc = func(_ *openapi3.Loader, u *url.URL) ([]byte, error) {
		if u.Scheme != "" || u.Host != "" {
			return nil, fmt.Errorf("reference %q is remote and is not fetched", u.String())
		}
		return files.read(path.Clean(u.Path))
	}
	doc, err := loader.LoadFromDataWithPath(data, &url.URL{Path: rel})
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("read contract %q: %w: %w", rel, ErrInvalid, err)
	}
	b := newBuilder(rel, files)
	b.document(doc)
	return &Contract{File: rel, Version: version, Facts: b.facts, Notes: append(files.notes, b.notes...)}, nil
}

func checkVersion(doc any) (string, error) {
	top, ok := doc.(map[string]any)
	if !ok {
		return "", ErrVersion
	}
	if _, ok := top["swagger"]; ok {
		return "", ErrSwagger
	}
	raw, err := json.Marshal(top["openapi"])
	if err != nil {
		return "", ErrVersion
	}
	version := strings.Trim(string(raw), `"`)
	if version != "3.0" && version != "3.1" &&
		!strings.HasPrefix(version, "3.0.") && !strings.HasPrefix(version, "3.1.") {
		return "", ErrVersion
	}
	return version, nil
}
