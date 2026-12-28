package fastapi

import (
	"context"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

const (
	passwordRule   = "fastapi.security.password.401"
	missingRule    = "fastapi.security.missing.401"
	oldMissingRule = "fastapi.security.missing.403"
)

// alwaysUnauthorized are the classes that answered 401 before the others did.
var alwaysUnauthorized = []string{"HTTPBasic", "OAuth2PasswordBearer", "OAuth2AuthorizationCodeBearer"}

// exactVersions lists the modules that pin FastAPI rather than bound it.
func exactVersions(ctx context.Context, idx *reader.Index) map[string]bool {
	out := map[string]bool{}
	modules, err := buildModules(ctx, idx)
	if err != nil {
		return out
	}
	for _, m := range modules {
		if m.exact {
			out[strings.TrimPrefix(m.dir, ".")] = true
		}
	}
	return out
}

// exactSpec reports a specifier that names one version.
func exactSpec(spec string) bool {
	term, _, more := strings.Cut(spec, ",")
	term = strings.TrimSpace(term)
	return !more && (strings.HasPrefix(term, "==") || versionNumber.MatchString(term))
}

// missingCredentials emits what a security class answers to a request without
// credentials, unless the project replaces the answer.
func (a *analysis) missingCredentials(operation string, u authUse, t handlerTable) {
	if u.overridden || len(u.refs) == 0 {
		return
	}
	trigger := u.refs[0]
	rule, ok := a.rules[passwordRule]
	if !slices.Contains(alwaysUnauthorized, u.class) {
		version, module := a.version(trigger.Path)
		rule, ok = a.rules[missingRule]
		old := a.rules[oldMissingRule]
		if holds, err := packs.MatchVersion(old.VersionRange, version); err == nil && holds {
			rule = old
			// A lower bound may install a release that answers otherwise.
			if !a.exact[module] {
				a.outcome(operation, rule.Condition, rule.Status, ruleEvidence(rule, "", trigger))
				return
			}
		}
	}
	if !ok {
		return
	}
	h, handled := a.lookup(t, exception{name: httpException, http: true, class: &def{kind: defLibrary, name: httpException}})
	switch {
	case handled && h.unreadable, !handled && t.unknown != nil:
		at := h
		if !handled {
			at = *t.unknown
		}
		a.gap(knowledge.GapUnsupportedSyntax, httpException, at.file, at.node,
			"An exception handler may replace the status of missing credentials.")
	case handled && !h.passthrough:
		a.outcome(operation, conditionFor(h.status, httpException), h.status,
			sources(append([]knowledge.SourceRef{trigger}, h.refs...)...)...)
	default:
		a.byRule(operation, rule.ID, trigger.Path, trigger)
	}
}

// version returns the version of the module of a file.
func (a *analysis) version(file string) (version, module string) {
	best := -1
	for _, m := range a.modules {
		within := m.Module == "" || strings.HasPrefix(file, m.Module+"/")
		if within && len(m.Module) > best {
			version, module, best = m.Version, m.Module, len(m.Module)
		}
	}
	return version, module
}

func ruleEvidence(rule packs.Rule, version string, trigger knowledge.SourceRef) knowledge.Evidence {
	return knowledge.Evidence{Type: knowledge.EvidenceRule, Rule: &knowledge.RuleRef{
		ID: rule.ID, Framework: rule.Framework, VersionRange: rule.VersionRange,
		DetectedVersion: version, DocURL: rule.DocURL, Trigger: trigger}}
}
