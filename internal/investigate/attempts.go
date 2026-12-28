package investigate

import (
	"errors"
	"sync"

	"github.com/BrayanGuerreroXD/api-witness/internal/knowledge"
)

// MaxCorrections is how often a rejected trace may be corrected (IN-9).
const MaxCorrections = 2

// ErrNoAttempts means the gap stays open for this session.
var ErrNoAttempts = errors.New("this gap was rejected too often in this session and stays open")

type attempt struct{ session, gap string }

// Attempts counts the rejected traces of each gap and session. The zero value
// is ready to use and safe for concurrent use.
type Attempts struct {
	mu       sync.Mutex
	rejected map[attempt]int
}

// Submit reads and checks a submitted trace, counting a rejection. It also
// returns how many corrections remain. After the last one it returns
// ErrNoAttempts without checking.
func (a *Attempts) Submit(session string, data []byte, gap knowledge.Gap, index SourceIndex) (Result, int, error) {
	// Checks run one at a time: an index serves one goroutine at a time.
	a.mu.Lock()
	defer a.mu.Unlock()
	key := attempt{session, gap.ID}
	if a.rejected[key] > MaxCorrections {
		return Result{}, 0, ErrNoAttempts
	}
	var result Result
	if trace, err := Decode(data); err != nil {
		result.Failures = []Failure{{Check: CheckSchema, Message: short(err.Error())}}
	} else {
		result = Check(trace, gap, index)
	}
	if !result.Accepted {
		if a.rejected == nil {
			a.rejected = map[attempt]int{}
		}
		a.rejected[key]++
	}
	return result, max(MaxCorrections-max(a.rejected[key]-1, 0), 0), nil
}
