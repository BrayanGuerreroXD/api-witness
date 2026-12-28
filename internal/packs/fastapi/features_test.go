package fastapi

import (
	"slices"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const realworldGenerator = `def convert(string: str) -> str:
    return "".join(
        word if index == 0 else word.capitalize()
        for index, word in enumerate(string.split("_"))
    )
`

func TestAliasGenerators(t *testing.T) {
	tests := []struct {
		name, preamble, generator, want string
		origin                          knowledge.Origin
	}{
		{"pydantic camel", "from pydantic.alias_generators import to_camel\n", "to_camel", "firstName", knowledge.OriginDeclared},
		{"pydantic pascal", "from pydantic.alias_generators import to_pascal\n", "to_pascal", "FirstName", knowledge.OriginDeclared},
		{"project by index", realworldGenerator, "convert", "firstName", knowledge.OriginDeclared},
		{"project by parts", "def convert(s):\n    \"\"\"Camel case.\"\"\"\n    parts = s.split('_')\n    return parts[0] + ''.join(p.title() for p in parts[1:])\n", "convert", "firstName", knowledge.OriginDeclared},
		{"humps", "from humps import camelize\n", "camelize", "firstName", knowledge.OriginDeclared},
		{"humps module", "from humps.main import pascalize\n", "pascalize", "FirstName", knowledge.OriginDeclared},
		{"humps back", "import humps\n", "humps.decamelize", "first_name", knowledge.OriginDeclared},
		{"library", "from inflection import camelize\n", "camelize", "first_name", knowledge.OriginHypothesis},
		{"other code", "def convert(s):\n    return s.upper()\n", "convert", "first_name", knowledge.OriginHypothesis},
		{"lambda", "", "lambda s: s", "first_name", knowledge.OriginHypothesis},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := projectOf(t, map[string]string{"main.py": "from fastapi import FastAPI\nfrom pydantic import BaseModel, ConfigDict, Field\n" + tt.preamble +
				"class Base(BaseModel):\n    model_config = ConfigDict(alias_generator=" + tt.generator + ", populate_by_name=True)\n" +
				"class Named(BaseModel):\n    first_name: str = Field(min_length=1)\n" +
				"class Person(Base, Named):\n    nick_name: str = Field(alias='nick')\n" +
				"app = FastAPI()\n@app.post('/p')\ndef p(person: Person) -> None:\n    pass\n"})
			for _, id := range []string{"schema_field:Person." + tt.want, "constraint:Person." + tt.want + ":min_length"} {
				f, ok := find(out, id)
				if !ok || f.Origin() != tt.origin {
					t.Errorf("%s: found %v, origin %s; facts %v", id, ok, f.Origin(), ids(out))
				}
			}
			// A stated alias is certain whatever the generator.
			if f, ok := find(out, "schema_field:Person.nick"); !ok || f.Origin() != knowledge.OriginDeclared {
				t.Errorf("explicit alias: %v", ids(out))
			}
			gaps := len(out.Gaps)
			if want := map[knowledge.Origin]int{knowledge.OriginHypothesis: 1}[tt.origin]; gaps != want {
				t.Errorf("gaps %v, want %d", gapList(out), want)
			}
		})
	}
}

func TestResponseByName(t *testing.T) {
	out := projectOf(t, map[string]string{"main.py": `from fastapi import FastAPI
from pydantic import BaseModel, Field

class Item(BaseModel):
    item_id: int = Field(alias="itemId")

app = FastAPI()

@app.get("/a", response_model=Item, response_model_by_alias=False)
def a():
    pass
`})
	if _, ok := find(out, "schema_field:Item<by_name>.item_id"); !ok {
		t.Errorf("want the names of the source, got %v", ids(out))
	}
}

