package core

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
	"github.com/BrayanGuerreroXD/api-witness/internal/export/postman"
	"github.com/BrayanGuerreroXD/api-witness/internal/project"
	"github.com/BrayanGuerreroXD/api-witness/internal/runner"
	"github.com/BrayanGuerreroXD/api-witness/internal/scenario"
	"github.com/BrayanGuerreroXD/api-witness/internal/store"
)

func failure(code, message, hint string) error {
	return app.Error{Code: code, Message: message, Hint: hint}
}

func invalid(message, hint string) error { return failure(app.CodeInvalidInput, message, hint) }

func notFound(message, hint string) error { return failure(app.CodeNotFound, message, hint) }

// wrap maps an error of a lower layer to an app.Error with a next step. An
// app.Error passes through.
func wrap(err error) error {
	if err == nil {
		return nil
	}
	var known app.Error
	if errors.As(err, &known) {
		return known
	}
	var conflict *scenario.ConflictError
	var decode *scenario.DecodeError
	code, hint := app.CodeInternal, "start ApiWitness again, and report the message if it persists; apiwitness doctor checks the setup"
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		code, hint = app.CodeCancelled, "run the command again"
	case errors.Is(err, store.ErrNewerSchema):
		code, hint = app.CodeNewerDatabase, "update ApiWitness"
	case errors.As(err, &conflict):
		code, hint = app.CodeConflict, "read the scenario again and apply your change to it"
	case errors.Is(err, scenario.ErrCommentLoss):
		code, hint = app.CodeConflict, "edit the file by hand, or allow the comments to be lost"
	case errors.Is(err, scenario.ErrExists):
		code, hint = app.CodeAlreadyExists, "choose another id or folder"
	case errors.Is(err, scenario.ErrChoiceRequired):
		code, hint = app.CodeInvalidInput, "choose move (--move) or keep (--keep)"
	case errors.Is(err, scenario.ErrInvalidID):
		code, hint = app.CodeInvalidInput, "use lower case letters, digits and dashes"
	case errors.As(err, &decode):
		code, hint = app.CodeValidationFailed, "correct the file at the lines named"
	case errors.Is(err, scenario.ErrNotFound):
		code, hint = app.CodeNotFound, "list the scenarios to see the ids"
	case errors.Is(err, runner.ErrRunNotFound):
		code, hint = app.CodeNotFound, "use the id of a run in the history"
	case errors.Is(err, postman.ErrExists):
		code, hint = app.CodeAlreadyExists, "allow overwriting (--overwrite) or choose another file"
	case errors.Is(err, store.ErrNotFound):
		code, hint = app.CodeNotFound, "analyse the project again and use a current id"
	case errors.Is(err, project.ErrInvalidPath), errors.Is(err, project.ErrOutsideRoot):
		code, hint = app.CodeOutsideProject, "give a path relative to the project root that stays inside it"
	case errors.Is(err, fs.ErrNotExist):
		code, hint = app.CodeNotFound, "check that the path exists"
	}
	return app.Error{Code: code, Message: fmt.Sprint(err), Hint: hint}
}
