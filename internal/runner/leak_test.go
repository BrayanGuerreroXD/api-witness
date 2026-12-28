package runner

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

func envSecrets(lookup func(string) (string, bool)) config.Secrets {
	return config.Secrets{LookupEnv: lookup}
}

func forms(secret string) []string {
	quoted, _ := json.Marshal(secret)
	raw := []byte(secret)
	return []string{
		secret, url.QueryEscape(secret), url.PathEscape(secret), string(quoted[1 : len(quoted)-1]),
		base64.StdEncoding.EncodeToString(raw), base64.RawStdEncoding.EncodeToString(raw),
		base64.URLEncoding.EncodeToString(raw), base64.RawURLEncoding.EncodeToString(raw),
		hex.EncodeToString(raw),
	}
}

func TestAC_RN_3_NoCopyOfASecretIsStored(t *testing.T) {
	const (
		first  = "fake secret/+<&>=?token-0001"
		second = "fake-session-value-0002"
		third  = "fake-password-value-0003"
		fourth = "fake-cookie-value-0004"
	)
	// The API echoes everything it is sent, in several encodings.
	api := server(t, func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization") + r.Header.Get("X-Org-Key") + r.URL.Query().Get("k")
		value := strings.TrimPrefix(auth, "Bearer ")
		if basic, ok := strings.CutPrefix(value, "Basic "); ok {
			value = basic
		}
		w.Header().Set("X-Echo", url.QueryEscape(value))
		w.Header().Set("Set-Cookie", "sid="+fourth)
		body, _ := json.Marshal(map[string]any{
			"echo": value, "base64": base64.StdEncoding.EncodeToString([]byte(first)),
			"url": "/next?t=" + url.QueryEscape(value), "access_token": second,
			"again": second, "cookie_seen": "x", "note": fourth,
		})
		respond(w, 200, string(body))
	})
	keys := &config.MemoryKeyring{}
	if err := keys.Set("token", first); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	log.SetOutput(&logs)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	folder := t.TempDir()
	db, err := store.Open(context.Background(), filepath.Join(folder, "runs.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	history := NewHistory(db, config.History{})

	auths := []config.Auth{
		{Type: config.AuthBearer, Token: "keyring:token"},
		{Type: config.AuthBasic, Username: "user", Password: "keyring:token"},
		{Type: config.AuthAPIKey, Header: "X-Org-Key", Value: "keyring:token"},
		{Type: config.AuthAPIKey, Query: "k", Value: "keyring:token"},
	}
	var returned []byte
	for _, auth := range auths {
		in := input(t, api.URL, `[
			{"id":"login","operation":"POST /login","request":{"body":{"password":"`+third+`"}},
			 "extract":{"session":"body.access_token"},"assert":[{"body":"echo","equals":"no"},
			 {"body":"access_token","equals":"no"},{"header":"Set-Cookie","equals":"no"}]},
			{"id":"use","operation":"GET /things/{t}","always":true,
			 "request":{"path":{"t":"{{session}}"},"query":{"q":"{{session}}"},"headers":{"X-Note":"{{session}}"}}}]`)
		in.Environment.Auth, in.Secrets = auth, config.Secrets{Keyring: keys}
		got := run(t, Options{History: history, Annotator: fixedAnnotator{"Declared"}}, in)
		if got.Steps[0].State != StateAssertionFailed {
			t.Fatalf("%s: state = %s (%s)", auth.Type, got.Steps[0].State, got.Steps[0].Message)
		}
		data, err := json.Marshal(got)
		if err != nil {
			t.Fatal(err)
		}
		returned = append(returned, data...)
	}

	files, err := filepath.Glob(filepath.Join(folder, "*"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no database files: %v", err)
	}
	places := map[string][]byte{"result": returned, "log": logs.Bytes()}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		places[filepath.Base(file)] = data
	}
	values := []string{first, second, third, fourth, base64.StdEncoding.EncodeToString([]byte("user:" + first))}
	for place, data := range places {
		for _, value := range values {
			for _, form := range forms(value) {
				if bytes.Contains(data, []byte(form)) {
					t.Errorf("%s holds %q", place, form)
				}
			}
		}
	}
}
