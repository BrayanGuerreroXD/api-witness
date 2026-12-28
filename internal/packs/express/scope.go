package express

import "slices"

// lookup finds what a name stands for where it is written.
func (a *analysis) lookup(f *file, at node, name string, e env, depth int) value {
	if depth > maxDepth {
		return unknown()
	}
	if name == "this" {
		return a.this(f, at)
	}
	for p := at.Parent(); !p.IsZero(); p = p.Parent() {
		switch {
		case p.Kind() == "for_in_statement":
			if v, ok := e[name]; ok {
				return v
			}
		case isFunction(p):
			if v, ok := a.parameter(f, p, name, e, depth); ok {
				return v
			}
		case p.Kind() == "catch_clause" && p.Field("parameter").Text() == name:
			return unknown()
		case p.Kind() == "statement_block" || p.Kind() == "program":
			for _, s := range a.declaring(f, p)[name] {
				if v, ok := a.declaration(f, s, name, e, depth); ok {
					return v
				}
			}
		}
	}
	switch name {
	case "require", "module", "exports":
		return unknown()
	case "process":
		return lib("process")
	}
	return unknown()
}

func (a *analysis) parameter(f *file, fn node, name string, e env, depth int) (value, bool) {
	for _, p := range parameters(fn) {
		id, fallback, typ := pattern(p)
		if id.Kind() == "object_pattern" {
			if binding(id, name) == "" {
				continue
			}
			if v, ok := e[name]; ok {
				return v, true
			}
			return unknown(), true
		}
		if id.Text() != name {
			continue
		}
		if v, ok := e[name]; ok {
			return v, true
		}
		if !fallback.IsZero() {
			return a.eval(f, fallback, e, depth+1), true
		}
		if !typ.IsZero() {
			return a.typed(f, typ, depth), true
		}
		return value{text: name}, true
	}
	return unknown(), false
}

// typed returns an instance of the class or interface a type annotation names.
func (a *analysis) typed(f *file, annotation node, depth int) value {
	for _, t := range annotation.NamedChildren() {
		if t.Kind() != "type_identifier" {
			continue
		}
		if s, ok := a.idx.Resolve(f.path, t.Text()); ok {
			if target := a.file(s.File); target != nil {
				kind := vInstance
				return value{kind: kind, text: s.Name, file: target, node: s.Node}
			}
		}
	}
	return unknown()
}

// binding returns the property an object pattern binds to a name, or "".
func binding(objectPattern node, name string) string {
	for _, p := range objectPattern.NamedChildren() {
		switch p.Kind() {
		case "shorthand_property_identifier_pattern":
			if p.Text() == name {
				return name
			}
		case "pair_pattern":
			if p.Field("value").Text() == name {
				return p.Field("key").Text()
			}
		case "object_assignment_pattern":
			if p.Field("left").Text() == name {
				return name
			}
		}
	}
	return ""
}

func (a *analysis) declaration(f *file, s node, name string, e env, depth int) (value, bool) {
	switch s.Kind() {
	case "export_statement":
		return a.declaration(f, s.Field("declaration"), name, e, depth)
	case "import_statement":
		return a.importOf(f, s, name, depth)
	case "function_declaration", "generator_function_declaration", "class_declaration",
		"abstract_class_declaration":
		if s.Field("name").Text() == name {
			return a.eval(f, s, e, depth+1), true
		}
	case "lexical_declaration", "variable_declaration":
		for _, d := range s.NamedChildren() {
			if d.Kind() != "variable_declarator" {
				continue
			}
			id, v := d.Field("name"), d.Field("value")
			switch id.Kind() {
			case "identifier":
				if id.Text() != name {
					continue
				}
				out := a.eval(f, v, e, depth+1)
				if out.kind == vFunc && out.text == "" || out.kind == vSchema && out.text == "" {
					out.text = name
				}
				if out.kind == vUnknown && !d.Field("type").IsZero() {
					out = a.typed(f, d.Field("type"), depth)
				}
				return out, true
			case "object_pattern":
				if key := binding(id, name); key != "" {
					return a.member(a.eval(f, v, e, depth+1), key, depth+1), true
				}
			}
		}
	}
	return unknown(), false
}

func (a *analysis) importOf(f *file, s node, name string, depth int) (value, bool) {
	spec := literal(s.Field("source"))
	for _, c := range child(s, "import_clause").NamedChildren() {
		switch c.Kind() {
		case "identifier":
			if c.Text() == name {
				return a.imported(f, spec, "default", depth+1), true
			}
		case "namespace_import":
			if child(c, "identifier").Text() == name {
				return a.imported(f, spec, "*", depth+1), true
			}
		case "named_imports":
			for _, i := range c.NamedChildren() {
				original := i.Field("name").Text()
				local := i.Field("alias").Text()
				if local == "" {
					local = original
				}
				if local == name && i.Kind() == "import_specifier" {
					return a.imported(f, spec, original, depth+1), true
				}
			}
		}
	}
	return unknown(), false
}

// this returns the instance of the class that surrounds a node.
func (a *analysis) this(f *file, at node) value {
	for p := at.Parent(); !p.IsZero(); p = p.Parent() {
		if slices.Contains([]string{"class_declaration", "class", "abstract_class_declaration"}, p.Kind()) {
			return value{kind: vInstance, text: p.Field("name").Text(), file: f, node: p}
		}
	}
	return unknown()
}

// classMember reads a method or field of a class of the project.
func (a *analysis) classMember(v value, name string, depth int) value {
	var constructor node
	for _, c := range v.node.Field("body").NamedChildren() {
		field := c.Field("name")
		if field.IsZero() {
			field = c.Field("property")
		}
		switch {
		case c.Kind() == "method_definition" && field.Text() == "constructor":
			constructor = c
		case field.Text() != name:
		case c.Kind() == "method_definition" || c.Kind() == "method_signature":
			return value{kind: vFunc, text: v.text + "." + name, file: v.file, node: c, env: v.env}
		case !c.Field("value").IsZero():
			out := a.eval(v.file, c.Field("value"), v.env, depth+1)
			if out.kind == vFunc {
				out.text = v.text + "." + name
			}
			return out
		case !c.Field("type").IsZero():
			return a.typed(v.file, c.Field("type"), depth)
		}
	}
	// A constructor parameter property, or an assignment to "this".
	for _, p := range parameters(constructor) {
		if id, _, typ := pattern(p); id.Text() == name && !child(p, "accessibility_modifier", "readonly").IsZero() {
			return a.typed(v.file, typ, depth)
		}
	}
	var assigned node
	each(constructor.Field("body"), func(n node) bool {
		if n.Kind() == "assignment_expression" && n.Field("left").Text() == "this."+name {
			assigned = n.Field("right")
		}
		return assigned.IsZero()
	})
	if !assigned.IsZero() {
		return a.eval(v.file, assigned, v.env, depth+1)
	}
	for _, super := range child(v.node, "class_heritage").NamedChildren() {
		if parent := a.eval(v.file, superName(super), nil, depth+1); parent.kind == vClass {
			return a.classMember(value{kind: vInstance, text: v.text, file: parent.file, node: parent.node}, name, depth+1)
		}
	}
	return unknown()
}

func superName(heritage node) node {
	if heritage.Kind() == "extends_clause" {
		return heritage.Field("value")
	}
	return heritage
}
