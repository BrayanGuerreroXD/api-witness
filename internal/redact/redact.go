// Package redact masks secrets in text before it is stored or shown.
//
// Masking has three layers: the exact values of the secrets known to a run, in
// their common encodings; the names of headers and fields that carry
// credentials; and the shapes of common token formats. It is best effort: a
// secret that is transformed in another way (hashed, compressed, split,
// reversed or encoded twice) is not found.
package redact

import (
	"cmp"
	"slices"
	"strings"
)

// Mask replaces every secret that is found.
const Mask = "[masked]"

const (
	// minLearned is the shortest value learned from a sensitive field. Shorter
	// ones, such as "100" in max_tokens, would mask unrelated text.
	minLearned = 6
	// minPartial is the shortest beginning of a secret masked at a cut.
	minPartial = 4
	// maxLearned bounds the values learned from one run, so that a long list of
	// tokens in a response cannot stall masking.
	maxLearned = 100
)

// Redactor masks text. It is built for one run from the secrets resolved for
// it, and is not safe for concurrent use.
type Redactor struct {
	forms   map[string]bool // every encoding of every known secret
	names   map[string]bool // extra sensitive names, normalised
	learned int
}

// New returns a redactor that knows the given secret values.
func New(secrets ...string) *Redactor {
	r := &Redactor{forms: map[string]bool{}, names: map[string]bool{}}
	for _, secret := range secrets {
		r.Add(secret)
	}
	return r
}

// Add makes a secret value known. Empty values are ignored.
func (r *Redactor) Add(secret string) {
	if secret == "" {
		return
	}
	for _, form := range encodings(secret) {
		if form != "" {
			r.forms[form] = true
		}
	}
}

// AddName marks a header, field or query parameter name as sensitive, such as
// the one configured for an API key.
func (r *Redactor) AddName(name string) {
	if name != "" {
		r.names[normalise(name)] = true
	}
}

// Learn makes known a value found under a sensitive name, so that copies of it
// elsewhere are masked too.
func (r *Redactor) Learn(value string) {
	value = strings.TrimSpace(value)
	word := strings.ToLower(value)
	if len(value) < minLearned || r.learned >= maxLearned || r.forms[value] || value == Mask ||
		word == "bearer" || slices.Contains(sensitiveParts, word) {
		return
	}
	r.learned++
	r.Add(value)
}

// String masks known secrets and common token formats in s.
func (r *Redactor) String(s string) string {
	return maskPatterns(r.maskKnown(s))
}

// Holds reports whether s contains a known secret.
func (r *Redactor) Holds(s string) bool {
	for form := range r.forms {
		if strings.Contains(s, form) {
			return true
		}
	}
	return false
}

// Cut masks the end of a text that was cut at a size limit, when that end is
// the beginning of a known secret.
func (r *Redactor) Cut(s string) string {
	longest := 0
	for form := range r.forms {
		for n := min(len(form)-1, len(s)); n >= minPartial && n > longest; n-- {
			if strings.HasSuffix(s, form[:n]) {
				longest = n
				break
			}
		}
	}
	if longest == 0 {
		return s
	}
	return s[:len(s)-longest] + Mask
}

type span struct{ start, end int }

// maskKnown replaces every occurrence of a known secret. Overlapping matches
// are merged first, so that no part of either secret is left.
func (r *Redactor) maskKnown(s string) string {
	var spans []span
	for form := range r.forms {
		for from := 0; ; {
			i := strings.Index(s[from:], form)
			if i < 0 {
				break
			}
			spans = append(spans, span{from + i, from + i + len(form)})
			from += i + 1
		}
	}
	if len(spans) == 0 {
		return s
	}
	slices.SortFunc(spans, func(a, b span) int { return cmp.Compare(a.start, b.start) })

	var out strings.Builder
	done := 0
	current := spans[0]
	flush := func() {
		out.WriteString(s[done:current.start])
		out.WriteString(Mask)
		done = current.end
	}
	for _, next := range spans[1:] {
		if next.start <= current.end {
			current.end = max(current.end, next.end)
			continue
		}
		flush()
		current = next
	}
	flush()
	out.WriteString(s[done:])
	return out.String()
}
