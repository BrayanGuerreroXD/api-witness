package core

import (
	"cmp"
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

// maxSourceLines is the most lines one excerpt holds (CL-7).
const maxSourceLines = 200

// SearchSymbols finds declarations whose name holds the query, in every
// supported language, also those no pack analyses. The first search parses the
// sources that the analysis left out.
func (s *Service) SearchSymbols(ctx context.Context, req app.SearchSymbolsRequest) (app.Page[app.SymbolView], error) {
	var none app.Page[app.SymbolView]
	p, _, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	s.indexMu.Lock()
	defer s.indexMu.Unlock()
	index, err := s.index(ctx, p, reader.Options{Exclude: p.cfg.Exclude})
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

// readable returns the content of a file the reader may read. Secrets,
// excluded folders, links and binaries are refused.
func readable(ctx context.Context, p registered, file string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", wrap(err)
	}
	root, err := project.NewRoot(p.cfg.Root)
	if err != nil {
		return "", wrap(err)
	}
	// Resolve refuses "..", absolute paths and links that leave the root.
	if _, err := root.Resolve(file); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", wrap(err)
	}
	clean := path.Clean(strings.ReplaceAll(file, `\`, "/"))
	content, reason, err := reader.ReadFile(root, clean, reader.Options{Exclude: p.cfg.Exclude})
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", notFound("the project has no file "+file, "use a path as facts and symbols give it")
	case err != nil:
		return "", wrap(err)
	case reason != "":
		return "", failure(app.CodeBlockedByPolicy, file+" is not read: "+string(reason),
			"secret, excluded, linked and binary files are never returned")
	}
	return string(content), nil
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
