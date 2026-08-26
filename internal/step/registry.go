package step

import "sync"

// Registry maps step ids to handlers.
type Registry struct {
	mu       sync.RWMutex
	handlers map[string]Handler
	defaultH Handler
}

// NewRegistry creates a registry with a default handler.
func NewRegistry() *Registry {
	return &Registry{handlers: make(map[string]Handler), defaultH: &DefaultHandler{}}
}

// Register binds a handler to stepID.
func (r *Registry) Register(stepID string, h Handler) {
	r.mu.Lock()
	r.handlers[stepID] = h
	r.mu.Unlock()
}

// Lookup returns handler for stepID or default.
func (r *Registry) Lookup(stepID string) Handler {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if h, ok := r.handlers[stepID]; ok {
		return h
	}
	return r.defaultH
}
