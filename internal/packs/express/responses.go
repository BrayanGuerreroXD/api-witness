package express

import (
	"regexp"
	"slices"
)

// link is one method of a chain such as "res.status(201).json(user)".
type link struct {
	method string
	args   []node
	at     node
}

var senders = []string{"json", "send", "end", "render", "sendFile", "download", "jsonp", "pipe"}

// responseChain reads a chain of calls on the response.
func (w *walker) responseChain(f frame, n node) bool {
	var links []link
	current := n
	for current.Kind() == "call_expression" && current.Field("function").Kind() == "member_expression" {
		fn := current.Field("function")
		links = append(links, link{fn.Field("property").Text(), arguments(current), fn.Field("property")})
		current = fn.Field("object")
	}
	if len(links) == 0 || w.path(f, current) != "res" {
		return false
	}
	slices.Reverse(links)
	stated := false
	for _, l := range links {
		switch {
		case (l.method == "status" || l.method == "sendStatus" || l.method == "writeHead") && len(l.args) > 0:
			stated = true
			last := links[len(links)-1].method
			w.status(f, l.args[0], l.at, l.method != "sendStatus" && !slices.Contains(senders, last))
		case l.method == "redirect":
			status := 302
			if len(l.args) == 2 {
				status, _ = w.r.a.eval(f.f, l.args[0], f.env, 0).number()
			}
			stated = true
			w.responses = append(w.responses, response{status: status, computed: status == 0, ref: w.r.a.line(f.f, l.at, f.symbol)})
		case slices.Contains(senders, l.method):
			if !stated {
				w.responses = append(w.responses, response{caught: len(f.caught) > 0, ref: w.r.a.line(f.f, l.at, f.symbol)})
			}
		}
	}
	for _, l := range links {
		for _, arg := range l.args {
			w.visit(f, arg)
		}
	}
	return true
}

func (w *walker) status(f frame, n node, at node, pending bool) {
	status, ok := w.r.a.eval(f.f, n, f.env, 0).number()
	if !ok {
		status, ok = statusConstant(n)
	}
	w.responses = append(w.responses, response{
		status: status, computed: !ok, pending: pending, caught: len(f.caught) > 0,
		ref: w.r.a.line(f.f, at, f.symbol),
	})
}

var logger = regexp.MustCompile(`(?i)(^|\.)(console|log|logger)\.\w+$`)

// logs reports a call that only writes a log: what it is given is not used.
func logs(function node) bool { return logger.MatchString(function.Text()) }