func TestMissingCredentials(t *testing.T) {
	const app = `from fastapi import FastAPI, Depends, HTTPException
from fastapi.responses import JSONResponse
from fastapi.security import HTTPBearer, HTTPBasic

class Own(HTTPBearer):
    def make_not_authenticated_error(self):
        return HTTPException(418)

def handler(request, exc):
    return JSONResponse(status_code=%HANDLED%, content={})

app = FastAPI()
%HANDLER%

@app.get("/a")
def a(c=Depends(%SCHEME%)):
    pass
`
	tests := []struct {
		name, requirement, scheme, handled, handler, want string
	}{
		{"bearer old", "fastapi==0.100.0", "HTTPBearer()", "", "", "403 framework_rule"},
		{"bearer new", "fastapi==0.122.0", "HTTPBearer()", "", "", "401 framework_rule"},
		{"bearer lower bound", "fastapi>=0.100", "HTTPBearer()", "", "", "403 hypothesis"},
		{"bearer unknown", "fastapi", "HTTPBearer()", "", "", "401 hypothesis"},
		{"basic old", "fastapi==0.100.0", "HTTPBasic()", "", "", "401 framework_rule"},
		{"optional", "fastapi==0.100.0", "HTTPBearer(auto_error=False)", "", "", ""},
		{"own answer", "fastapi==0.122.0", "Own()", "", "", ""},
		{"replaced handler", "fastapi==0.100.0", "HTTPBearer()", "400", "app.add_exception_handler(HTTPException, handler)", "400 derived"},
		{"computed handler", "fastapi==0.100.0", "HTTPBearer()", "pick()", "app.add_exception_handler(HTTPException, handler)", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := strings.NewReplacer("%HANDLED%", tt.handled, "%HANDLER%", tt.handler, "%SCHEME%", tt.scheme).Replace(app)
			out := projectOf(t, map[string]string{"requirements.txt": tt.requirement + "\n", "main.py": code})
			var got []string
			for _, f := range out.Facts {
				if f.Kind == knowledge.KindOutcome && f.Value.Status != 200 {
					got = append(got, strings.TrimPrefix(f.ID[strings.LastIndex(f.ID, ":")+1:], "")+" "+string(f.Origin()))
				}
			}
			if strings.Join(got, ",") != tt.want {
				t.Errorf("got %v, want %q", got, tt.want)
			}
		})
	}
}

func TestClassBasedViews(t *testing.T) {
	out := projectOf(t, map[string]string{
		"requirements.txt": "fastapi==0.115.0\n",
		"views.py": `def controller(router):
    def wrap(cls):
        cls.__signature__ = None
        return cls
    return wrap
`,
		"main.py": `from functools import cached_property
from fastapi import FastAPI, APIRouter, Depends, HTTPException
from fastapi.security import OAuth2PasswordBearer
from views import controller

scheme = OAuth2PasswordBearer(tokenUrl="t", auto_error=False)

def current_user(token=Depends(scheme)):
    if not token:
        raise HTTPException(401)

def admin_user(token=Depends(scheme)):
    if not token:
        raise HTTPException(403)

class Repo:
    def get(self):
        raise HTTPException(404)

class UserRouter(APIRouter):
    def __init__(self, **kwargs):
        super().__init__(dependencies=[Depends(current_user)], **kwargs)

class Base:
    user: str = Depends(current_user)
    _cache: str | None = None

    @cached_property
    def repo(self):
        return Repo()

router = APIRouter(prefix="/plain")
guarded = UserRouter(prefix="/guarded")

@controller(router)
class Plain(Base):
    user: str = Depends(admin_user)

    @router.get("")
    def read(self):
        self.repo.get()

@guarded.get("")
def listed():
    pass

app = FastAPI()
app.include_router(router)
app.include_router(guarded)
`,
	})
	for _, id := range []string{
		"outcome:GET /plain:forbidden:403", "outcome:GET /plain:not_found:404", "call:Plain.read:Repo.get",
		"auth:GET /guarded:bearer", "outcome:GET /guarded:unauthenticated:401",
	} {
		if _, ok := find(out, id); !ok {
			t.Errorf("missing %s in %v", id, ids(out))
		}
	}
	// The subclass replaces the dependency of its base; private names are none.
	for _, id := range []string{"outcome:GET /plain:unauthenticated:401", "parameter:GET /plain:query._cache"} {
		if _, ok := find(out, id); ok {
			t.Errorf("unexpected %s", id)
		}
	}
}

func TestConditionalRootPath(t *testing.T) {
	out := projectOf(t, map[string]string{
		"config.py": "config = {}\nif DEPLOYED:\n    config[\"root_path\"] = \"/v1\"\n",
		"main.py":   "from fastapi import FastAPI\nfrom config import config\napp = FastAPI(**config)\n\n@app.get('/a')\ndef a():\n    pass\n",
	})
	if !slices.ContainsFunc(out.Gaps, func(g knowledge.Gap) bool { return g.Symbol == "root_path" && g.Operation == "GET /a" }) {
		t.Errorf("want a gap for the root path, got %v", gapList(out))
	}
}

// The expected names are what pyhumps documents for these inputs.
func TestHumps(t *testing.T) {
	tests := []struct {
		f        func(string) string
		in, want string
	}{
		{camelize, "jack_in_the_box", "jackInTheBox"}, {camelize, "API_Response", "APIResponse"},
		{camelize, "APIResponse", "APIResponse"}, {camelize, "_private_name_", "_privateName_"},
		{camelize, "URL", "URL"}, {camelize, "recipe_yield", "recipeYield"}, {camelize, "id", "id"},
		{pascalize, "red_robin", "RedRobin"}, {pascalize, "URL", "URL"},
		{decamelize, "rubyTuesdays", "ruby_tuesdays"}, {decamelize, "APIResponse", "api_response"},
		{decamelize, "first_name", "first_name"},
	}
	for _, tt := range tests {
		if got := tt.f(tt.in); got != tt.want {
			t.Errorf("%q: got %q, want %q", tt.in, got, tt.want)
		}
	}
}
