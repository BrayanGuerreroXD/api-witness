package security_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// readers are the packages that see the files of an analysed project.
var readers = []string{"reader", "packs", "project", "knowledge"}

// executing are the imports that would let them run or load code, or use the
// network (RD-3).
var executing = []string{"os/exec", "plugin", "syscall", "net", "net/http", "golang.org/x/sys/windows"}

func TestTheCodeThatReadsAProjectCanRunNothing(t *testing.T) {
	checked := 0
	for _, dir := range readers {
		err := filepath.WalkDir(filepath.Join("..", dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			checked++
			for _, spec := range file.Imports {
				if imported, err := strconv.Unquote(spec.Path.Value); err != nil || slices.Contains(executing, imported) {
					t.Errorf("%s imports %s", path, spec.Path.Value)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if checked < len(readers) {
		t.Fatalf("only %d files were checked", checked)
	}
}
