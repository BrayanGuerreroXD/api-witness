package spring

import "github.com/BrayanGuerreroXD/api-witness/internal/packs"

// Capabilities states what the pack reads (RD-7).
func (Pack) Capabilities() []packs.Capability {
	yes := func(name string) packs.Capability { return packs.Capability{Name: name, Support: packs.Supported} }
	partial := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Partial, Note: note}
	}
	no := func(name, note string) packs.Capability {
		return packs.Capability{Name: name, Support: packs.Unsupported, Note: note}
	}
	return []packs.Capability{
		yes("annotated controllers and mappings, with prefixes and project constants"),
		yes("path, query, header and body parameters"),
		yes("classes, records, enums, nested, inherited and generic DTOs of the project"),
		yes("Bean Validation constraints"),
		yes("status from ResponseEntity, @ResponseStatus, ResponseStatusException and exception handlers"),
		yes("context path and base path from application.properties and application.yml"),
		partial("calls through injected components", "followed while exactly one implementation exists, to depth 8"),
		partial("Spring Security", "its presence is reported; which rule applies to which route is not"),
		partial("custom validators", "recorded by name only"),
		no("RouterFunction routes", "reported as a gap"),
		no("mappings inherited from library interfaces", "reported as a gap"),
		no("custom argument resolvers", "reported as a gap"),
		no("types from libraries", "reported as a gap"),
		no("status computed at runtime", "reported as a gap"),
		no("profile-dependent values", "reported as a gap"),
		no("filters and interceptors", "their effect on responses is not read"),
	}
}
