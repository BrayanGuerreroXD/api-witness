package fastapi

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

// project writes files and analyses them.
func projectOf(t *testing.T, files map[string]string) knowledge.Extraction {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return analyze(t, dir)
}

func find(out knowledge.Extraction, id string) (knowledge.Fact, bool) {
	i := slices.IndexFunc(out.Facts, func(f knowledge.Fact) bool { return f.ID == id })
	if i < 0 {
		return knowledge.Fact{}, false
	}
	return out.Facts[i], true
}

const header = `from typing import Annotated, Literal, Optional
from datetime import datetime
from decimal import Decimal
from uuid import UUID
from fastapi import FastAPI, Query, Path, Header, Cookie, Body, Depends, Form, UploadFile
from pydantic import BaseModel, EmailStr, Field
app = FastAPI()

class Item(BaseModel):
    name: str
`

func TestTypes(t *testing.T) {
	tests := []struct{ annotation, want string }{
		{"str", "string"}, {"int", "integer"}, {"float", "number"}, {"bool", "boolean"},
		{"list[int]", "array<integer>"}, {"dict[str, Item]", "map<ref:Item>"},
		{"Optional[int]", "integer"}, {"int | None", "integer"}, {`Literal["a", "b"]`, "string"},
		{"datetime", "datetime"}, {"UUID", "uuid"}, {"EmailStr", "string"}, {"Decimal", "number"},
		{`"Item"`, "ref:Item"}, {"list[Item]", "array<ref:Item>"}, {"Annotated[int, Field(ge=1)]", "integer"},
	}
	for _, tt := range tests {
		t.Run(tt.annotation, func(t *testing.T) {
			out := projectOf(t, map[string]string{"main.py": header +
				"class M(BaseModel):\n    x: " + tt.annotation + "\n\n@app.post('/m')\ndef m(body: M):\n    pass\n"})
			f, ok := find(out, "schema_field:M.x")
			if got := f.Value.Type + schemaRef(f.Value.Schema); !ok || got != tt.want {
				t.Errorf("type of %s: got %q, want %q", tt.annotation, got, tt.want)
			}
		})
	}
}

func schemaRef(name string) string {
	if name == "" {
		return ""
	}
	return "ref:" + name
}

func TestParameterSources(t *testing.T) {
	tests := []struct {
		name, path, parameter, want string
		required                    bool
	}{
		{"path by name", "/a/{x}", "x: int", "path.x", true},
		{"path converter", "/a/{x:path}", "x: str", "path.x", true},
		{"scalar is query", "/a", "x: int = 1", "query.x", false},
		{"required query", "/a", "x: str", "query.x", true},
		{"query alias", "/a", `x: str = Query(None, alias="the-x")`, "query.the-x", false},
		{"query required ellipsis", "/a", "x: str = Query(...)", "query.x", true},
		{"header", "/a", "x_token: str = Header()", "header.x-token", true},
		{"header kept", "/a", "x_token: Annotated[str, Header(convert_underscores=False)] = ''", "header.x_token", false},
		{"cookie", "/a", "session: str = Cookie(None)", "cookie.session", false},
		{"model is body", "/a", "x: Item", "body", true},
		{"list is body", "/a", "x: list[int]", "body", true},
		{"body marker", "/a", "x: int = Body()", "body", true},
		{"upload", "/a", "x: UploadFile", "body", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := projectOf(t, map[string]string{"main.py": header +
				"@app.post('" + tt.path + "')\ndef f(" + tt.parameter + "):\n    pass\n"})
			operation := "POST " + strings.ReplaceAll(tt.path, ":path", "")
			f, ok := find(out, "parameter:"+operation+":"+tt.want)
			if !ok || f.Value.Required == nil || *f.Value.Required != tt.required {
				t.Errorf("got %+v (found %v); facts %v", f.Value, ok, ids(out))
			}
		})
	}
}

func ids(out knowledge.Extraction) []string {
	var all []string
	for _, f := range out.Facts {
		all = append(all, f.ID)
	}
	return all
}

func TestVersionDetection(t *testing.T) {
	tests := []struct {
		name, file, content, want string
	}{
		{"pinned", "requirements.txt", "fastapi[all]==0.110.1 ; python_version > '3'\n", "0.110.1"},
		{"lower bound", "requirements.txt", "fastapi>=0.100,<1.0\n", "0.100"},
		{"upper bound only", "requirements.txt", "fastapi<1.0\n", ""},
		{"compatible", "requirements-prod.txt", "fastapi~=0.95.1\n", "0.95.1"},
		{"no version", "requirements.txt", "fastapi\n", ""},
		{"pep 621", "pyproject.toml", "[project]\ndependencies = [\n  \"fastapi[standard]<1.0.0,>=0.114.2\",\n]\n", "0.114.2"},
		{"pep 621 one line", "pyproject.toml", "[project]\ndependencies = [\"fastapi==0.1.2\"]\n", "0.1.2"},
		{"poetry caret", "pyproject.toml", "[tool.poetry.dependencies]\npython = \"^3.10\"\nfastapi = \"^0.79.0\"\n", "0.79.0"},
		{"poetry table", "pyproject.toml", "[tool.poetry.dependencies]\nfastapi = {extras = [\"all\"], version = \"0.80.0\"}\n", "0.80.0"},
		{"setup.cfg", "setup.cfg", "[options]\ninstall_requires =\n    fastapi>=0.70\n", "0.70"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := projectOf(t, map[string]string{tt.file: tt.content, "main.py": "from fastapi import FastAPI\napp = FastAPI()\n@app.get('/a')\ndef a():\n    pass\n"})
			if len(out.Frameworks) != 1 || out.Frameworks[0].Version != tt.want {
				t.Fatalf("frameworks: %+v, want version %q", out.Frameworks, tt.want)
			}
			f, _ := find(out, "outcome:GET /a:success:200")
			wantOrigin := knowledge.OriginFrameworkRule
			if tt.want == "" {
				wantOrigin = knowledge.OriginHypothesis
			}
			if f.Origin() != wantOrigin {
				t.Errorf("origin %s, want %s", f.Origin(), wantOrigin)
			}
		})
	}
}
