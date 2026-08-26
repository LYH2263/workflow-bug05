package runner

import (
	"context"
	"fmt"
	"sync"
)

// Compensator reverses side effects for a completed step after downstream failure.
type Compensator func(ctx context.Context, stepID string) error

// CompensationLedger tracks completed steps and runs compensators in reverse order.
type CompensationLedger struct {
	mu    sync.Mutex
	hooks map[string]Compensator
	done  []string
}

// NewCompensationLedger creates an empty ledger.
func NewCompensationLedger() *CompensationLedger {
	return &CompensationLedger{hooks: make(map[string]Compensator)}
}

// Register binds a compensator for one step id.
func (l *CompensationLedger) Register(stepID string, fn Compensator) {
	if l == nil || stepID == "" || fn == nil {
		return
	}
	l.mu.Lock()
	l.hooks[stepID] = fn
	l.mu.Unlock()
}

// MarkDone records a successfully finished step for potential rollback.
func (l *CompensationLedger) MarkDone(stepID string) {
	if l == nil || stepID == "" {
		return
	}
	l.mu.Lock()
	l.done = append(l.done, stepID)
	l.mu.Unlock()
}

// CompensateOnFailure runs compensators for completed steps in reverse completion order.
func (l *CompensationLedger) CompensateOnFailure(ctx context.Context, completed []string) error {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	order := append([]string(nil), l.done...)
	l.mu.Unlock()
	var first error
	for i := len(order) - 1; i >= 0; i-- {
		id := order[i]
		if !contains(completed, id) {
			continue
		}
		l.mu.Lock()
		fn := l.hooks[id]
		l.mu.Unlock()
		if fn == nil {
			continue
		}
		if err := fn(ctx, id); err != nil && first == nil {
			first = fmt.Errorf("compensate %s: %w", id, err)
		}
	}
	return first
}

// Reset clears completion history for a new run.
func (l *CompensationLedger) Reset() {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.done = l.done[:0]
	l.mu.Unlock()
}

func contains(ss []string, want string) bool {
	for _, s := range ss {
		if s == want {
			return true
		}
	}
	return false
}
