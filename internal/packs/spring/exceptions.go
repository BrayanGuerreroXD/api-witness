package spring

import "strings"

// libraryParents is the superclass of the library exceptions that handlers
// commonly name.
var libraryParents = map[string]string{
	"Exception": "Throwable", "Error": "Throwable", "RuntimeException": "Exception",
	"IOException": "Exception", "IllegalArgumentException": "RuntimeException",
	"IllegalStateException": "RuntimeException", "NoSuchElementException": "RuntimeException",
	"UnsupportedOperationException": "RuntimeException", "NullPointerException": "RuntimeException",
	"PersistenceException": "RuntimeException", "EntityNotFoundException": "PersistenceException",
	"NestedRuntimeException": "RuntimeException", "ErrorResponseException": "NestedRuntimeException",
	"ResponseStatusException": "ErrorResponseException", "ServerWebInputException": "ResponseStatusException",
	"WebExchangeBindException": "ServerWebInputException", "BindException": "Exception",
	"MethodArgumentNotValidException": "BindException", "AccessDeniedException": "RuntimeException",
	"DataAccessException": "NestedRuntimeException", "DataIntegrityViolationException": "DataAccessException",
	"AuthenticationException": "RuntimeException", "UsernameNotFoundException": "AuthenticationException",
	"BadCredentialsException": "AuthenticationException", "AccountStatusException": "AuthenticationException",
	"DisabledException": "AccountStatusException", "LockedException": "AccountStatusException",
}

// ancestors returns a type and its supertypes by simple name, nearest first.
// c is nil for a library type.
func (a *analysis) ancestors(name string, c *class) []string {
	out := []string{name}
	for depth := 0; c != nil && depth < maxTypeDepth*2; depth++ {
		if len(c.extends) == 0 {
			return out
		}
		super := c.extends[0].Text()
		name = simpleName(super)
		out = append(out, name)
		c = a.resolve(c.file, super)
	}
	if libraryParents[name] == "" && name != "Throwable" {
		name = "RuntimeException" // an unknown library exception
		out = append(out, name)
	}
	for libraryParents[name] != "" {
		name = libraryParents[name]
		out = append(out, name)
	}
	return out
}

// isException reports whether a created object can be thrown.
func (a *analysis) isException(name string, c *class) bool {
	if c == nil {
		return strings.HasSuffix(name, "Exception")
	}
	for depth := 0; depth < maxTypeDepth*2; depth++ {
		if len(c.extends) == 0 {
			return false
		}
		super := c.extends[0].Text()
		if c = a.resolve(c.file, super); c == nil {
			short := simpleName(super)
			return strings.HasSuffix(short, "Exception") || short == "Throwable" || short == "Error"
		}
	}
	return false
}
