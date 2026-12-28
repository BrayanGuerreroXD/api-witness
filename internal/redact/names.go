package redact

import (
	"slices"
	"strings"
)

// sensitiveParts mark a name as sensitive when it contains one of them.
var sensitiveParts = []string{
	"password", "passwd", "passphrase", "secret", "token", "apikey", "accesskey", "privatekey",
	"authorization", "authentication", "cookie", "credential", "sessionid", "sessionkey", "signature",
}

// sensitiveWords mark a name as sensitive only when they are the whole name.
var sensitiveWords = []string{"pwd", "pass", "pin", "otp", "cvv", "cvc", "ssn", "session", "sid", "auth", "jwt"}

func normalise(name string) string {
	return strings.NewReplacer("-", "", "_", "", ".", "", " ", "").Replace(strings.ToLower(name))
}

// Sensitive reports whether a header, field or parameter of this name carries
// a credential or another value that must not be kept.
func (r *Redactor) Sensitive(name string) bool {
	n := normalise(name)
	if r.names[n] || slices.Contains(sensitiveWords, n) {
		return true
	}
	return slices.ContainsFunc(sensitiveParts, func(part string) bool { return strings.Contains(n, part) })
}
