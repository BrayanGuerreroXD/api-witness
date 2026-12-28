package testapi

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf16"
)

// maxRequestSize bounds request bodies.
const maxRequestSize = 1 << 20

type address struct {
	Street *string `json:"street"`
	City   *string `json:"city"`
}

type userInput struct {
	Name    *string  `json:"name"`
	Email   *string  `json:"email"`
	Role    *string  `json:"role"`
	Address *address `json:"address"`
}

// read decodes and validates a request body. As in the fixture, only creation
// takes an address. An unreadable body is always 400; a body that breaks a
// constraint follows WrongValidationStatus.
func (a *api) read(w http.ResponseWriter, r *http.Request, creating bool) (user, bool) {
	var in userInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxRequestSize)).Decode(&in); err != nil {
		a.fail(w, http.StatusBadRequest, "body is not readable")
		return user{}, false
	}
	if in.Role != nil && *in.Role != "ADMIN" && *in.Role != "MEMBER" {
		a.fail(w, http.StatusBadRequest, "body is not readable")
		return user{}, false
	}

	valid := validName(in.Name) && validEmail(in.Email) && in.Role != nil
	if creating && in.Address != nil {
		valid = valid && notBlank(in.Address.Street) && notBlank(in.Address.City) && length(*in.Address.City) <= 60
	}
	if !valid {
		status := http.StatusBadRequest
		if a.options.InvalidInputStatus != 0 {
			status = a.options.InvalidInputStatus
		}
		if a.options.WrongValidationStatus {
			status = http.StatusUnprocessableEntity
		}
		a.fail(w, status, "validation failed")
		return user{}, false
	}
	return user{Name: *in.Name, Email: *in.Email, Role: *in.Role}, true
}

func notBlank(s *string) bool { return s != nil && strings.TrimSpace(*s) != "" }

// length counts as Java does, in UTF-16 code units.
func length(s string) int { return len(utf16.Encode([]rune(s))) }

func validName(s *string) bool {
	return notBlank(s) && length(*s) >= 2 && length(*s) <= 100
}

func validEmail(s *string) bool {
	if !notBlank(s) {
		return false
	}
	parsed, err := mail.ParseAddress(*s)
	return err == nil && parsed.Address == *s
}
