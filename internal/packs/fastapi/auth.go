package fastapi

import "github.com/BrayanGuerreroXD/api-witness/internal/knowledge"

type schemeSet map[string]string

func (s schemeSet) has(name string) bool { _, ok := s[name]; return ok }

// securitySchemes maps the classes of fastapi.security to scheme names.
var securitySchemes = schemeSet{
	"OAuth2PasswordBearer": "bearer", "OAuth2AuthorizationCodeBearer": "bearer", "OAuth2": "bearer",
	"HTTPBearer": "bearer", "OpenIdConnect": "bearer", "HTTPBasic": "basic", "HTTPDigest": "digest",
	"APIKeyHeader": "api_key", "APIKeyQuery": "api_key", "APIKeyCookie": "api_key",
}

// authUse is a security scheme an operation is protected by. The first ref is
// where it is attached.
type authUse struct {
	scheme string
	refs   []knowledge.SourceRef
	// class is the class of fastapi.security behind the scheme.
	class      string
	overridden bool // the project answers missing credentials itself
	optional   bool // the class lets a request without credentials through
}

// schemeClass returns the scheme of a class of fastapi.security or of a
// project subclass of one.
func (c *code) schemeClass(d *def) (string, string, bool) {
	name := libraryName(d, framework)
	if d.kind == defClass {
		for _, b := range c.lineage(d) {
			if n := libraryName(b, framework); securitySchemes.has(n) {
				name = n
				break
			}
		}
	}
	scheme, ok := securitySchemes[name]
	return scheme, name, ok
}

func (a *analysis) authFacts(operation string, uses []authUse) {
	done := map[string]bool{}
	for _, u := range uses {
		if !done[u.scheme] && !u.optional {
			done[u.scheme] = true
			a.fact(knowledge.KindAuth, operation, "", knowledge.Value{Scheme: u.scheme}, sources(u.refs...)...)
		}
	}
}

// answersItself reports a project scheme that replaces how missing credentials
// are answered.
func (c *code) answersItself(class *def) bool {
	if class == nil || class.kind != defClass {
		return false
	}
	for _, name := range []string{"__call__", "make_not_authenticated_error"} {
		if m, ok := c.member(class, name, 0); ok && m.kind == defFunction {
			return true
		}
	}
	return false
}
