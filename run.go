package workflow

import (
	"context"
)

// Run executes a compiled workflow DAG with checkpointing after each step.
func (e *Engine) Run(ctx context.Context, wf *Workflow) (*RunResult, error) {
	if e.closed.Load() {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if wf == nil || wf.ID == "" {
		return nil, ErrEmptyWorkflow
	}
	compiled := e.ensureCompiledLocked(ctx, wf)
	if compiled == nil {
		return nil, ErrNotCompiled
	}
	in := workflowToInput(wf)
	runID, st := e.startRun(wf)
	out, err := e.orch.Run(ctx, runID, in)
	if err != nil {
		return nil, err
	}
	st.Status = RunStatus(out.Status)
	st.Completed = append([]string(nil), out.Completed...)
	st.Checkpoint = out.Checkpoint
	st.CurrentStep = out.CurrentStep
	e.putRun(st)
	e.mu.Lock()
	e.stats.Checkpoints += int64(out.CheckpointCount)
	e.mu.Unlock()
	return &RunResult{
		RunID: runID, Status: RunStatus(out.Status),
		Completed: append([]string(nil), out.Completed...),
		Checkpoint: out.Checkpoint,
	}, nil
}
