package workflow

import (
	"context"

	"github.com/LYH2263/go-workflow/internal/engine"
)

// Compile validates and stores a workflow DAG on the engine.
//
// The compiled result and the Compiled counter are published together under
// e.mu so that a concurrent Run or Describe never observes a half-published
// state (compiled cleared while Compiled has already incremented). The DAG
// is compiled by the orchestrator before taking the lock; only the publish
// of the shared field and the counter are serialized.
func (e *Engine) Compile(ctx context.Context, wf *Workflow) error {
	if e.closed.Load() {
		return ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if wf == nil || wf.ID == "" {
		return ErrEmptyWorkflow
	}
	in := workflowToInput(wf)
	result, err := e.orch.Compile(ctx, in)
	if err != nil {
		return err
	}
	compiled := &CompiledWorkflow{ID: result.ID, Order: append([]string(nil), result.Order...)}
	e.mu.Lock()
	e.compiled = compiled
	e.stats.Compiled++
	e.mu.Unlock()
	return nil
}

func workflowToInput(wf *Workflow) *engine.WorkflowInput {
	in := &engine.WorkflowInput{ID: wf.ID}
	for _, s := range wf.Steps {
		in.Steps = append(in.Steps, engine.StepInput{ID: s.ID, Name: s.Name})
	}
	for _, edge := range wf.Edges {
		in.Edges = append(in.Edges, engine.EdgeInput{From: edge.From, To: edge.To})
	}
	return in
}
