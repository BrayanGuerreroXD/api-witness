package reader

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/project"
)

// ReadFile returns one file under the rules of discovery, without walking the
// project: rel must be spelt as on disk, and a secret, excluded, linked, binary
// or oversized file gives the reason and no content. The file need not be one
// the product reads on its own. The error wraps fs.ErrNotExist for a missing
// file.
func ReadFile(root *project.Root, rel string, opts Options) ([]byte, SkipReason, error) {
	globs, err := compileGlobs(opts.Exclude)
	if err != nil {
		return nil, "", err
	}
	missing := fmt.Errorf("read %q: %w", rel, fs.ErrNotExist)
	parts := strings.Split(rel, "/")
	dir, sofar := root.Dir(), ""
	for i, part := range parts {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, "", fmt.Errorf("read %q: %w", rel, err)
		}
		at := slices.IndexFunc(entries, func(e os.DirEntry) bool { return e.Name() == part })
		if at < 0 {
			return nil, "", missing
		}
		sofar, dir = path.Join(sofar, part), filepath.Join(dir, part)
		if reason := classify(root, sofar, dir, entries[at], globs); reason != "" {
			return nil, reason, nil
		}
		if entries[at].IsDir() == (i == len(parts)-1) {
			return nil, "", missing
		}
	}
	content, reason := readWhole(root, rel)
	return content, reason, nil
}

// readWhole reads a file in one open and refuses one that is too large.
func readWhole(root *project.Root, rel string) ([]byte, SkipReason) {
	// One byte more than the limit shows a file that grew while being read.
	content, reason := readFile(root, rel, MaxFileSize+1)
	if reason == "" && len(content) > MaxFileSize {
		return nil, SkipTooLarge
	}
	return content, reason
}

func contentHash(content []byte) string {
	sum := sha256.Sum256(content)
	return "sha256:" + hex.EncodeToString(sum[:])
}

// digest combines the hashes of files given in path order.
func digest(paths, hashes []string) string {
	h := sha256.New()
	for i, p := range paths {
		if hashes[i] != "" {
			fmt.Fprintf(h, "%s\x00%s\n", p, hashes[i])
		}
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// Digest returns what Index.Digest would be, without parsing anything.
func Digest(ctx context.Context, root *project.Root, opts Options) (string, error) {
	paths, _, err := walk(ctx, root, opts)
	if err != nil {
		return "", err
	}
	hashes := make([]string, len(paths))
	forEach(ctx, len(paths), func(i int) {
		if content, reason := readWhole(root, paths[i]); reason == "" {
			hashes[i] = contentHash(content)
		}
	})
	if err := ctx.Err(); err != nil {
		return "", fmt.Errorf("digest project: %w", err)
	}
	return digest(paths, hashes), nil
}
