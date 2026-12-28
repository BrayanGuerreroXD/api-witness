package redact

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
)

type sample struct {
	Name     string   `json:"name"`
	Parts    []string `json:"parts"`
	Template string   `json:"template"`
	Miss     bool     `json:"miss"`
}

func TestAC_SE_3_CorpusIsMasked(t *testing.T) {
	data, err := os.ReadFile("testdata/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var samples []sample
	if err := json.Unmarshal(data, &samples); err != nil {
		t.Fatal(err)
	}
	for _, s := range samples {
		t.Run(s.Name, func(t *testing.T) {
			secret := strings.Join(s.Parts, "")
			got := New().Body(fmt.Sprintf(s.Template, escapeFor(s.Template, secret)))
			leaked := strings.Contains(got, s.Parts[len(s.Parts)-1]) || strings.Contains(got, secret)
			if leaked != s.Miss {
				t.Fatalf("leaked = %v, want %v: %s", leaked, s.Miss, got)
			}
		})
	}
}

// escapeFor keeps a sample with line breaks valid inside a JSON template.
func escapeFor(template, secret string) string {
	if !strings.HasPrefix(template, "{") {
		return secret
	}
	quoted, _ := json.Marshal(secret)
	return string(quoted[1 : len(quoted)-1])
}

func TestKnownSecretEncodings(t *testing.T) {
	value := "fake s3cr&t/<+>\"\\é-value"
	quoted, _ := json.Marshal(value)
	var plain bytes.Buffer
	encoder := json.NewEncoder(&plain)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		t.Fatal(err)
	}
	forms := map[string]string{
		"raw":        value,
		"query":      url.QueryEscape(value),
		"path":       url.PathEscape(value),
		"base64":     base64.StdEncoding.EncodeToString([]byte(value)),
		"base64 url": base64.RawURLEncoding.EncodeToString([]byte(value)),
		"hex":        hex.EncodeToString([]byte(value)),
		"json":       string(quoted[1 : len(quoted)-1]),
		"json plain": strings.Trim(strings.TrimSpace(plain.String()), `"`),
	}
	r := New(value)
	for name, form := range forms {
		t.Run(name, func(t *testing.T) {
			if got := r.String("<" + form + ">"); got != "<"+Mask+">" {
				t.Fatalf("got %q", got)
			}
		})
	}
}

func TestRedactorMasks(t *testing.T) {
	r := New("abcdefgh", "efghijkl", "12345678")
	r.AddName("X-Org-Thing")
	tests := []struct{ name, got, want string }{
		{"overlapping secrets", r.String("<abcdefghijkl>"), "<" + Mask + ">"},
		{"authorization", r.Header("Authorization", "x"), Mask},
		{"cookie", r.Header("Set-Cookie", "a=b"), Mask},
		{"configured name", r.Header("x-org-thing", "x"), Mask},
		{"harmless header", r.Header("Accept", "text/plain"), "text/plain"},
		{"location", r.Header("Location", "/a?access_token=zz&p=1"), "/a?access_token=" + Mask + "&p=1"},
		{"number in json", r.Body(`{"n":12345678}`), `{"n":"` + Mask + `"}`},
		{"escaped in json", r.Body(`{"n":"\u0061bcdefgh"}`), `{"n":"` + Mask + `"}`},
		{"large number kept", r.Body(`{"n":9007199254740993}`), `{"n":9007199254740993}`},
		{"sensitive boolean kept", r.Body(`{"has_password":true}`), `{"has_password":true}`},
		{"cut secret", r.Cut("body abcde"), "body " + Mask},
		{"prose", r.String("Bearer authentication is required"), "Bearer authentication is required"},
		{"empty secret", New("").String("text"), "text"},
		{"secret inside the mask", New("mask").String("a mask"), "a " + Mask},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %q, want %q", tt.got, tt.want)
			}
		})
	}
}

func TestLearnedValuesAreMaskedElsewhere(t *testing.T) {
	r := New()
	r.LearnBody(`{"data":{"access_token":"opaque-fake-0001","token_type":"bearer","max_tokens":"100"}}`)
	r.LearnBody("password=fake-form-0002&n=1")
	got := r.String("opaque-fake-0001 fake-form-0002 bearer 100")
	if want := Mask + " " + Mask + " bearer 100"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
