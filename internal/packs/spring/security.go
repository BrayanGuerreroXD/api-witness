package spring

import (
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

// security reports the presence of Spring Security once.
func (a *analysis) security() {
	for _, m := range a.modules {
		if m.security != (knowledge.SourceRef{}) {
			a.fact(knowledge.KindAuth, "", "application", knowledge.Value{}, sourceEvidence(m.security))
			return
		}
	}
}

// securityConfig reports the rules that decide which route needs what.
func (a *analysis) securityConfig(c *class) {
	legacy := slices.ContainsFunc(c.supers, func(s syntax.Node) bool {
		return strings.Contains(s.Text(), "WebSecurityConfigurerAdapter")
	})
	for _, m := range c.methods {
		ret := m.ret.Text()
		if ret == "SecurityFilterChain" || ret == "SecurityWebFilterChain" || legacy && m.name == "configure" {
			a.unsupported(m.symbol(), "Which security rule applies to which route is not read.", "",
				a.ref(c.file, m.node, m.symbol()))
		}
	}
}
