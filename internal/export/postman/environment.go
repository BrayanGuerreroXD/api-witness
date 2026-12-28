package postman

import (
	"maps"
	"slices"
	"strings"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
)

// Names of the environment variables. The "aw." prefix keeps them apart from
// the variables a scenario extracts.
const (
	varBaseURL  = "aw.base_url"
	varToken    = "aw.token"
	varUsername = "aw.username"
	varPassword = "aw.password"
	varAPIKey   = "aw.api_key"
)

func secretField(key, variable string) AuthField {
	return AuthField{Key: key, Value: "{{" + variable + "}}", Type: "string"}
}

// authNames returns the header or query parameter that authentication sets.
func authNames(a config.Auth) (header, query string) {
	switch a.Type {
	case config.AuthBearer, config.AuthBasic:
		return "Authorization", ""
	case config.AuthAPIKey:
		return a.Header, a.Query
	}
	return "", ""
}

// auth returns the collection authentication of an environment, or nil.
func auth(a config.Auth) *Auth {
	switch a.Type {
	case config.AuthBearer:
		return &Auth{Type: "bearer", Bearer: []AuthField{secretField("token", varToken)}}
	case config.AuthBasic:
		return &Auth{Type: "basic", Basic: []AuthField{
			secretField("username", varUsername), secretField("password", varPassword),
		}}
	case config.AuthAPIKey:
		key, in := a.Header, "header"
		if a.Query != "" {
			key, in = a.Query, "query"
		}
		return &Auth{Type: "apikey", APIKey: []AuthField{
			{Key: "key", Value: key, Type: "string"},
			secretField("value", varAPIKey),
			{Key: "in", Value: in, Type: "string"},
		}}
	}
	return nil
}

// environment builds the environment file. Secrets are always empty (RN-14).
func (b *builder) environment(name string) Environment {
	e := b.in.Environment
	out := Environment{Name: name, Scope: "environment"}
	add := func(key, value, kind string) {
		out.Values = append(out.Values, Variable{Key: key, Value: value, Type: kind, Enabled: true})
	}
	add(varBaseURL, strings.TrimRight(e.BaseURL, "/"), "default")
	switch e.Auth.Type {
	case config.AuthBearer:
		add(varToken, "", "secret")
	case config.AuthBasic:
		username := e.Auth.Username
		if strings.HasPrefix(username, "env:") || strings.HasPrefix(username, "keyring:") {
			username = ""
		}
		add(varUsername, username, "default")
		add(varPassword, "", "secret")
	case config.AuthAPIKey:
		add(varAPIKey, "", "secret")
	}
	// Declared variables keep their literal values; references stay empty.
	names := slices.AppendSeq(b.env, maps.Keys(e.Vars))
	slices.Sort(names)
	for _, ref := range slices.Compact(names) {
		value, declared := e.Vars[ref]
		switch {
		case declared && !config.IsSecretReference(value):
			add("env."+ref, value, "default")
			continue
		case declared:
			add("env."+ref, "", "secret")
		default:
			add("env."+ref, "", "default")
		}
		b.note("", "environment variable", "set env."+ref+" in the Postman environment; its value is not exported")
	}
	return out
}
