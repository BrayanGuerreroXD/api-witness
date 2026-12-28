package core

import (
	"github.com/brayanguerrero/apiwitness/internal/packs"
	"github.com/brayanguerrero/apiwitness/internal/packs/spring"
)

// DefaultRegistry returns the packs shipped with the product. The command line
// and the desktop app cannot import packs, so they are registered here.
func DefaultRegistry() (*packs.Registry, error) {
	registry := &packs.Registry{}
	if err := registry.Register(spring.Pack{}); err != nil {
		return nil, wrap(err)
	}
	return registry, nil
}
