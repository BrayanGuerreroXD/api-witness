// Package testapi is an in-process stand-in for the users-mvc fixture, used by
// tests that need a running API. It is never shipped.
package testapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// basePath is the context path and class prefix of the fixture controller.
const basePath = "/api/users"

// HugeBodySize is the minimum size of a response body when HugeBody is set. It
// is above the default response limit of the runner.
const HugeBodySize = 6 << 20

// Options changes how the API behaves. The zero value behaves like the Spring
// fixture, without authentication.
type Options struct {
	Token                 string        // when set, requests need this bearer token
	WrongValidationStatus bool          // answer 422 instead of 400 on validation failures
	InvalidInputStatus    int           // the status of a validation failure; 0 means 400
	Slow                  time.Duration // delay before every answer
	RedirectTo            string        // redirect every request to this URL
	HugeBody              bool          // pad response bodies beyond HugeBodySize
	InvalidJSON           bool          // cut response bodies so they do not parse
}

type user struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type page struct {
	Items []user `json:"items"`
	Page  int    `json:"page"`
	Total int    `json:"total"`
}

type api struct {
	options Options

	mu     sync.Mutex
	users  []user // in order of id
	lastID int64
}

// New returns a handler with its own empty set of users.
func New(options Options) http.Handler {
	a := &api{options: options}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+basePath, a.list)
	mux.HandleFunc("POST "+basePath, a.create)
	mux.HandleFunc("GET "+basePath+"/{id}", a.get)
	mux.HandleFunc("PUT "+basePath+"/{id}", a.update)
	mux.HandleFunc("DELETE "+basePath+"/{id}", a.delete)
	return a.guard(mux)
}

// guard applies the switches and authentication that come before routing.
func (a *api) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if a.options.Slow > 0 {
			select {
			case <-time.After(a.options.Slow):
			case <-r.Context().Done():
				return
			}
		}
		if a.options.RedirectTo != "" {
			http.Redirect(w, r, a.options.RedirectTo, http.StatusTemporaryRedirect)
			return
		}
		if a.options.Token != "" && r.Header.Get("Authorization") != "Bearer "+a.options.Token {
			a.fail(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (a *api) list(w http.ResponseWriter, r *http.Request) {
	number, okNumber := queryInt(r, "page", 0)
	size, okSize := queryInt(r, "size", 20)
	if !okNumber || !okSize {
		a.fail(w, http.StatusBadRequest, "page and size must be integers")
		return
	}

	a.mu.Lock()
	all := slices.Clone(a.users)
	a.mu.Unlock()

	number, size = max(number, 0), max(size, 0)
	start := len(all)
	if size > 0 && number <= len(all)/size {
		start = min(number*size, len(all))
	}
	items := all[start:min(start+min(size, len(all)), len(all))]
	a.write(w, http.StatusOK, page{Items: append([]user{}, items...), Page: number, Total: len(all)})
}

func (a *api) create(w http.ResponseWriter, r *http.Request) {
	input, ok := a.read(w, r, true)
	if !ok {
		return
	}

	a.mu.Lock()
	taken := a.emailTaken(input.Email, 0)
	if !taken {
		a.lastID++
		input.ID = a.lastID
		a.users = append(a.users, input)
	}
	a.mu.Unlock()

	if taken {
		a.fail(w, http.StatusConflict, "email already registered")
		return
	}
	a.write(w, http.StatusCreated, input)
}

func (a *api) get(w http.ResponseWriter, r *http.Request) {
	id, ok := a.pathID(w, r)
	if !ok {
		return
	}

	a.mu.Lock()
	i := a.index(id)
	var found user
	if i >= 0 {
		found = a.users[i]
	}
	a.mu.Unlock()

	if i < 0 {
		a.fail(w, http.StatusNotFound, "user not found")
		return
	}
	a.write(w, http.StatusOK, found)
}

func (a *api) update(w http.ResponseWriter, r *http.Request) {
	id, ok := a.pathID(w, r)
	if !ok {
		return
	}
	input, ok := a.read(w, r, false)
	if !ok {
		return
	}
	input.ID = id

	a.mu.Lock()
	status := http.StatusOK
	switch i := a.index(id); {
	case i < 0:
		status = http.StatusNotFound
	case a.emailTaken(input.Email, id):
		status = http.StatusConflict
	default:
		a.users[i] = input
	}
	a.mu.Unlock()

	if status != http.StatusOK {
		a.fail(w, status, strings.ToLower(http.StatusText(status)))
		return
	}
	a.write(w, status, input)
}

func (a *api) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := a.pathID(w, r)
	if !ok {
		return
	}

	a.mu.Lock()
	i := a.index(id)
	if i >= 0 {
		a.users = slices.Delete(a.users, i, i+1)
	}
	a.mu.Unlock()

	if i < 0 {
		a.fail(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// index returns the position of a user, or -1. The caller holds the lock.
func (a *api) index(id int64) int {
	return slices.IndexFunc(a.users, func(u user) bool { return u.ID == id })
}

// emailTaken reports whether a user other than except has the email. The caller
// holds the lock.
func (a *api) emailTaken(email string, except int64) bool {
	return slices.ContainsFunc(a.users, func(u user) bool {
		return u.ID != except && strings.EqualFold(u.Email, email)
	})
}

func (a *api) pathID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		a.fail(w, http.StatusBadRequest, "id must be an integer")
		return 0, false
	}
	return id, true
}

func queryInt(r *http.Request, name string, fallback int) (int, bool) {
	text := r.URL.Query().Get(name)
	if text == "" {
		return fallback, true
	}
	value, err := strconv.Atoi(text)
	return value, err == nil
}

func (a *api) fail(w http.ResponseWriter, status int, message string) {
	a.write(w, status, map[string]any{"status": status, "error": message})
}

// write sends a JSON body, spoiled by HugeBody or InvalidJSON when set.
func (a *api) write(w http.ResponseWriter, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		http.Error(w, "encode response", http.StatusInternalServerError)
		return
	}
	if a.options.HugeBody {
		// Every body is an object, so a padding member can lead it.
		padded := []byte(`{"padding":"` + strings.Repeat("x", HugeBodySize) + `",`)
		body = append(padded, body[1:]...)
	}
	if a.options.InvalidJSON {
		body = body[:len(body)-1]
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body) // the client has gone; nothing to do
}
