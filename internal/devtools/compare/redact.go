package main

import (
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	address   = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	shortName = regexp.MustCompile(`(?i)([\\/])[A-Z0-9_]{1,6}~[0-9]`)
)

// redactor removes local paths and names of this machine from what is kept.
type redactor struct {
	pattern []*regexp.Regexp
	with    []string
}

// add replaces a path or a name, in the ways it can be written inside JSON.
func (r *redactor) add(value, with string) {
	if len(value) < 3 {
		return
	}
	slashed := strings.ReplaceAll(value, `\`, "/")
	forms := []string{strings.ReplaceAll(value, `\`, `\\\\`), strings.ReplaceAll(value, `\`, `\\`), value, slashed}
	if len(slashed) > 2 && slashed[1] == ':' {
		forms = append(forms, "/"+strings.ToLower(slashed[:1])+slashed[2:])
	}
	for _, form := range slices.Compact(forms) {
		r.pattern = append(r.pattern, regexp.MustCompile("(?i)"+regexp.QuoteMeta(form)))
		r.with = append(r.with, with)
	}
}

// newRedactor knows the folders given, longest first, and the user of this
// machine.
func newRedactor(folders map[string]string) *redactor {
	r := &redactor{}
	var paths []string
	for path := range folders {
		paths = append(paths, path)
	}
	slices.SortFunc(paths, func(a, b string) int { return len(b) - len(a) })
	for _, path := range paths {
		r.add(path, folders[path])
		if long, err := filepath.EvalSymlinks(path); err == nil && long != path {
			r.add(long, folders[path])
		}
	}
	var names []string
	if home, err := os.UserHomeDir(); err == nil {
		r.add(home, "<home>")
		names = append(names, filepath.Base(home))
	}
	if u, err := user.Current(); err == nil {
		names = append(names, u.Username[strings.LastIndex(u.Username, `\`)+1:], u.Name)
	}
	names = append(names, os.Getenv("USERNAME"), os.Getenv("USER"), os.Getenv("COMPUTERNAME"), os.Getenv("USERDOMAIN"))
	for _, name := range names {
		r.add(name, "<user>")
	}
	return r
}

func (r *redactor) apply(data []byte) []byte {
	for i, p := range r.pattern {
		data = p.ReplaceAllLiteral(data, []byte(r.with[i]))
	}
	data = address.ReplaceAll(data, []byte("<email>"))
	return shortName.ReplaceAll(data, []byte("${1}<user>"))
}
