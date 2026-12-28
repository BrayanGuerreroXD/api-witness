package express

// loop is a loop that surrounds a call.
type loop struct {
	items   node // what is iterated
	binding node // the pattern each item is bound to
}

// loopOf returns the only loop around a node, and whether there is exactly one.
func loopOf(n node) (found loop, count int) {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "for_statement", "while_statement", "do_statement":
			count++
		case "for_in_statement":
			count++
			if child(p, "of").Kind() == "of" {
				found = loop{p.Field("right"), p.Field("left")}
			}
		case "call_expression":
			fn, args := p.Field("function"), arguments(p)
			switch fn.Field("property").Text() {
			case "forEach", "map", "flatMap":
				count++
				if len(args) > 0 && isFunction(args[0]) {
					if params := parameters(args[0]); len(params) > 0 {
						binding, _, _ := pattern(params[0])
						found = loop{fn.Field("object"), binding}
					}
				}
			case "reduce":
				count++
			}
		}
	}
	return found, count
}

// unroll binds the loop variable to each item of a list written in the source.
func (a *analysis) unroll(f *file, l loop) []env {
	if l.items.IsZero() {
		return nil
	}
	list := a.eval(f, l.items, nil, 0)
	if list.kind != vArray {
		return nil
	}
	var out []env
	for _, c := range list.node.NamedChildren() {
		if c.Kind() == "comment" {
			continue
		}
		item := a.eval(list.file, c, list.env, 0)
		if item.kind != vObject && item.kind != vArray && item.kind != vString {
			return nil
		}
		bound := env{}
		switch l.binding.Kind() {
		case "identifier":
			bound[l.binding.Text()] = item
		case "object_pattern":
			each(l.binding, func(n node) bool {
				if n.Kind() == "shorthand_property_identifier_pattern" {
					bound[n.Text()] = a.member(item, n.Text(), 0)
				}
				if n.Kind() == "pair_pattern" {
					bound[n.Field("value").Text()] = a.member(item, n.Field("key").Text(), 0)
				}
				return true
			})
		case "array_pattern":
			parts := a.elements(item, 0)
			for i, p := range l.binding.NamedChildren() {
				if i < len(parts) {
					bound[p.Text()] = parts[i]
				}
			}
		default:
			return nil
		}
		out = append(out, bound)
	}
	return out
}

// readable reports whether a path can be computed for one item.
func (a *analysis) readable(reg registration) bool {
	if reg.path.IsZero() {
		return false
	}
	for _, v := range a.elements(a.eval(reg.file, reg.path, reg.env, 0), 0) {
		if v.kind != vString {
			return false
		}
	}
	return true
}

// conditional reports whether a node runs only under a condition.
func conditional(n node) bool {
	for p := n.Parent(); !p.IsZero(); p = p.Parent() {
		switch p.Kind() {
		case "if_statement", "switch_statement", "ternary_expression":
			return true
		}
	}
	return false
}
