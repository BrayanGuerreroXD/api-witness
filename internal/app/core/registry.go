package core

import (
	"github.com/brayanguerrero/apiwitness/internal/packs"
	"github.com/brayanguerrero/apiwitness/internal/packs/express"
	"github.com/brayanguerrero/apiwitness/internal/packs/fastapi"
	"github.com/brayanguerrero/apiwitness/internal/packs/nestjs"
	"github.com/brayanguerrero/apiwitness/internal/packs/spring"
)

// DefaultRegistry returns the packs shipped with the product. The command line
// and the desktop app cannot import packs, so they are registered here.
func DefaultRegistry() (*packs.Registry, error) {
	registry := &packs.Registry{}
	python, err := fastapi.New()
	if err != nil {
		return nil, wrap(err)
	}
	for _, pack := range []packs.Pack{spring.Pack{}, python, nestjs.Pack{}, express.Pack{}} {
		if err := registry.Register(pack); err != nil {
			return nil, wrap(err)
		}
	}
	return registry, nil
}
