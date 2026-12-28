package runner

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
)

// prepare checks the environment and resolves its secrets before anything is
// sent.
func (r *Runner) prepare(input Input) (*execution, error) {
	if input.Resolver == nil {
		return nil, errors.New("run: a variable resolver is needed")
	}
	if err := input.Environment.Validate(); err != nil {
		return nil, fmt.Errorf("environment %q: %w", input.EnvironmentName, err)
	}
	base, err := url.Parse(input.Environment.BaseURL)
	if err != nil {
		return nil, fmt.Errorf("environment %q: base_url cannot be read", input.EnvironmentName)
	}
	e := &execution{runner: r, input: input, base: base, redactor: redact.New()}
	if err := e.authenticate(); err != nil {
		return nil, fmt.Errorf("environment %q: %w", input.EnvironmentName, err)
	}
	if err := maskVariables(e.redactor, input); err != nil {
		return nil, fmt.Errorf("environment %q: vars: %w", input.EnvironmentName, err)
	}
	e.sender = sender{
		policy: Policy{
			AllowNonLoopback: input.Environment.AllowNonLoopback,
			Lookup:           r.options.Lookup,
			Dial:             r.options.Dial,
		},
		followRedirects: input.Environment.FollowRedirects,
		maxBody:         r.options.MaxBody,
		redactor:        e.redactor,
	}
	return e, nil
}

func (e *execution) authenticate() error {
	auth := e.input.Environment.Auth
	if auth.Type == "" || auth.Type == config.AuthNone {
		return nil
	}
	if e.input.Secrets == nil {
		return errors.New("no secret resolver is available")
	}
	reference := map[string]string{
		config.AuthBearer: auth.Token, config.AuthBasic: auth.Password, config.AuthAPIKey: auth.Value,
	}[auth.Type]
	secret, err := e.input.Secrets.Resolve(reference)
	if err != nil {
		return fmt.Errorf("auth: %w", err)
	}
	e.redactor.Add(secret)

	switch auth.Type {
	case config.AuthBearer:
		e.auth = credentials{header: "Authorization", headerValue: "Bearer " + secret}
	case config.AuthBasic:
		pair := base64.StdEncoding.EncodeToString([]byte(auth.Username + ":" + secret))
		e.redactor.Add(pair)
		e.auth = credentials{header: "Authorization", headerValue: "Basic " + pair}
	case config.AuthAPIKey:
		e.redactor.AddName(auth.Header)
		e.redactor.AddName(auth.Query)
		e.auth = credentials{header: auth.Header, query: auth.Query}
		if auth.Header != "" {
			e.auth.headerValue = secret
		} else {
			e.auth.queryValue = secret
		}
	}
	return nil
}
