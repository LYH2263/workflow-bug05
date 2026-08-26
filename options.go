package workflow

import (
	"github.com/LYH2263/go-workflow/internal/checkpoint"
)

// Option configures an Engine.
type Option func(*Engine)

// WithCheckpointStore overrides default in-memory checkpoint store.
func WithCheckpointStore(s checkpoint.Store) Option {
	return func(e *Engine) {
		if s != nil {
			e.cpStore = s
		}
	}
}
