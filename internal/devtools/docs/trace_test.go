package docs

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var (
	goTest = regexp.MustCompile(`(?m)^func (Test\w+)\(`)
	// The title of a desktop test, up to where a value is put into it.
	uiTest = regexp.MustCompile("\\b(?:it|test)(?:\\.each\\([\\s\\S]*?\\))?\\(\\s*[\"'`](TestAC_[^\"'`$%]*)")
	named  = regexp.MustCompile("`(Test[^`]+)`")
	row    = regexp.MustCompile(`(?m)^\| ((?:AC-)?[A-Z]+-\d+) \| [^|]+ \| (.+) \| (met|partly met|not met|owner) \|$`)
)

// tests returns the names of the tests in the code.
func tests(t *testing.T) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	for _, dir := range []string{"cmd", "internal", "desktop"} {
		err := filepath.WalkDir(filepath.Join(root, dir), func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				if slices.Contains([]string{"node_modules", "dist", "bindings", "testdata"}, entry.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			var find *regexp.Regexp
			switch name := entry.Name(); {
			case strings.HasSuffix(name, "_test.go"):
				find = goTest
			case strings.HasSuffix(name, ".test.ts"), strings.HasSuffix(name, ".test.tsx"),
				strings.HasSuffix(name, ".spec.ts"):
				find = uiTest
			default:
				return nil
			}
			for _, m := range find.FindAllStringSubmatch(read(t, path), -1) {
				out[strings.TrimSpace(m[1])] = true
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	return out
}

func TestAC_QR_4_EveryNamedTestExistsAndEveryCriterionTestIsListed(t *testing.T) {
	table := read(t, filepath.Join(root, "TRACEABILITY.md"))
	have := tests(t)
	listed := map[string]bool{}
	for _, m := range named.FindAllStringSubmatch(table, -1) {
		listed[m[1]] = true
		if !have[m[1]] {
			t.Errorf("TRACEABILITY.md names %q, which is not a test", m[1])
		}
	}
	for name := range have {
		if strings.HasPrefix(name, "TestAC_") && !listed[name] {
			t.Errorf("%q is not in TRACEABILITY.md", name)
		}
	}

	rows := row.FindAllStringSubmatch(table, -1)
	seen := map[string]bool{}
	for _, m := range rows {
		id, proof, state := m[1], m[2], m[3]
		if seen[id] {
			t.Errorf("%s is listed twice", id)
		}
		seen[id] = true
		if state == "met" && proof == "none" {
			t.Errorf("%s is called met without a proof", id)
		}
	}
	// The count of the specifications, which are not in a clone.
	if len(rows) < 85 {
		t.Errorf("only %d criteria have a readable row", len(rows))
	}
}
