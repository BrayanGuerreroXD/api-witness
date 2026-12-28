package fastapi

import "github.com/BrayanGuerreroXD/api-witness/internal/reader/syntax"

// Languages returns the source languages the pack reads.
func (*Pack) Languages() []syntax.Language { return []syntax.Language{syntax.Python} }
