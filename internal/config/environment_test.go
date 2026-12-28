package config

import (
	"strings"
	"testing"
)

func TestEnvironmentValidate(t *testing.T) {
	const url = "http://localhost:8080"
	tests := []struct {
		name string
		env  Environment
		want string // part of the error, empty when valid
	}{
		{"no auth", Environment{BaseURL: url}, ""},
		{"none", Environment{BaseURL: url, Auth: Auth{Type: "none"}}, ""},
		{"bearer keyring", Environment{BaseURL: url, Auth: Auth{Type: "bearer", Token: "keyring:orders-api/local-token"}}, ""},
		{"basic env", Environment{BaseURL: url, Auth: Auth{Type: "basic", Username: "ana", Password: "env:API_PASSWORD"}}, ""},
		{"api key header", Environment{BaseURL: url, Auth: Auth{Type: "api_key", Header: "X-Key", Value: "env:KEY"}}, ""},
		{"api key query", Environment{BaseURL: url, Auth: Auth{Type: "api_key", Query: "key", Value: "env:KEY"}}, ""},
		{"literal token", Environment{BaseURL: url, Auth: Auth{Type: "bearer", Token: "s3cr3t"}}, "token must be a reference"},
		{"literal password", Environment{BaseURL: url, Auth: Auth{Type: "basic", Username: "ana", Password: "s3cr3t"}}, "password must be a reference"},
		{"literal value", Environment{BaseURL: url, Auth: Auth{Type: "api_key", Header: "X", Value: "s3cr3t"}}, "value must be a reference"},
		{"literal on unused field", Environment{BaseURL: url, Auth: Auth{Type: "none", Token: "s3cr3t"}}, "token must be a reference"},
		{"empty env name", Environment{BaseURL: url, Auth: Auth{Type: "bearer", Token: "env:"}}, "token must be a reference"},
		{"missing token", Environment{BaseURL: url, Auth: Auth{Type: "bearer"}}, "token is required"},
		{"unused field", Environment{BaseURL: url, Auth: Auth{Type: "bearer", Token: "env:T", Username: "ana"}}, "username does not apply"},
		{"header and query", Environment{BaseURL: url, Auth: Auth{Type: "api_key", Header: "a", Query: "b", Value: "env:K"}}, "exactly one"},
		{"unknown type", Environment{BaseURL: url, Auth: Auth{Type: "s3cr3t"}}, "type must be"},
		{"no address", Environment{}, "base_url"},
		{"bad scheme", Environment{BaseURL: "ftp://host"}, "base_url"},
		{"unparsable", Environment{BaseURL: "http://u:s3cr3t@[::1"}, "base_url"},
		{"credentials in address", Environment{BaseURL: "http://u:s3cr3t@localhost"}, "must not contain credentials"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.env.Validate()
			if tt.want == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.want)
			}
			if strings.Contains(err.Error(), "s3cr3t") {
				t.Fatalf("error repeats the secret: %v", err)
			}
		})
	}
}
