package fastapi

import (
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

const libraryAuth = `from fastapi import APIRouter, HTTPException, Security
from fastapi.security import APIKeyHeader
from starlette.exceptions import HTTPException as StarletteHTTPException

router = APIRouter()


class Header(APIKeyHeader):
    async def __call__(self, request):
        try:
            return await super().__call__(request)
        except StarletteHTTPException as exc:
            raise HTTPException(status_code=exc.status_code, detail="no")


class Own(Header):
    async def __call__(self, request):
        try:
            return await super().__call__(request)
        except StarletteHTTPException as exc:
            raise HTTPException(status_code=exc.status_code, detail="own")


@router.get("/library")
def library(key: str = Security(Header(name="a"))):
    return key


@router.get("/project")
def project(key: str = Security(Own(name="b"))):
    return key
`

// A status passed on from a library cannot be shown by any code of the
// repository; one that comes from code of the project can.
func TestAGapDecidedByALibrarySaysSo(t *testing.T) {
	out := projectOf(t, map[string]string{
		"app/main.py":      "from fastapi import FastAPI\nfrom app.auth import router\n\napp = FastAPI()\napp.include_router(router)\n",
		"app/__init__.py":  "",
		"app/auth.py":      libraryAuth,
		"requirements.txt": "fastapi==0.110.0\n",
	})
	outside := map[string]bool{}
	for _, g := range out.Gaps {
		if strings.HasSuffix(g.Symbol, "__call__") {
			outside[g.Symbol] = g.Reason == knowledge.GapExternalType
		}
	}
	if !outside["Header.__call__"] || outside["Own.__call__"] {
		t.Errorf("outside: %v", outside)
	}
}
