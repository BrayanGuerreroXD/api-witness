package fastapi

import (
	"strings"
	"unicode"
)

// The naming of the pyhumps package, which many projects use as their alias
// generator. See https://github.com/nficano/humps/blob/master/humps/main.py.

// humpsNames are the generators of pyhumps, by the dotted path they are
// imported from.
var humpsNames = map[string]string{
	"humps.camelize": "humps.camelize", "humps.main.camelize": "humps.camelize",
	"humps.pascalize": "humps.pascalize", "humps.main.pascalize": "humps.pascalize",
	"humps.decamelize": "humps.decamelize", "humps.main.decamelize": "humps.decamelize",
}

// unchanged reports a name pyhumps returns as it is: all capitals or digits.
func unchanged(s string) bool {
	return upper(s) || s != "" && strings.IndexFunc(s, func(r rune) bool { return !unicode.IsNumber(r) }) < 0
}

// upper is Python's str.isupper: a cased letter and no lower case one.
func upper(s string) bool {
	return strings.IndexFunc(s, unicode.IsUpper) >= 0 && strings.IndexFunc(s, unicode.IsLower) < 0
}

func separator(r rune) bool { return r == '_' || r == '-' }

// camelize drops the separators between two characters and capitalises the
// second one.
func camelize(s string) string {
	if unchanged(s) {
		return s
	}
	r := []rune(s)
	if len(r) > 0 && !upper(string(r[:min(2, len(r))])) {
		r[0] = unicode.ToLower(r[0])
	}
	var out []rune
	for i := 0; i < len(r); i++ {
		end := i
		for end < len(r) && separator(r[end]) {
			end++
		}
		if end > i && end < len(r) && i > 0 && !separator(r[i-1]) {
			out = append(out, unicode.ToUpper(r[end]))
			i = end
			continue
		}
		out = append(out, r[i])
	}
	return string(out)
}

// pascalize capitalises each part and then camelizes.
func pascalize(s string) string {
	if unchanged(s) || s == "" {
		return s
	}
	r := []rune(s)
	for i := range r {
		if !separator(r[i]) && (i == 0 || separator(r[i-1])) {
			r[i] = unicode.ToUpper(r[i])
		}
	}
	out := []rune(camelize(string(r)))
	out[0] = unicode.ToUpper(out[0])
	return string(out)
}

// decamelize splits a name before its capitals, after writing runs of capitals
// and digits as words.
func decamelize(s string) string {
	if unchanged(s) {
		return s
	}
	r := []rune(s)
	capital := func(c rune) bool { return c >= 'A' && c <= 'Z' || unicode.IsDigit(c) }
	for i := 0; i < len(r); {
		end := i
		for end < len(r) && capital(r[end]) {
			end++
		}
		// A run before a lower case letter leaves its last capital to the word.
		stop := end
		if end < len(r) {
			stop--
		}
		cased := false
		for j := i; j < stop; j++ {
			if cased {
				r[j] = unicode.ToLower(r[j])
			} else {
				r[j] = unicode.ToUpper(r[j])
			}
			cased = unicode.IsLetter(r[j])
		}
		i = max(end, i+1)
	}
	var words []string
	start := 0
	for i := 1; i < len(r); i++ {
		if !unicode.IsUpper(r[i]) || unicode.IsDigit(r[i-1]) {
			continue
		}
		cut := i
		for cut > start && separator(r[cut-1]) {
			cut--
		}
		words = append(words, string(r[start:cut]), string(r[cut:i]))
		start = i
	}
	words = append(words, string(r[start:]))
	words = nonEmpty(words)
	return strings.ToLower(strings.Join(words, "_"))
}

func nonEmpty(words []string) []string {
	out := words[:0]
	for _, w := range words {
		if w != "" {
			out = append(out, w)
		}
	}
	return out
}
