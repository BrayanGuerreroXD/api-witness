package redact

import (
	"regexp"
	"strings"
)

var (
	// literal is a quoted string of source code.
	literal = regexp.MustCompile("\"(?:[^\"\\\\\n]|\\\\.)*\"|'(?:[^'\\\\\n]|\\\\.)*'|`[^`\n]*`")
	// word is a name, also one written inside quotes such as "X-API-Key".
	word = regexp.MustCompile(`[A-Za-z_$][A-Za-z0-9_$-]*`)
	// assigns finds the first assignment of a line, not a comparison.
	assigns = regexp.MustCompile(`(?:^|[^=!<>])(:?=)(?:[^=>]|$)`)
	// hands finds the name that a literal is given to as an argument, a pair
	// or a comparison: f("x"), put("name", "x"), 'name': 'x', name == "x".
	hands = regexp.MustCompile(`([A-Za-z_$][A-Za-z0-9_$-]*)["']?\s*(?:\(|,|:|==|!=|\.equals\()\s*$`)
)

// addressSuffixes end names that hold where something is, not what it is.
var addressSuffixes = []string{"url", "uri", "path"}

// Code masks the string literals of one line of source that a sensitive name
// receives. It is best effort and reads no grammar: a name and its value on
// different lines are not connected.
func (r *Redactor) Code(line string) string {
	found := literal.FindAllStringIndex(line, -1)
	if found == nil {
		return line
	}
	// Literals are blanked so that nothing inside them reads as an operator.
	bare := []byte(line)
	for _, at := range found {
		for i := at[0] + 1; i < at[1]-1; i++ {
			bare[i] = ' '
		}
	}
	assigned := len(line)
	if at := assigns.FindSubmatchIndex(bare); at != nil {
		for _, name := range word.FindAllString(line[:at[2]], -1) {
			if r.holdsSecrets(name) {
				assigned = at[3]
			}
		}
	}

	var out strings.Builder
	done := 0
	for _, at := range found {
		given := hands.FindStringSubmatch(line[:at[0]])
		if at[1]-at[0] <= 2 || at[0] < assigned && (given == nil || !r.holdsSecrets(given[1])) {
			continue
		}
		out.WriteString(line[done : at[0]+1])
		out.WriteString(Mask)
		done = at[1] - 1
	}
	out.WriteString(line[done:])
	return out.String()
}

func (r *Redactor) holdsSecrets(name string) bool {
	if !r.Sensitive(name) {
		return false
	}
	lower := strings.ToLower(name)
	for _, suffix := range addressSuffixes {
		if strings.HasSuffix(lower, suffix) {
			return false
		}
	}
	return true
}
