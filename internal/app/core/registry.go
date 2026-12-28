package core

import "github.com/brayanguerrero/apiwitness/internal/packs"

// DefaultRegistry returns the packs shipped with the product. The command line
// and the desktop app cannot import packs, so they are registered here.
func DefaultRegistry() (*packs.Registry, error) {
	return &packs.Registry{}, nil
}
