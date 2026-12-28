package knowledge

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// mentions reports whether a type expression names Origin.
func mentions(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if ident, ok := n.(*ast.Ident); ok && ident.Name == "Origin" {
			found = true
		}
		return !found
	})
	return found
}

func TestAC_KM_2_NoExportedFunctionAcceptsAnOrigin(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("list files: %v", err)
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range parsed.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || !fn.Name.IsExported() {
				continue
			}
			var inputs []*ast.Field
			if fn.Recv != nil {
				inputs = append(inputs, fn.Recv.List...)
			}
			inputs = append(inputs, fn.Type.Params.List...)
			for _, field := range inputs {
				if mentions(field.Type) {
					t.Errorf("%s: %s accepts an Origin", file, fn.Name.Name)
				}
			}
		}
	}
}

func TestAC_KM_2_NoStoredFieldHoldsAnOrigin(t *testing.T) {
	seen := map[reflect.Type]bool{}
	var walk func(reflect.Type)
	walk = func(typ reflect.Type) {
		if seen[typ] {
			return
		}
		seen[typ] = true
		if typ == reflect.TypeFor[Origin]() {
			t.Error("a stored type holds an Origin")
		}
		switch typ.Kind() {
		case reflect.Pointer, reflect.Slice, reflect.Map, reflect.Array:
			walk(typ.Elem())
		case reflect.Struct:
			for i := range typ.NumField() {
				field := typ.Field(i)
				if strings.HasPrefix(field.Tag.Get("json"), "origin") || field.Name == "Origin" {
					t.Errorf("%s has an origin field", typ)
				}
				walk(field.Type)
			}
		}
	}
	walk(reflect.TypeFor[Extraction]())
}

func TestAC_KM_2_DecodingRejectsOrigin(t *testing.T) {
	tests := []struct {
		name, json string
		ok         bool
	}{
		{"plain", `{"id":"a","kind":"call","value":{},"proposed_by":"x"}`, true},
		{"top level", `{"id":"a","origin":"declared"}`, false},
		{"other case", `{"id":"a","Origin":"declared"}`, false},
		{"in value", `{"value":{"origin":"declared"}}`, false},
		{"in evidence", `{"evidence":[{"type":"source","origin":"declared"}]}`, false},
		{"trailing data", `{"id":"a"} {}`, false},
	}
	for _, tt := range tests {
		if _, err := DecodeFact([]byte(tt.json)); (err == nil) != tt.ok {
			t.Errorf("%s: err = %v", tt.name, err)
		}
	}
	if _, err := DecodeExtraction([]byte(`{"facts":[{"id":"a","origin":"declared"}]}`)); err == nil {
		t.Error("extraction with an origin was accepted")
	}
}
