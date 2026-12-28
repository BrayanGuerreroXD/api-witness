package docs

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

// root is the repository, seen from this package.
var root = filepath.Join("..", "..", "..")

var (
	fence   = regexp.MustCompile("(?ms)^```.*?^```")
	link    = regexp.MustCompile(`\]\(([^()\s]+)\)|<(https?://[^>\s]+)>`)
	heading = regexp.MustCompile(`(?m)^#{1,6} (.+?)\s*$`)
)

// documents returns the markdown files a clone holds. Fixtures and folders
// that git ignores are not documents of the project.
func documents(t *testing.T) []string {
	t.Helper()
	skip := []string{".git", ".claude", ".worktrees", "docs", "testdata", "node_modules", "dist", "test-results"}
	var out []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// internal/devtools/docs is this package, not the ignored folder.
		if entry.IsDir() && path != root && slices.Contains(skip, entry.Name()) &&
			filepath.Base(filepath.Dir(path)) != "devtools" {
			return filepath.SkipDir
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".md") {
			out = append(out, path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}

// anchors returns the targets of the headings of a document, as GitHub names
// them.
func anchors(text string) []string {
	var out []string
	for _, m := range heading.FindAllStringSubmatch(fence.ReplaceAllString(text, ""), -1) {
		out = append(out, strings.Map(func(r rune) rune {
			switch {
			case r == ' ':
				return '-'
			case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
				return unicode.ToLower(r)
			}
			return -1
		}, m[1]))
	}
	return out
}

// Links inside the repository are followed. Addresses outside it are not
// fetched: they only have to be https.
func TestDocumentLinksResolve(t *testing.T) {
	files := documents(t)
	if len(files) < 10 {
		t.Fatalf("only %d documents were found", len(files))
	}
	for _, file := range files {
		text := fence.ReplaceAllString(read(t, file), "")
		for _, m := range link.FindAllStringSubmatch(text, -1) {
			target := m[1] + m[2]
			if strings.HasPrefix(target, "http") {
				local := strings.HasPrefix(target, "http://127.0.0.1") || strings.HasPrefix(target, "http://localhost")
				if !strings.HasPrefix(target, "https://") && !local {
					t.Errorf("%s: %s is not https", file, target)
				}
				continue
			}
			name, anchor, _ := strings.Cut(target, "#")
			to := file
			if name != "" {
				to = filepath.Join(filepath.Dir(file), filepath.FromSlash(name))
			}
			if _, err := os.Stat(to); err != nil {
				t.Errorf("%s: %s does not exist", file, target)
				continue
			}
			if anchor != "" && !slices.Contains(anchors(read(t, to)), anchor) {
				t.Errorf("%s: no heading for %s", file, target)
			}
		}
	}
}
