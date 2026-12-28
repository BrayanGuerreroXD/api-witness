package nestjs

import (
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"
)

func settingGap(symbol, message string, source knowledge.SourceRef) knowledge.Gap {
	return knowledge.Gap{Reason: knowledge.GapDynamicRoute, Symbol: symbol, Message: message, Source: source}
}

// routeSetting reads a part of every route. A literal default is used, with a
// gap; without one no route of the application is known.
func (a *analysis) routeSetting(app *application, file string, n syntax.Node, locals map[string]syntax.Node,
	ref knowledge.SourceRef, what string) (string, bool) {
	v := a.text(file, n, locals, 0)
	switch {
	case !v.known:
		app.unreadable = true
		app.settingGaps = append(app.settingGaps, settingGap(symbolOf(v, n),
			"The "+what+" is set at run time, so the routes of this application are not listed.", ref))
		return "", false
	case v.setting != "":
		app.settingGaps = append(app.settingGaps, settingGap(v.setting,
			"The "+what+" comes from a setting; its default is used and the environment can change it.", ref))
	}
	return v.text, true
}

func (a *analysis) globalPrefix(app *application, file string, args []syntax.Node, locals map[string]syntax.Node, ref knowledge.SourceRef) {
	if len(args) == 0 {
		return
	}
	prefix, ok := a.routeSetting(app, file, args[0], locals, ref, "global prefix")
	if !ok {
		return
	}
	app.prefix, app.prefixRef = prefix, ref
	if len(args) < 2 {
		return
	}
	excluded, open := property(unwrap(args[1]), "exclude")
	list := unwrap(excluded)
	if list.Kind() == "identifier" {
		if _, v, ok := a.constant(file, list.Text()); ok {
			list = unwrap(v)
		}
	}
	unread := open || args[1].Kind() != "object" || !excluded.IsZero() && list.Kind() != "array"
	for _, n := range list.NamedChildren() {
		e := exclusion{}
		if n.Kind() == "object" {
			p, _ := property(n, "path")
			m, _ := property(n, "method")
			e.method = strings.ToUpper(m.Field("property").Text())
			n = p
		}
		v := a.text(file, n, locals, 0)
		if !v.known {
			unread = true
			continue
		}
		e.path = v.text
		app.excluded = append(app.excluded, e)
	}
	if unread {
		app.settingGaps = append(app.settingGaps, settingGap("setGlobalPrefix",
			"Some exclusions of the global prefix cannot be read; a route may have no prefix.", ref))
	}
}

func (a *analysis) versioning(app *application, file string, args []syntax.Node, locals map[string]syntax.Node, ref knowledge.SourceRef) {
	app.versioned = true
	if len(args) == 0 {
		return
	}
	options := unwrap(args[0])
	kind, open := property(options, "type")
	if open || options.Kind() != "object" {
		app.unreadable = true
		app.settingGaps = append(app.settingGaps, settingGap("enableVersioning",
			"The versioning options cannot be read, so the routes of this application are not listed.", ref))
		return
	}
	if !kind.IsZero() && kind.Field("property").Text() != "URI" {
		app.versioned, app.byHeader = false, true
		return
	}
	if prefix, _ := property(options, "prefix"); !prefix.IsZero() {
		if prefix.Kind() == "false" {
			app.vPrefix = ""
		} else {
			app.vPrefix, _ = a.routeSetting(app, file, prefix, locals, ref, "version prefix")
		}
	}
	if d, _ := property(options, "defaultVersion"); !d.IsZero() {
		versions, ok, symbol := a.versions(file, d, locals)
		if !ok {
			app.unreadable = true
			app.settingGaps = append(app.settingGaps, settingGap(symbol,
				"The default version is set at run time, so the routes of this application are not listed.", ref))
		}
		app.vDefault = versions
	}
}

const neutralVersion = "" // VERSION_NEUTRAL: the route has no version segment

// versions reads one version or a list of them.
func (a *analysis) versions(file string, n syntax.Node, locals map[string]syntax.Node) ([]string, bool, string) {
	n = unwrap(n)
	if n.Text() == "VERSION_NEUTRAL" {
		return []string{neutralVersion}, true, ""
	}
	if n.Kind() == "array" {
		var out []string
		for _, c := range n.NamedChildren() {
			v, ok, symbol := a.versions(file, c, locals)
			if !ok {
				return nil, false, symbol
			}
			out = append(out, v...)
		}
		return out, true, ""
	}
	v := a.text(file, n, locals, 0)
	if !v.known {
		return nil, false, symbolOf(v, n)
	}
	return []string{v.text}, true, v.setting
}
