package cli

import (
	"context"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/brayanguerrero/apiwitness/internal/app"
	"github.com/spf13/cobra"
)

func (s *session) envAddCommand() *cobra.Command {
	var environment app.EnvironmentView
	var setSecret bool
	var vars []string
	cmd := &cobra.Command{
		Use:   "add <name> --url <address>",
		Short: "Add or replace an environment",
		Long: "Add or replace an environment. --token, --password and --value take a reference,\n" +
			"env:NAME or keyring:name, never a secret. --set-secret asks for the secret of each\n" +
			"keyring reference, or reads one line per reference from standard input.",
		Example: "  apiwitness env add local --url http://localhost:8080\n" +
			"  apiwitness env add ci --url http://localhost:8080 --token env:API_TOKEN --allow-unattended\n" +
			"  apiwitness env add staging --url https://staging.example.com --allow-non-loopback " +
			"--token keyring:staging --set-secret\n" +
			"  apiwitness env add local --url http://localhost:8080 --var tenant=acme --var key=env:API_KEY",
		Args: cobra.ExactArgs(1),
		RunE: s.body(func(ctx context.Context, args []string) error {
			environment.Name = args[0]
			auth := &environment.Auth
			if auth.Type == "" {
				auth.Type = inferAuth(*auth)
			}
			keyrings, err := keyringNames(*auth)
			if err != nil {
				return err
			}
			if environment.Vars, err = parseVars(vars); err != nil {
				return err
			}
			keyrings = append(keyrings, varKeyrings(environment.Vars)...)
			if environment.BaseURL == "" {
				return invalid("--url is required", "apiwitness env add local --url http://localhost:8080")
			}
			if setSecret && len(keyrings) == 0 {
				return invalid("--set-secret needs a keyring:name reference", "for example --token keyring:api")
			}
			service, project, err := s.resolve(ctx)
			if err != nil {
				return err
			}
			var secrets []app.SetSecretRequest
			if setSecret {
				for _, name := range keyrings {
					value, err := s.readSecret("Secret for keyring:" + clean(name) + ": ")
					if err != nil {
						return err
					}
					if value == "" {
						return invalid("the secret is empty", "type it or pipe it to standard input")
					}
					secrets = append(secrets, app.SetSecretRequest{Name: name, Value: value})
				}
			}
			saved, err := service.SaveEnvironment(ctx, app.SaveEnvironmentRequest{
				ProjectID: project.ID, Environment: environment,
			})
			if err != nil {
				return withoutSecrets(err, secrets)
			}
			for _, secret := range secrets {
				if err := service.SetSecret(ctx, secret); err != nil {
					return withoutSecrets(err, secrets)
				}
			}
			return s.result(saved, func(w io.Writer) { printEnvironments(w, []app.EnvironmentView{saved}) })
		}),
	}
	flags := cmd.Flags()
	flags.StringVar(&environment.BaseURL, "url", "", "base address of the API (required)")
	flags.StringVar(&environment.Auth.Type, "auth", "", "none, bearer, basic or api_key (default: from the other flags)")
	flags.StringVar(&environment.Auth.Token, "token", "", "bearer token reference")
	flags.StringVar(&environment.Auth.Username, "username", "", "basic user name")
	flags.StringVar(&environment.Auth.Password, "password", "", "basic password reference")
	flags.StringVar(&environment.Auth.Header, "header", "", "api_key header name")
	flags.StringVar(&environment.Auth.Query, "query", "", "api_key query parameter name")
	flags.StringVar(&environment.Auth.Value, "value", "", "api_key value reference")
	flags.BoolVar(&environment.AllowNonLoopback, "allow-non-loopback", false, "allow addresses outside this machine")
	flags.BoolVar(&environment.AllowUnattended, "allow-unattended", false, "allow run --yes")
	flags.BoolVar(&environment.FollowRedirects, "follow-redirects", false, "follow redirects")
	flags.StringArrayVar(&vars, "var", nil, "name=value for {{env.name}}; a value may be env:NAME or keyring:name (repeatable)")
	flags.BoolVar(&setSecret, "set-secret", false, "read the secret and store it under the keyring reference")
	// A flag error repeats what was typed, which may be a secret.
	cmd.SetFlagErrorFunc(func(*cobra.Command, error) error {
		return invalid("invalid flags for env add", "see apiwitness env add --help; secrets are never flag values")
	})
	return cmd
}

// parseVars reads name=value pairs. Its errors never repeat what was typed,
// which may be a secret.
func parseVars(pairs []string) (map[string]string, error) {
	var out map[string]string
	for _, pair := range pairs {
		name, value, found := strings.Cut(pair, "=")
		if _, twice := out[name]; !found || name == "" || twice {
			return nil, invalid("--var takes name=value, once for each name", "for example --var tenant=acme")
		}
		if out == nil {
			out = map[string]string{}
		}
		out[name] = value
	}
	return out, nil
}

// varKeyrings returns the keyring names the variables refer to.
func varKeyrings(vars map[string]string) []string {
	var out []string
	for _, key := range slices.Sorted(maps.Keys(vars)) {
		if name, ok := strings.CutPrefix(vars[key], "keyring:"); ok && name != "" {
			out = append(out, name)
		}
	}
	return out
}

func inferAuth(a app.AuthView) string {
	switch {
	case a.Token != "":
		return "bearer"
	case a.Username != "" || a.Password != "":
		return "basic"
	case a.Value != "" || a.Header != "" || a.Query != "":
		return "api_key"
	default:
		return "none"
	}
}

// keyringNames refuses literal secrets, without repeating them, and returns
// the keyring names referred to.
func keyringNames(a app.AuthView) ([]string, error) {
	var names []string
	for _, field := range []struct{ flag, value string }{
		{"--token", a.Token}, {"--password", a.Password}, {"--value", a.Value},
	} {
		if field.value == "" {
			continue
		}
		kind, name, found := strings.Cut(field.value, ":")
		if !found || name == "" || (kind != "env" && kind != "keyring") {
			return nil, invalid(field.flag+" must be a reference, not a secret",
				"use env:NAME, or keyring:name with --set-secret")
		}
		if kind == "keyring" {
			names = append(names, name)
		}
	}
	return names, nil
}

// withoutSecrets removes the secrets just read from an error's text.
func withoutSecrets(err error, secrets []app.SetSecretRequest) error {
	failure, _ := describe(err, true)
	for _, secret := range secrets {
		failure.Message = strings.ReplaceAll(failure.Message, secret.Value, "***")
		failure.Hint = strings.ReplaceAll(failure.Hint, secret.Value, "***")
	}
	return failure
}
