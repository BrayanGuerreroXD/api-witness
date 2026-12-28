package config

import (
	"errors"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
)

// Authentication types of an environment.
const (
	AuthNone   = "none"
	AuthBearer = "bearer"
	AuthBasic  = "basic"
	AuthAPIKey = "api_key"
)

// Environment is an API target that scenarios can run against.
type Environment struct {
	BaseURL          string `yaml:"base_url"`
	Auth             Auth   `yaml:"auth,omitempty"`
	AllowNonLoopback bool   `yaml:"allow_non_loopback,omitempty"`
	AllowUnattended  bool   `yaml:"allow_unattended,omitempty"`
	FollowRedirects  bool   `yaml:"follow_redirects,omitempty"`
	// Vars holds the values of {{env.name}}: literals, or secret references
	// that the user declares here. A scenario can reach nothing else.
	Vars map[string]string `yaml:"vars,omitempty"`
}

// Auth says how requests authenticate. Token, Password and Value hold secret
// references, never secrets.
type Auth struct {
	Type     string `yaml:"type,omitempty"`
	Token    string `yaml:"token,omitempty"`
	Username string `yaml:"username,omitempty"`
	Password string `yaml:"password,omitempty"`
	Header   string `yaml:"header,omitempty"`
	Query    string `yaml:"query,omitempty"`
	Value    string `yaml:"value,omitempty"`
}

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var secretReference = regexp.MustCompile(`^(env:[A-Za-z_][A-Za-z0-9_]*|keyring:[^\s[:cntrl:]]+)$`)

// Validate checks the address, the authentication settings and the variables. Its messages
// never repeat a configured value.
func (e Environment) Validate() error {
	// The parse error would repeat the address, which may hold a password.
	address, err := url.Parse(e.BaseURL)
	if err != nil || (address.Scheme != "http" && address.Scheme != "https") || address.Host == "" {
		return errors.New("base_url must be an http or https address with a host")
	}
	if address.User != nil {
		return errors.New("base_url must not contain credentials; use auth instead")
	}
	if err := e.Auth.validate(); err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	if err := validateVars(e.Vars); err != nil {
		return fmt.Errorf("vars: %w", err)
	}
	return nil
}

// IsSecretReference reports whether a configured value is env:NAME or
// keyring:name.
func IsSecretReference(value string) bool { return secretReference.MatchString(value) }

// validateVars refuses literal secrets. It never repeats a value.
func validateVars(vars map[string]string) error {
	r := redact.New()
	for _, name := range slices.Sorted(maps.Keys(vars)) {
		value := vars[name]
		switch {
		case !variableName.MatchString(name):
			return errors.New("a name must be letters, digits and underscores, and not start with a digit")
		case IsSecretReference(value):
		case strings.HasPrefix(value, "env:") || strings.HasPrefix(value, "keyring:"):
			return fmt.Errorf("%s is not a valid reference; use env:NAME or keyring:name", name)
		case r.Sensitive(name) || r.String(value) != value:
			return fmt.Errorf("%s must be a reference such as env:NAME or keyring:name, not a literal secret", name)
		}
	}
	return nil
}

func (a Auth) validate() error {
	secrets := []struct{ name, value string }{
		{"token", a.Token}, {"password", a.Password}, {"value", a.Value},
	}
	for _, s := range secrets {
		if s.value != "" && !secretReference.MatchString(s.value) {
			return fmt.Errorf("%s must be a reference such as env:NAME or keyring:name, not a literal secret", s.name)
		}
	}

	var required, allowed []string
	switch a.Type {
	case "", AuthNone:
	case AuthBearer:
		required = []string{"token"}
	case AuthBasic:
		required = []string{"username", "password"}
	case AuthAPIKey:
		required, allowed = []string{"value"}, []string{"header", "query"}
		if (a.Header == "") == (a.Query == "") {
			return errors.New("api_key needs exactly one of header or query")
		}
	default:
		return errors.New("type must be none, bearer, basic or api_key")
	}

	fields := []struct{ name, value string }{
		{"token", a.Token}, {"username", a.Username}, {"password", a.Password},
		{"header", a.Header}, {"query", a.Query}, {"value", a.Value},
	}
	for _, f := range fields {
		switch needed := slices.Contains(required, f.name); {
		case needed && f.value == "":
			return fmt.Errorf("%s is required for type %s", f.name, a.Type)
		case !needed && f.value != "" && !slices.Contains(allowed, f.name):
			return fmt.Errorf("%s does not apply to this auth type", f.name)
		}
	}
	return nil
}
