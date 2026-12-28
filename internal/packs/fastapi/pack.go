// Package fastapi reads FastAPI projects: routes, parameters, Pydantic models,
// outcomes, calls and security, from the source alone.
package fastapi

import (
	"fmt"

	"github.com/BrayanGuerreroXD/api-witness/internal/packs"
	"github.com/BrayanGuerreroXD/api-witness/internal/reader"
)

type readerIndex = reader.Index

// Pack reads FastAPI projects.
type Pack struct{ rules map[string]packs.Rule }

var _ packs.Pack = (*Pack)(nil)

// New returns the pack. It fails only if its embedded rules cannot be read.
func New() (*Pack, error) {
	rules, err := loadRules()
	if err != nil {
		return nil, fmt.Errorf("new fastapi pack: %w", err)
	}
	return &Pack{rules: rules}, nil
}

// Name identifies the pack.
func (*Pack) Name() string { return framework }
