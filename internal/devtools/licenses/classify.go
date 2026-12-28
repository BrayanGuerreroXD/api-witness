package main

import (
	"regexp"
	"slices"
	"strings"
)

// signature recognises one licence by phrases of its normalised text.
type signature struct {
	id      string
	allowed bool
	pattern *regexp.Regexp
}

func signatures() []signature {
	sig := func(id string, allowed bool, pattern string) signature {
		return signature{id: id, allowed: allowed, pattern: regexp.MustCompile(pattern)}
	}
	return []signature{
		sig("MIT", true, `permission is hereby granted, free of charge, to any person obtaining a copy.*the above copyright notice and this permission notice`),
		sig("BSD", true, `redistribution and use in source and binary forms, with or without modification, are permitted`),
		sig("ISC", true, `permission to use, copy, modify, and(/or)? distribute this software for any purpose with or without fee is hereby granted`),
		sig("Apache-2.0", true, `apache license,? (version 2\.0|v2\.0)`),
		sig("Unlicense", true, `this is free and unencumbered software released into the public domain`),
		sig("CC0", true, `cc0 1\.0 universal`),
		sig("Public-Domain", true, `(dedicated to|placed in|released into) the public domain`),

		sig("AGPL", false, `gnu affero general public license`),
		sig("LGPL", false, `gnu (lesser|library) general public license`),
		sig("GPL", false, `gnu general public license`),
		sig("MPL", false, `mozilla public license`),
		sig("EPL", false, `eclipse public license`),
		sig("CDDL", false, `common development and distribution license`),
		sig("BUSL", false, `business source license`),
		sig("SSPL", false, `server side public license`),
		sig("Elastic", false, `elastic license`),
		sig("PolyForm", false, `polyform [a-z ]*license`),
		sig("Commons-Clause", false, `commons clause`),
		sig("CC-BY", false, `creative commons attribution`),
		sig("BSD-4-Clause", false, `all advertising materials mentioning features or use of this software`),
		sig("JSON", false, `shall be used for good, not evil`),
	}
}

// classify returns every licence recognised in a licence text. A file may hold
// several, and each of them is reported.
func classify(text string) []string {
	normal := normalise(text)
	var ids []string
	for _, s := range signatures() {
		if s.pattern.MatchString(normal) {
			ids = append(ids, s.id)
		}
	}
	return ids
}

// normalise lower-cases a text, drops comment and quote markers at the start
// of lines, and collapses white space so phrases match across line breaks.
func normalise(text string) string {
	lines := strings.Split(strings.ToLower(text), "\n")
	for i, line := range lines {
		lines[i] = strings.TrimLeft(line, " \t>#*/")
	}
	return strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
}

// acceptable reports whether at least one licence was found and all of them
// are allowed.
func acceptable(ids []string) bool {
	all := signatures()
	for _, id := range ids {
		if !slices.ContainsFunc(all, func(s signature) bool { return s.id == id && s.allowed }) {
			return false
		}
	}
	return len(ids) > 0
}
