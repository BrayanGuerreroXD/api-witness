package packs

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MatchVersion reports whether version lies in a range such as ">=3.0 <4.0":
// comparisons separated by spaces that must all hold, with the operators >=, >,
// <=, < and =. An empty range holds for every version. An empty version matches
// no other range. Suffixes such as "-M1" or ".RELEASE" are ignored and missing
// parts are zero. It fails on a range or version it cannot read.
func MatchVersion(versionRange, version string) (bool, error) {
	terms := strings.Fields(versionRange)
	if len(terms) == 0 {
		return true, nil
	}
	var have []int
	if version != "" {
		var ok bool
		if have, ok = versionParts(version); !ok {
			return false, fmt.Errorf("version %q: not a number", version)
		}
	}
	matches := version != ""
	for _, term := range terms {
		number := strings.TrimLeft(term, "<>=")
		operator := term[:len(term)-len(number)]
		want, ok := versionParts(number)
		if !ok {
			return false, fmt.Errorf("version range %q: bad term %q", versionRange, term)
		}
		c := compareParts(have, want)
		var holds bool
		switch operator {
		case ">=":
			holds = c >= 0
		case ">":
			holds = c > 0
		case "<=":
			holds = c <= 0
		case "<":
			holds = c < 0
		case "=", "":
			holds = c == 0
		default:
			return false, fmt.Errorf("version range %q: bad operator %q", versionRange, operator)
		}
		matches = matches && holds
	}
	return matches, nil
}

// versionParts reads the leading numbers of a version.
func versionParts(version string) ([]int, bool) {
	version = strings.TrimPrefix(version, "v")
	if i := strings.IndexAny(version, "-+"); i >= 0 {
		version = version[:i]
	}
	var out []int
	for part := range strings.SplitSeq(version, ".") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			break
		}
		out = append(out, n)
	}
	return out, len(out) > 0
}

func compareParts(a, b []int) int {
	for len(a) < len(b) {
		a = append(slices.Clip(a), 0)
	}
	for len(b) < len(a) {
		b = append(slices.Clip(b), 0)
	}
	return slices.Compare(a, b)
}
