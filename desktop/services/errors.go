package services

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// MarshalError turns a failed call into the code, message and hint the
// interface shows. Errors that are not an app.Error are reported as internal.
func MarshalError(err error) []byte {
	var known app.Error
	if !errors.As(err, &known) {
		known = app.Error{Code: app.CodeInternal, Message: err.Error()}
		if errors.Is(err, context.Canceled) {
			known.Code = app.CodeCancelled
		}
	}
	out, marshalErr := json.Marshal(known)
	if marshalErr != nil {
		return nil // Wails falls back to its own encoding
	}
	return out
}
