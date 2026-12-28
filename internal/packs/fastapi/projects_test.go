package fastapi

import (
	"slices"
	"strings"
	"testing"

	"github.com/brayanguerrero/apiwitness/internal/knowledge"
)

func gapList(out knowledge.Extraction) []string {
	var all []string
	for _, g := range out.Gaps {
		all = append(all, string(g.Reason)+" "+g.Symbol+" "+g.Operation)
	}
	return all
}

// layered is shaped like larger applications: an application factory, an
// aggregating router, dependency aliases, security and a service class.
var layered = map[string]string{
	"backend/requirements.txt": "fastapi==0.115.0\nsqlmodel==0.0.22\n",
	"backend/app/__init__.py":  "",
	"backend/app/main.py": `from fastapi import FastAPI
from app.api.main import api_router
from app.core import API

def create_app() -> FastAPI:
    application = FastAPI()
    register(application)
    return application

def register(application: FastAPI) -> None:
    application.include_router(api_router, prefix=API)

app = create_app()
`,
	"backend/app/core.py":         "API: str = \"/api/v1\"\n",
	"backend/app/api/__init__.py": "",
	"backend/app/api/main.py": `from fastapi import APIRouter
from app.api import items

api_router = APIRouter()
api_router.include_router(items.router)
`,
	"backend/app/api/deps.py": `from collections.abc import Generator
from typing import Annotated
from fastapi import Depends, HTTPException, status
from fastapi.security import OAuth2PasswordBearer
from sqlmodel import Session
from app.models import User

reusable = OAuth2PasswordBearer(tokenUrl="token")

def get_db() -> Generator[Session, None, None]:
    with Session(None) as session:
        yield session

SessionDep = Annotated[Session, Depends(get_db)]
TokenDep = Annotated[str, Depends(reusable)]

def get_current_user(session: SessionDep, token: TokenDep) -> User:
    user = session.get(User, token)
    if not user:
        raise HTTPException(status_code=404, detail="User not found")
    return user

CurrentUser = Annotated[User, Depends(get_current_user)]

def superuser(current_user: CurrentUser) -> User:
    if not current_user.is_superuser:
        raise HTTPException(status_code=status.HTTP_403_FORBIDDEN)
    return current_user
`,
	"backend/app/models.py": `import uuid
from sqlmodel import Field, Relationship, SQLModel

class ItemBase(SQLModel):
    title: str = Field(min_length=1, max_length=255)

class ItemCreate(ItemBase):
    pass

class User(SQLModel, table=True):
    id: uuid.UUID = Field(primary_key=True)
    is_superuser: bool = False
    items: list["Item"] = Relationship(back_populates="owner")

class Item(ItemBase, table=True):
    id: uuid.UUID = Field(primary_key=True)

class ItemPublic(ItemBase):
    id: uuid.UUID

class ItemsPublic(SQLModel):
    data: list[ItemPublic]
    count: int
`,
	"backend/app/api/items.py": `import uuid
from typing import Any
from fastapi import APIRouter, Depends, HTTPException
from sqlmodel import select
from app.api.deps import CurrentUser, SessionDep, superuser
from app.models import Item, ItemCreate, ItemPublic, ItemsPublic

router = APIRouter(prefix="/items", tags=["items"])

@router.get("/", response_model=ItemsPublic)
def read_items(session: SessionDep, current_user: CurrentUser, skip: int = 0) -> Any:
    rows = session.exec(select(Item)).all()
    return ItemsPublic(data=rows, count=len(rows))

@router.post("/", response_model=ItemPublic)
def create_item(*, session: SessionDep, current_user: CurrentUser, item_in: ItemCreate) -> Any:
    session.add(item_in)
    session.commit()
    return item_in

@router.delete("/{id}", dependencies=[Depends(superuser)])
def delete_item(session: SessionDep, id: uuid.UUID) -> None:
    item = session.get(Item, id)
    if not item:
        raise HTTPException(status_code=404, detail="Item not found")
`,
}

func TestLayeredApplication(t *testing.T) {
	out := projectOf(t, layered)
	for _, id := range []string{
		"operation:GET /api/v1/items/", "operation:POST /api/v1/items/", "operation:DELETE /api/v1/items/{id}",
		"auth:GET /api/v1/items/:bearer", "auth:DELETE /api/v1/items/{id}:bearer",
		"outcome:GET /api/v1/items/:not_found:404", "outcome:DELETE /api/v1/items/{id}:forbidden:403",
		"outcome:DELETE /api/v1/items/{id}:not_found:404", "outcome:POST /api/v1/items/:invalid_input:422",
		"parameter:DELETE /api/v1/items/{id}:path.id", "parameter:GET /api/v1/items/:query.skip",
		"schema_field:ItemCreate.title", "constraint:ItemCreate.title:max_length", "schema_field:ItemsPublic.data",
		"schema_field:ItemPublic.id", "response_schema:POST /api/v1/items/:success",
		"call:superuser:get_current_user",
	} {
		_, ok := find(out, id)
		if wanted := !strings.HasPrefix(id, "call:"); ok != wanted {
			t.Errorf("%s: found %v, want %v", id, ok, wanted)
		}
	}
	// Database sessions are a boundary, not a gap.
	if len(out.Gaps) != 0 {
		t.Errorf("unexpected gaps: %v", gapList(out))
	}
}

