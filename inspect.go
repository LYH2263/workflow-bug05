package workflow

import "fmt"

// Describe returns a human-readable summary of the compiled workflow.
func (e *Engine) Describe() (string, error) {
	if e.closed.Load() {
		return "", ErrClosed
	}
	c := e.currentCompiled()
	if c == nil {
		return "", ErrNotCompiled
	}
	return fmt.Sprintf("workflow %s order=%v", c.ID, c.Order), nil
}
