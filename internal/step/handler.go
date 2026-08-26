package step

import (
	"context"
	"errors"
)

var ErrFailed = errors.New("step: execution failed")

// FailHandler always returns ErrFailed for testing error paths.
type FailHandler struct{ StepID string }

func (f *FailHandler) Run(ctx context.Context, stepID, name string) (Result, error) {
	if stepID == f.StepID {
		return Result{}, ErrFailed
	}
	return (&DefaultHandler{}).Run(ctx, stepID, name)
}
