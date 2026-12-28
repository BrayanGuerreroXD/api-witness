package core

import (
	"context"
	"regexp"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

var keyringName = regexp.MustCompile(`^[^\s[:cntrl:]]+$`)

// SetSecret stores a secret in the credential store. Nothing reads it back
// through the service, and no error repeats it.
func (s *Service) SetSecret(ctx context.Context, req app.SetSecretRequest) error {
	if err := ctx.Err(); err != nil {
		return wrap(err)
	}
	if !keyringName.MatchString(req.Name) {
		return invalid("the secret needs a name without spaces", "use the name of a keyring:name reference")
	}
	if req.Value == "" {
		return invalid("the secret is empty", "give its value")
	}
	if err := s.opts.Keyring.Set(req.Name, req.Value); err != nil {
		return failure(app.CodeInternal, "the secret could not be stored: the keyring of the system did not accept it",
			"on Linux start a Secret Service such as GNOME Keyring, or give the secret as env:NAME")
	}
	return nil
}
