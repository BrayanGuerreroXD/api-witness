package fastapi

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// repositories is shaped like applications that build dependencies with
// factories and replace the default handlers.
func TestFactoriesAndHandlers(t *testing.T) {
	out := projectOf(t, map[string]string{"requirements.txt": "fastapi==0.115.0\n", "main.py": `from fastapi import FastAPI, Depends, HTTPException, Body
from fastapi.exceptions import RequestValidationError
from starlette.exceptions import HTTPException as StarletteHTTPException
from starlette.responses import JSONResponse
from starlette.status import HTTP_422_UNPROCESSABLE_ENTITY
from fastapi.security import APIKeyHeader

class Token(APIKeyHeader):
    pass

def current_user(token: str = Depends(Token(name="Authorization"))):
    return token

def authorizer(required: bool = choose()):
    return current_user if required else None

class Repo:
    def get(self, slug: str):
        raise HTTPException(status_code=404)

def repository(kind):
    def build() -> Repo:
        return kind()
    return build

def errors(request, exc):
    return JSONResponse({"errors": [exc.detail]}, status_code=exc.status_code)

def invalid(request, exc):
    return JSONResponse({"errors": []}, status_code=HTTP_422_UNPROCESSABLE_ENTITY)

app = FastAPI()
app.add_exception_handler(StarletteHTTPException, errors)
app.add_exception_handler(RequestValidationError, invalid)

@app.post("/{slug}", dependencies=[Depends(authorizer())])
def comment(slug: str, text: str = Body(..., embed=True), repo: Repo = Depends(repository(Repo)), user=Depends(current_user)):
    repo.get(slug)
`})
	for _, id := range []string{
		"auth:POST /{slug}:api_key", "outcome:POST /{slug}:not_found:404", "call:comment:Repo.get",
		"outcome:POST /{slug}:invalid_input:422", "schema_field:Body_comment.text",
	} {
		if _, ok := find(out, id); !ok {
			t.Errorf("missing %s in %v", id, ids(out))
		}
	}
	// The parameter of a factory is not a parameter of the request.
	if _, ok := find(out, "parameter:POST /{slug}:query.required"); ok {
		t.Error("a factory parameter became a query parameter")
	}
	if f, _ := find(out, "outcome:POST /{slug}:invalid_input:422"); f.Origin() != knowledge.OriginDerived {
		t.Errorf("a replaced handler gives a derived outcome, got %s", f.Origin())
	}
	if !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapDynamicDispatch }) {
		t.Errorf("want a gap for the factory that cannot be read, got %v", gapList(out))
	}
}

// configured reads prefixes and statuses from settings, built by a cached
// factory, inherited and joined in f-strings. Its tests declare routes too.
var configured = map[string]string{
	"requirements.txt": "fastapi==0.115.0\n",
	"app/settings.py": `from functools import lru_cache
import os
from pydantic_settings import BaseSettings

class Base(BaseSettings):
    api: str = "/api"
    created: int = 201

class Settings(Base):
    version: str = "v1"
    secret: str = os.getenv("SECRET", "x")

@lru_cache
def get_settings() -> Settings:
    return Settings()
`,
	"app/main.py": `from fastapi import FastAPI, APIRouter, Security
from fastapi.security import HTTPBearer
from app.settings import get_settings

settings = get_settings()
router = APIRouter()

@router.post("/a", status_code=get_settings().created)
def a(token=Security(HTTPBearer(auto_error=False))):
    pass

app = FastAPI()
app.include_router(router, prefix=f"{settings.api}/{get_settings().version}")
app.include_router(router, prefix=settings.secret)
`,
	"tests/test_app.py": `from app.main import app

@app.get("/wrong_path")
def wrong():
    pass
`,
	"app/conftest.py": "from app.main import app\n\n@app.get('/fixture')\ndef f():\n    pass\n",
}

func TestSettingsDefaultsAndTestFiles(t *testing.T) {
	out := projectOf(t, configured)
	var operations []string
	for _, f := range out.Facts {
		if f.Kind == knowledge.KindOperation {
			operations = append(operations, f.Operation)
		}
	}
	if strings.Join(operations, ",") != "POST /api/v1/a" {
		t.Fatalf("operations %v", operations)
	}
	f, _ := find(out, "operation:POST /api/v1/a")
	if f.Origin() != knowledge.OriginDeclared || len(f.Evidence[0].Parts) < 2 {
		t.Errorf("want a declared operation citing the defaults, got %+v", f.Evidence)
	}
	outcome, ok := find(out, "outcome:POST /api/v1/a:success:201")
	if !ok || len(outcome.Evidence[0].Parts) != 1 {
		t.Errorf("want the status from the default, got %v", ids(out))
	}
	if _, ok := find(out, "auth:POST /api/v1/a:bearer"); ok {
		t.Error("an optional scheme became a requirement")
	}
	got := gapList(out)
	for _, want := range []string{
		"dynamic_route settings.api POST /api/v1/a", "dynamic_route settings.version POST /api/v1/a",
		"dynamic_route settings.created POST /api/v1/a", "dynamic_route settings.secret ",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("missing gap %q in %q", want, got)
		}
	}
}

// chosen builds its dependency with a flag, registers a router under a
// condition and runs on Pydantic 1.
func TestConditionalShapes(t *testing.T) {
	out := projectOf(t, map[string]string{"requirements.txt": "fastapi==0.79.0\npydantic==1.10.0\n", "main.py": `from typing import Optional
from fastapi import FastAPI, APIRouter, Depends
from fastapi.security import HTTPBearer
from pydantic import BaseModel

class Note(BaseModel):
    text: Optional[str]

def strict(token=Depends(HTTPBearer())):
    return token

def lenient():
    return None

def user(required: bool = True):
    return strict if required else lenient

router = APIRouter()

@router.post("/open")
def open_one(note: Note, u=Depends(user(required=False))):
    pass

@router.get("/closed")
def closed(u=Depends(user())):
    pass

app = FastAPI()
if DEBUG:
    app.include_router(router)
`})
	if _, ok := find(out, "auth:GET /closed:bearer"); !ok {
		t.Errorf("missing auth in %v", ids(out))
	}
	if _, ok := find(out, "auth:POST /open:bearer"); ok {
		t.Error("the lenient choice asks for no credentials")
	}
	if f, _ := find(out, "schema_field:Note.text"); f.Value.Required == nil || *f.Value.Required {
		t.Error("an Optional field of Pydantic 1 is not required")
	}
	i := slices.IndexFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Symbol == "DEBUG" })
	if i < 0 || len(out.Gaps[i].Blocks) != 2 {
		t.Errorf("want one gap for the condition blocking both, got %v", gapList(out))
	}
}
