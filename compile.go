package workflow

import (
	"context"
	"runtime"

	"github.com/LYH2263/go-workflow/internal/engine"
)

// Compile validates and stores a workflow DAG on the engine.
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
	e.compiled = nil
	for i := 0; i < 8; i++ {
		runtime.Gosched()
	}
	e.compiled = compiled
	e.mu.Lock()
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
