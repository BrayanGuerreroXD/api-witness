package main

import (
	"bytes"
	"fmt"
	"strings"
)

// renderNotices builds THIRD_PARTY_NOTICES from dependencies in a stable order.
func renderNotices(deps []dependency) []byte {
	var out bytes.Buffer
	out.WriteString("Third-party notices\n\nApiWitness includes the following third-party software.\n")
	rule := strings.Repeat("=", 72)
	for _, dep := range deps {
		licences := strings.Join(dep.licences, ", ")
		if licences == "" {
			licences = "see text"
		}
		fmt.Fprintf(&out, "\n%s\n%s %s\nLicence: %s\n%s\n", rule, dep.name, dep.version, licences, rule)
		for _, text := range dep.texts {
			fmt.Fprintf(&out, "\n%s\n", strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n")))
		}
	}
	return out.Bytes()
}
