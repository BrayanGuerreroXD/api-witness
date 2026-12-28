package redact

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf16"
)

var percentEscape = regexp.MustCompile(`%[0-9A-F]{2}`)

// encodings returns the ways a secret is likely to be written: as it is,
// URL-encoded, base64, hexadecimal and JSON-escaped.
func encodings(secret string) []string {
	raw := []byte(secret)
	forms := []string{secret, hex.EncodeToString(raw), strings.ToUpper(hex.EncodeToString(raw))}
	for _, encoding := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding,
	} {
		forms = append(forms, encoding.EncodeToString(raw))
	}

	var every strings.Builder
	for _, b := range raw {
		fmt.Fprintf(&every, "%%%02X", b)
	}
	query := url.QueryEscape(secret)
	for _, escaped := range []string{
		query, strings.ReplaceAll(query, "+", "%20"), url.PathEscape(secret), every.String(),
	} {
		lower := percentEscape.ReplaceAllStringFunc(escaped, strings.ToLower)
		forms = append(forms, escaped, lower)
	}

	for _, html := range []bool{true, false} {
		var buf bytes.Buffer
		encoder := json.NewEncoder(&buf)
		encoder.SetEscapeHTML(html)
		if err := encoder.Encode(secret); err != nil {
			continue
		}
		quoted := strings.TrimSuffix(buf.String(), "\n")
		inner := quoted[1 : len(quoted)-1]
		slashed := strings.ReplaceAll(inner, "/", `\/`)
		forms = append(forms, inner, slashed, ascii(inner))
	}
	return forms
}

// ascii writes every non-ASCII character as a \u escape, as some encoders do.
func ascii(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch {
		case r < 0x80:
			out.WriteRune(r)
		case r <= 0xffff:
			fmt.Fprintf(&out, `\u%04x`, r)
		default:
			high, low := utf16.EncodeRune(r)
			fmt.Fprintf(&out, `\u%04x\u%04x`, high, low)
		}
	}
	return out.String()
}
