package redact

import (
	"encoding/base64"
	"regexp"
	"strings"
	"unicode"
)

// tokenFormats are shapes that are secrets wherever they appear.
var tokenFormats = []*regexp.Regexp{
	regexp.MustCompile(`eyJ[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]{5,}\.[A-Za-z0-9_-]*`), // JWT
	regexp.MustCompile(`gh[pousr]_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`github_pat_[A-Za-z0-9_]{20,}`),
	regexp.MustCompile(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`),
	regexp.MustCompile(`xox[abprs]-[A-Za-z0-9-]{10,}`),
	regexp.MustCompile(`\b(?:sk|rk|pk)[-_](?:live|test|proj|ant)[-_][A-Za-z0-9_-]{10,}`),
	regexp.MustCompile(`\bsk-[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`AIza[A-Za-z0-9_-]{35}`),
	// A key cut before its end line is masked to the end of the text.
	regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$)`),
}

var (
	bearerToken = regexp.MustCompile(`(?i)\b(bearer\s+)([A-Za-z0-9._~+/=-]{8,})`)
	basicToken  = regexp.MustCompile(`(?i)\b(basic\s+)([A-Za-z0-9+/_-]{8,}={0,2})`)
	userInfo    = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)[^/\s"'?#@]+:[^/\s"'?#@]*@`)
)

func maskPatterns(s string) string {
	for _, format := range tokenFormats {
		s = format.ReplaceAllString(s, Mask)
	}
	s = userInfo.ReplaceAllString(s, "${1}"+Mask+"@")
	// The words "bearer" and "basic" also occur in prose.
	s = replaceToken(s, bearerToken, func(token string) bool {
		return strings.IndexFunc(token[1:], func(r rune) bool { return !unicode.IsLower(r) }) >= 0
	})
	return replaceToken(s, basicToken, func(token string) bool {
		decoded, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(token, "="))
		return err == nil && strings.ContainsRune(string(decoded), ':')
	})
}

func replaceToken(s string, pattern *regexp.Regexp, secret func(string) bool) string {
	return pattern.ReplaceAllStringFunc(s, func(match string) string {
		parts := pattern.FindStringSubmatch(match)
		if !secret(parts[2]) {
			return match
		}
		return parts[1] + Mask
	})
}
