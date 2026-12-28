package fastapi

import "github.com/BrayanGuerreroXD/api-witness/internal/packs"

// Capabilities states what the pack reads.
func (*Pack) Capabilities() []packs.Capability {
	yes := func(name string) packs.Capability { return packs.Capability{Name: name, Support: packs.Supported} }
	partly := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Partial, Note: note}
	}
	no := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Unsupported, Note: note}
	}
	return []packs.Capability{
		yes("FastAPI, APIRouter and include_router with prefixes"),
		yes("path operation decorators and add_api_route"),
		yes("path, query, header, cookie, form and body parameters"),
		yes("Pydantic models, dataclasses, enums, generics and aliases"),
		yes("response_model, return annotations and status_code"),
		yes("HTTPException and exception handlers"),
		yes("Depends with functions and classes of the project"),
		yes("class based views bound to a router by a decorator"),
		yes("401 and 403 of the security classes for missing credentials"),
		partly("security helpers", "the scheme is read; scopes are not"),
		partly("calls", "followed while the class of the object is known"),
		partly("values from constants", "settings that the environment can change become gaps"),
		partly("custom validators", "recorded by name only"),
		no("routers registered in loops or built dynamically", "reported as gaps"),
		no("statuses computed at runtime", "reported as gaps"),
		no("dependencies and models from libraries", "reported as gaps"),
		no("websockets and middleware", "not read"),
	}
}
