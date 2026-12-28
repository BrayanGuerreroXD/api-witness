package runner

import (
	"errors"

	"github.com/BrayanGuerreroXD/api-witness/internal/config"
	"github.com/BrayanGuerreroXD/api-witness/internal/redact"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
)

// Variables returns the values of {{env.name}} for the names a scenario uses
// (RN-19). Only the map of the environment is read: a name it does not declare,
// or a reference with no value, is left out and so counts as missing.
func Variables(environment config.Environment, secrets SecretResolver, names []string) (map[string]string, error) {
	out := map[string]string{}
	for _, name := range names {
		value, declared := environment.Vars[name]
		if !declared {
			continue
		}
		if config.IsSecretReference(value) {
			if secrets == nil {
				return nil, errors.New("no secret resolver is available")
			}
			resolved, err := secrets.Resolve(value)
			if errors.Is(err, config.ErrSecretNotFound) {
				continue
			}
			if err != nil {
				return nil, err
			}
			value = resolved
		}
		out[name] = value
	}
	return out, nil
}

// maskVariables makes known the values the scenario takes from references, so
// that they are masked like any other secret.
func maskVariables(r *redact.Redactor, input Input) error {
	names := scenario.EnvNames(input.Scenario)
	values, err := Variables(input.Environment, input.Secrets, names)
	if err != nil {
		return err
	}
	for name, value := range values {
		if config.IsSecretReference(input.Environment.Vars[name]) {
			r.Add(value)
		}
	}
	return nil
}
