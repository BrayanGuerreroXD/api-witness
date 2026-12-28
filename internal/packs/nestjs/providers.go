package nestjs

import "github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"

// provide records one entry of "providers".
func (a *analysis) provide(file string, e syntax.Node) {
	if e.Kind() != "object" {
		return
	}
	g := a.graph
	token, _ := property(e, "provide")
	useClass, _ := property(e, "useClass")
	existing, _ := property(e, "useExisting")
	useValue, _ := property(e, "useValue")
	factory, _ := property(e, "useFactory")
	ref := a.ref(file, e, "providers")
	module, name := a.origin(file, token.Text())
	if module == "@nestjs/core" {
		c := component{file: file, ref: ref, opaque: true}
		switch {
		case !useClass.IsZero():
			c = a.component(file, useClass, nil, ref, 0)
		case !useValue.IsZero():
			c = a.component(file, useValue, nil, ref, 0)
		case !factory.IsZero():
			body := unwrap(factory.Field("body"))
			if body.Kind() == "new_expression" {
				c = a.component(file, body, nil, ref, 0)
			}
		}
		if c.name == "" {
			c.name = name
		}
		switch name {
		case "APP_PIPE":
			g.pipes = append(g.pipes, c)
		case "APP_FILTER":
			g.filters = append(g.filters, c)
		case "APP_GUARD":
			g.guards = append(g.guards, c)
		case "APP_INTERCEPTOR":
			g.interceptors = append(g.interceptors, c)
		}
		return
	}
	p := provider{ref: ref}
	switch {
	case !useClass.IsZero():
		p.class = a.resolve(file, useClass.Text())
		p.opaque = p.class == nil
	case !existing.IsZero():
		if have, ok := g.providers[a.token(file, existing)]; ok {
			p = have
		} else {
			p.class = a.resolve(file, existing.Text())
			p.opaque = p.class == nil
		}
	default:
		p.opaque = true
	}
	g.providers[a.token(file, token)] = p
}

// token is the identity of an injection token.
func (a *analysis) token(file string, n syntax.Node) string {
	n = unwrap(n)
	if c := a.resolve(file, n.Text()); c != nil {
		return c.qualified
	}
	if v := a.text(file, n, nil, 0); v.known {
		return v.text
	}
	return n.Text()
}
