package main

import (
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// answer is what an agent is asked to return.
type answer struct {
	Fields []struct {
		In    string   `json:"in"`
		Name  string   `json:"name"`
		Type  string   `json:"type"`
		Rules []string `json:"rules"`
	} `json:"request_fields"`
	Tests []struct {
		Name      string   `json:"name"`
		Condition string   `json:"condition"`
		Status    int      `json:"status"`
		Response  []string `json:"response_fields"`
	} `json:"tests"`
}

// parseAnswer finds the JSON object in the text of an agent, which may stand
// in a code block or after a sentence.
func parseAnswer(text string) (answer, error) {
	for at := strings.IndexByte(text, '{'); at >= 0; {
		var out answer
		if json.NewDecoder(strings.NewReader(text[at:])).Decode(&out) == nil && len(out.Tests) > 0 {
			return out, nil
		}
		next := strings.IndexByte(text[at+1:], '{')
		if next < 0 {
			break
		}
		at += 1 + next
	}
	return answer{}, errors.New("the answer holds no JSON of the asked shape")
}

// tally counts the claims of one category.
type tally struct{ Correct, Invented, Missed, Undecided int }

func (t tally) add(o tally) tally {
	return tally{t.Correct + o.Correct, t.Invented + o.Invented, t.Missed + o.Missed, t.Undecided + o.Undecided}
}

// score is how one answer compares with the truth.
type score struct {
	Fields, Statuses, Rules tally
	Invented                []string // what was claimed without support
	Missed                  []string
	Unscored                int // request fields outside the body
}

func (s score) total() tally { return s.Fields.add(s.Statuses).add(s.Rules) }

var (
	indexes = regexp.MustCompile(`\[[^\]]*\]`)
	limits  = regexp.MustCompile(`^(min_length|max_length|min|max)[\W_]*([0-9]+)\)?$`)
)

// The words an agent may use for one rule or type; the same in both arms.
var synonyms = map[string]string{
	"not_empty": "not_blank", "non_empty": "not_blank", "notblank": "not_blank", "notempty": "not_blank",
	"non_blank": "not_blank", "email_format": "email", "valid_email": "email", "uniqueness": "unique",
	"minlength": "min_length", "maxlength": "max_length", "str": "string", "int": "integer", "bool": "boolean",
	"list": "array",
}

func word(text string) string {
	w := strings.ReplaceAll(strings.ReplaceAll(strings.ToLower(strings.TrimSpace(text)), " ", "_"), "-", "_")
	if to, ok := synonyms[w]; ok {
		return to
	}
	if m := limits.FindStringSubmatch(w); m != nil {
		return word(m[1]) + "=" + m[2]
	}
	return w
}

// fieldName normalises a dotted path.
func fieldName(name string) string {
	name = indexes.ReplaceAllString(strings.TrimSpace(name), "")
	name = strings.TrimPrefix(strings.TrimPrefix(name, "$"), ".")
	name = strings.TrimPrefix(name, "response.")
	return strings.TrimPrefix(name, "body.")
}

// under reports whether a name is one of the undecided ones or below one.
func under(name string, prefixes []prefix) bool {
	return slices.ContainsFunc(prefixes, func(p prefix) bool {
		if below, ok := strings.CutSuffix(p.Prefix, "."); ok {
			return strings.HasPrefix(name, below+".")
		}
		return name == p.Prefix || strings.HasPrefix(name, p.Prefix+".")
	})
}

// names scores a set of field names against the known ones.
func names(claimed, known []string, undecided []prefix, label string, s *score) {
	for _, name := range claimed {
		switch {
		case slices.Contains(known, name):
			s.Fields.Correct++
		case slices.ContainsFunc(known, func(k string) bool { return strings.HasPrefix(k, name+".") }):
			// The object that holds known fields: neither a claim nor an error.
		case under(name, undecided):
			s.Fields.Undecided++
		default:
			s.Fields.Invented++
			s.Invented = append(s.Invented, label+" "+name)
		}
	}
	for _, name := range known {
		if !slices.Contains(claimed, name) {
			s.Fields.Missed++
			s.Missed = append(s.Missed, label+" "+name)
		}
	}
}

func sorted(set map[string]bool) []string {
	var out []string
	for k := range set {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func compareAnswer(t truth, a answer) score {
	var s score
	request, response := map[string]bool{}, map[string]bool{}
	rules := map[string]map[string]bool{} // field to the claimed rules, types as "type=x"
	for _, f := range a.Fields {
		if in := word(f.In); in != "" && in != "body" {
			s.Unscored++
			continue
		}
		name := fieldName(f.Name)
		if name == "" {
			continue
		}
		request[name] = true
		if rules[name] == nil {
			rules[name] = map[string]bool{}
		}
		if f.Type != "" {
			rules[name]["type="+word(f.Type)] = true
		}
		for _, r := range f.Rules {
			if w := word(r); w != "" && w != "optional" && w != "string" {
				rules[name][w] = true
			}
		}
	}
	for _, test := range a.Tests {
		for _, f := range test.Response {
			if name := fieldName(f); name != "" {
				response[name] = true
			}
		}
	}
	var knownRequest, knownResponse []string
	for _, f := range t.Request {
		knownRequest = append(knownRequest, f.Name)
	}
	for _, f := range t.Response {
		knownResponse = append(knownResponse, f.Name)
	}
	names(sorted(request), knownRequest, t.Undecided.Request, "request field", &s)
	names(sorted(response), knownResponse, t.Undecided.Response, "response field", &s)
	compareRules(t, rules, &s)
	compareStatuses(t, a, &s)
	return s
}

// compareRules scores types and rules of known fields. The rules of a field
// that does not exist are not counted again: the field already is.
func compareRules(t truth, claimed map[string]map[string]bool, s *score) {
	known := map[string]bool{}
	for _, f := range t.Request {
		want := append([]string{"type=" + f.Type}, f.Rules...)
		known[f.Name] = true
		for _, rule := range sorted(claimed[f.Name]) {
			label := f.Name + ":" + rule
			switch {
			case slices.Contains(want, rule):
				s.Rules.Correct++
			case slices.ContainsFunc(t.Undecided.Rules, func(i item) bool { return i.Item == "body:"+label }):
				s.Rules.Undecided++
			default:
				s.Rules.Invented++
				s.Invented = append(s.Invented, "rule "+label)
			}
		}
		for _, rule := range want {
			if !claimed[f.Name][rule] {
				s.Rules.Missed++
				s.Missed = append(s.Missed, "rule "+f.Name+":"+rule)
			}
		}
	}
	for name, rules := range claimed {
		if !known[name] && under(name, t.Undecided.Request) {
			s.Rules.Undecided += len(rules)
		}
	}
}

// compareStatuses scores the pairs of status and condition. A truth entry is
// found by any pair with its status and one of its conditions.
func compareStatuses(t truth, a answer, s *score) {
	pairs := map[string]bool{}
	found := map[int]bool{}
	for _, test := range a.Tests {
		condition := word(test.Condition)
		key := strconv.Itoa(test.Status) + " " + condition
		if pairs[key] {
			continue
		}
		pairs[key] = true
		matched, listed := false, false
		for i, want := range t.Statuses {
			listed = listed || want.Status == test.Status
			if want.Status == test.Status && slices.Contains(want.Conditions, condition) {
				matched, found[i] = true, true
			}
		}
		undecided := !listed && slices.ContainsFunc(t.Undecided.Statuses, func(u struct {
			Status int    `json:"status"`
			Why    string `json:"why"`
		}) bool {
			return u.Status == test.Status
		})
		switch {
		case matched:
		case undecided:
			s.Statuses.Undecided++
		default:
			s.Statuses.Invented++
			s.Invented = append(s.Invented, "status "+key)
		}
	}
	for i, want := range t.Statuses {
		if found[i] {
			s.Statuses.Correct++
			continue
		}
		s.Statuses.Missed++
		s.Missed = append(s.Missed, "status "+strconv.Itoa(want.Status)+" "+strings.Join(want.Conditions, "|"))
	}
	slices.Sort(s.Invented)
}