func TestUnreadableProjectsAreNotSilent(t *testing.T) {
	const manifest = "fastapi==0.115.0\n"
	tests := []struct{ name, code, gap string }{
		{"settings prefix", `from fastapi import FastAPI, APIRouter
from pydantic_settings import BaseSettings

class Settings(BaseSettings):
    API: str = "/api"

settings = Settings()
router = APIRouter()

@router.get("/a")
def a():
    pass

app = FastAPI()
app.include_router(router, prefix=settings.API)
`, "dynamic_route settings.API "},
		{"library router class", `from fastapi_utils.inferring_router import InferringRouter

router = InferringRouter()

@router.get("/a")
def a():
    pass
`, "external_type InferringRouter "},
		{"library routes", `from fastapi import FastAPI
from fastapi_users import FastAPIUsers

users = FastAPIUsers()
app = FastAPI()
app.include_router(users.get_auth_router(), prefix="/auth")
`, "external_type users.get_auth_router "},
		{"nothing to read", "from fastapi import FastAPI\n", "unsupported_syntax fastapi "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := projectOf(t, map[string]string{"requirements.txt": manifest, "main.py": tt.code})
			if !slices.Contains(gapList(out), tt.gap) {
				t.Errorf("gaps %q, want %q", gapList(out), tt.gap)
			}
		})
	}
}

func TestOverriddenValidationStatus(t *testing.T) {
	const app = `from fastapi import FastAPI
from fastapi.exceptions import RequestValidationError
from fastapi.responses import JSONResponse

def handler(request, error):
    return JSONResponse(status_code=%STATUS%, content={})

app = FastAPI(%ARGS%)
%REGISTER%

@app.get("/a")
def a(n: int):
    pass
`
	tests := []struct {
		name, status, args, register, want string
	}{
		{"add", "400", "", "app.add_exception_handler(RequestValidationError, handler)", "400"},
		{"constructor", "418", "exception_handlers={RequestValidationError: handler}", "", "418"},
		{"computed", "pick()", "", "app.add_exception_handler(RequestValidationError, handler)", ""},
		{"catch all keeps 422", "500", "", "app.add_exception_handler(Exception, handler)", "422"},
		{"unknown class", "400", "", "for cls in classes():\n    app.add_exception_handler(cls, handler)", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := strings.NewReplacer("%STATUS%", tt.status, "%ARGS%", tt.args, "%REGISTER%", tt.register).Replace(app)
			out := projectOf(t, map[string]string{"requirements.txt": "fastapi==0.115.0\n", "main.py": code})
			var got []string
			for _, f := range out.Facts {
				if f.Kind == knowledge.KindOutcome && f.Value.Condition == knowledge.ConditionInvalidInput {
					got = append(got, strings.TrimPrefix(f.ID, "outcome:GET /a:invalid_input:"))
				}
			}
			if strings.Join(got, ",") != tt.want {
				t.Errorf("invalid input statuses %v, want %q", got, tt.want)
			}
			if tt.want == "" && !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Operation == "GET /a" }) {
				t.Errorf("want a gap on the operation, got %v", gapList(out))
			}
		})
	}
}

func TestAC_RD_8_SeveralImplementationsAreListed(t *testing.T) {
	out := projectOf(t, map[string]string{"main.py": `from abc import ABC, abstractmethod
from typing import Annotated
from fastapi import FastAPI, Depends

class Store(ABC):
    @abstractmethod
    def load(self): ...

class Disk(Store):
    def load(self):
        return 1

class Memory(Store):
    def load(self):
        return 2

def store() -> Store:
    return pick()

app = FastAPI()

@app.get("/a")
def a(s: Annotated[Store, Depends(store)]):
    return s.load()
`})
	i := slices.IndexFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Reason == knowledge.GapMultipleImplementations })
	if i < 0 || len(out.Gaps[i].Candidates) != 2 || out.Gaps[i].Operation != "GET /a" {
		t.Errorf("want one gap with both implementations, got %+v", out.Gaps)
	}
}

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

def authorizer(required: bool = True):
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
