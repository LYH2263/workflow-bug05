package step

import "context"

// Result is the outcome of executing one step.
type Result struct {
	StepID string
	Output string
}

// Handler executes a single workflow step.
type Handler interface {
	Run(ctx context.Context, stepID, name string) (Result, error)
}

// DefaultHandler runs steps synchronously with deterministic output.
type DefaultHandler struct{}

// Run implements Handler.
func (h *DefaultHandler) Run(ctx context.Context, stepID, name string) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}
	return Result{StepID: stepID, Output: name + "-done"}, nil
}
