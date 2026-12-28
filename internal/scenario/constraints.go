package scenario

import (
	"encoding/json"
	"math/big"
	"net/mail"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// breaks says how a value breaks a constraint, or returns "". A rule that is
// not understood is not checked. Only not_null and its relatives reject null.
func breaks(value any, c knowledge.Value) string {
	switch c.Rule {
	case "required", "not_null":
		if value == nil {
			return "the value must not be null"
		}
		return ""
	case "not_blank":
		if s, ok := value.(string); value == nil || ok && strings.TrimSpace(s) == "" {
			return "the value must not be blank"
		}
		return ""
	case "not_empty":
		if n, ok := length(value); value == nil || ok && n == 0 {
			return "the value must not be empty"
		}
		return ""
	}
	if value == nil {
		return ""
	}
	switch c.Rule {
	case "enum":
		text := valueText(value)
		if len(c.Enum) > 0 && !slices.Contains(c.Enum, text) {
			return "the value is not one of " + strings.Join(c.Enum, ", ")
		}
	case "email":
		s, ok := value.(string)
		if ok {
			if _, err := mail.ParseAddress(s); err != nil {
				return "the value is not an email address"
			}
		}
	case "pattern":
		// Patterns written for another language that Go cannot read are skipped.
		expression := argument(c, "regexp", "pattern", "regex", "value")
		re, err := regexp.Compile(`^(?:` + expression + `)$`)
		if s, ok := value.(string); ok && expression != "" && err == nil && !re.MatchString(s) {
			return "the value does not match " + expression
		}
	case "size", "length", "min_length", "max_length":
		n, ok := length(value)
		if !ok {
			return ""
		}
		low, high := argument(c, "min", "min_length"), argument(c, "max", "max_length")
		if c.Rule == "min_length" {
			low = argument(c, "min", "value", "min_length")
		}
		if c.Rule == "max_length" {
			high = argument(c, "max", "value", "max_length")
		}
		return outside(json.Number(valueText(n)), low, high, "the length")
	case "min", "decimal_min":
		if n, ok := numberValue(value); ok {
			return outside(n, argument(c, "value", "min"), "", "the value")
		}
	case "max", "decimal_max":
		if n, ok := numberValue(value); ok {
			return outside(n, "", argument(c, "value", "max"), "the value")
		}
	case "positive", "positive_or_zero", "negative", "negative_or_zero":
		if n, ok := numberValue(value); ok {
			return wrongSign(n, c.Rule)
		}
	}
	return ""
}

func length(value any) (int, bool) {
	switch v := value.(type) {
	case string:
		return utf8.RuneCountInString(v), true
	case []any:
		return len(v), true
	case map[string]any:
		return len(v), true
	}
	return 0, false
}

func argument(c knowledge.Value, names ...string) string {
	for _, name := range names {
		if v, ok := c.Args[name]; ok {
			return v
		}
	}
	return ""
}

// outside compares a number with limits that may be empty.
func outside(n json.Number, low, high, what string) string {
	value, ok := rat(n)
	if !ok {
		return ""
	}
	if limit, ok := rat(json.Number(low)); low != "" && ok && value.Cmp(limit) < 0 {
		return what + " is below " + low
	}
	if limit, ok := rat(json.Number(high)); high != "" && ok && value.Cmp(limit) > 0 {
		return what + " is above " + high
	}
	return ""
}

func wrongSign(n json.Number, rule string) string {
	value, ok := rat(n)
	if !ok {
		return ""
	}
	sign := value.Cmp(new(big.Rat))
	valid := map[string]bool{
		"positive": sign > 0, "positive_or_zero": sign >= 0,
		"negative": sign < 0, "negative_or_zero": sign <= 0,
	}
	if !valid[rule] {
		return "the value must be " + strings.ReplaceAll(rule, "_", " ")
	}
	return ""
}
