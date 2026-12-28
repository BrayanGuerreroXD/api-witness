package nestjs

import "github.com/BrayanGuerreroXD/api-witness/internal/knowledge"

// The limits keep the work on a densely connected project bounded. They count
// steps, not time, so that the same project always gives the same result.
const (
	maxBodiesPerOperation = 200
	maxCalls              = 100_000
	maxRegistrations      = 20_000 // entries of the module lists of one application
	maxChoices            = 4      // conditions nested in one another
	maxSchemas            = 5_000
	maxSteps              = 500_000 // types and constants resolved
	maxTypeSize           = 32      // types named inside one generic name
	maxText               = 4_096   // characters of a computed constant
	maxChoicesListed      = 256     // values of a union of literals
)

const limitedCalls = "Calls are followed up to a limit; what lies beyond is not read."

// limited records that something was left unread because of a budget.
func (a *analysis) limited(symbol, message, operation string, at knowledge.SourceRef) {
	a.gap(knowledge.GapLimitReached, symbol, message, operation, at)
}
