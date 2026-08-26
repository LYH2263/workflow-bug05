package runner

import (
	"context"

	"github.com/LYH2263/go-workflow/internal/step"
)

// Runner executes individual steps through registered handlers.
type Runner struct {
	reg *step.Registry
}

// New creates a step runner.
func New(reg *step.Registry) *Runner {
	return &Runner{reg: reg}
}

// RunStep executes one step with context propagation.
func (r *Runner) RunStep(ctx context.Context, stepID, name string) (step.Result, error) {
	if err := ctx.Err(); err != nil {
		return step.Result{}, err
	}
	h := r.reg.Lookup(stepID)
	return h.Run(ctx, stepID, name)
}

// RegisterHandler binds a custom handler for one step id.
func (r *Runner) RegisterHandler(stepID string, h step.Handler) {
	r.reg.Register(stepID, h)
}
