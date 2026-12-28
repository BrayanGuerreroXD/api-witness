package core

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/brayanguerrero/apiwitness/internal/project"
	"github.com/brayanguerrero/apiwitness/internal/reader"
)

// maxSourceLines is the most lines one excerpt holds (CL-7).
const maxSourceLines = 200

// SearchSymbols finds declarations whose name holds the query.
func (s *Service) SearchSymbols(ctx context.Context, req app.SearchSymbolsRequest) (app.Page[app.SymbolView], error) {
	var none app.Page[app.SymbolView]
	p, _, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	index, err := s.index(ctx, p)
	if err != nil {
		return none, err
	}
	query := strings.ToLower(req.Query)
	var all []app.SymbolView
	for _, file := range index.Files() {
		f, _ := index.File(file)
		for _, sym := range f.Symbols {
			if !strings.Contains(strings.ToLower(sym.Qualified), query) {
				continue
			}
			start, end := declarationLines(sym.Node)
			all = append(all, app.SymbolView{
				Name: sym.Name, Qualified: sym.Qualified, Kind: string(sym.Kind),
				Path: sym.File, StartLine: start, EndLine: end,
			})
		}
	}
	slices.SortStableFunc(all, func(a, b app.SymbolView) int {
		return cmp.Or(cmp.Compare(a.Qualified, b.Qualified), cmp.Compare(a.Path, b.Path))
	})
	return paginate(all, req.PageRequest)
}

// readable returns the content of a file the reader reads. Everything else is
// refused: secrets, excluded folders, links and binaries are never returned.
func readable(ctx context.Context, p registered, file string) (string, error) {
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return "", wrap(err)
	}
	// Resolve refuses "..", absolute paths and links that leave the root.
	if _, err := root.Resolve(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", wrap(err)
	}
	clean := path.Clean(strings.ReplaceAll(file, `\`, "/"))
	files, skipped, err := reader.Discover(ctx, root, reader.Options{Exclude: p.cfg.Exclude})
	if err != nil {
		return "", wrap(err)
	}
	if !slices.Contains(files, clean) {
		for _, skip := range skipped {
			if clean == skip.Path || strings.HasPrefix(clean, skip.Path+"/") {
				return "", failure(app.CodeBlockedByPolicy, file+" is not read: "+string(skip.Reason),
					"secret, excluded, linked and binary files are never returned")
			}
		}
		return "", notFound("the project has no file "+file, "use a path as facts and symbols give it")
	}
	f, err := root.Open(clean)
	if err != nil {
		return "", wrap(err)
	}
	text, err := readText(f)
	if err != nil {
		return "", wrap(err)
	}
	return text, nil
}

// GetSource returns at most 200 masked lines of a project file.
func (s *Service) GetSource(ctx context.Context, req app.SourceRequest) (app.SourceView, error) {
	var none app.SourceView
	p, _, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	text, err := readable(ctx, p, req.Path)
	if err != nil {
		return none, err
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	start := max(req.StartLine, 1)
	if start > len(lines) || (req.EndLine != 0 && req.EndLine < start) {
		return none, invalid("the file has no such lines", "ask for lines within the file")
	}
	wanted := len(lines)
	if req.EndLine != 0 {
		wanted = min(req.EndLine, len(lines))
	}
	end := min(wanted, start+maxSourceLines-1)
	return app.SourceView{
		Path: path.Clean(strings.ReplaceAll(req.Path, `\`, "/")), StartLine: start, EndLine: end,
		TotalLines: len(lines), Truncated: end < wanted,
		UntrustedText: s.opts.Mask(strings.Join(lines[start-1:end], "\n")),
	}, nil
}

// readText reads and closes a file that was checked against the size limit.
func readText(f io.ReadCloser) (text string, err error) {
	defer func() { err = errors.Join(err, f.Close()) }()
	data, err := io.ReadAll(io.LimitReader(f, reader.MaxFileSize))
	if err != nil {
		return "", fmt.Errorf("read source: %w", err)
	}
	return string(data), nil
}
