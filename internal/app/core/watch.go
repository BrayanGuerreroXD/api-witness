package core

import (
	"context"

	"github.com/BrayanGuerreroXD/api-witness/internal/app"
)

// Changes returns what any process changed in a project after SinceID.
func (s *Service) Changes(ctx context.Context, req app.ChangesRequest) (app.ChangeSet, error) {
	var none app.ChangeSet
	_, db, err := s.open(ctx, req.ProjectID)
	if err != nil {
		return none, err
	}
	changes, err := db.ChangesSince(ctx, req.SinceID)
	if err != nil {
		return none, wrap(err)
	}
	out := app.ChangeSet{LastID: req.SinceID}
	for _, c := range changes {
		out.Changes = append(out.Changes, app.Change{ID: c.ID, Topic: c.Topic, At: c.At})
		out.LastID = c.ID
	}
	return out, nil
}
