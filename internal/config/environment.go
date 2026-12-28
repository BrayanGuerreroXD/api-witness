package config

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"slices"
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

var secretReference = regexp.MustCompile(`^(env:[A-Za-z_][A-Za-z0-9_]*|keyring:[^\s[:cntrl:]]+)$`)

// Validate checks the address and the authentication settings. Its messages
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
