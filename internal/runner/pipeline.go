package runner

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-workflow/internal/checkpoint"
)

// Pipeline coordinates step execution with checkpoint writes.
type Pipeline struct {
	runner *Runner
	store  checkpoint.Store
	comp   *CompensationLedger
}

// NewPipeline wires runner and checkpoint store.
func NewPipeline(runner *Runner, store checkpoint.Store) *Pipeline {
	return &Pipeline{runner: runner, store: store}
}

// SetCompensation enables saga-style rollback hooks on step failure.
func (p *Pipeline) SetCompensation(l *CompensationLedger) {
	p.comp = l
}

func copyNames(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// ExecuteOrder runs steps in topological order, checkpointing after each.
func (p *Pipeline) ExecuteOrder(ctx context.Context, runID, wfID string, order []string, names map[string]string, skip map[string]bool) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var completed []string
	for _, stepID := range order {
		if skip != nil && skip[stepID] {
			completed = append(completed, stepID)
			continue
		}
		if err := ctx.Err(); err != nil {
			return completed, err
		}
		name := names[stepID]
		res, err := p.runner.RunStep(ctx, stepID, name)
		if err != nil {
			if p.comp != nil {
				_ = p.comp.CompensateOnFailure(ctx, completed)
			}
			return completed, fmt.Errorf("runner: step %s: %w", stepID, err)
		}
		completed = append(completed, res.StepID)
		if p.comp != nil {
			p.comp.MarkDone(res.StepID)
		}
		rec := &checkpoint.Record{
			RunID: runID, WorkflowID: wfID,
			Order: append([]string(nil), order...),
			Names: copyNames(names),
			Completed: append([]string(nil), completed...),
			Current: stepID, Valid: true,
		}
		if err := p.store.Save(rec); err != nil {
			return completed, err
		}
	}
	return completed, nil
}
