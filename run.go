package workflow

import (
	"context"
	"fmt"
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
	compiled := e.compiled
	if compiled == nil || compiled.ID != wf.ID {
		if err := e.Compile(ctx, wf); err != nil {
			return nil, err
		}
		compiled = e.compiled
	}
	runID := fmt.Sprintf("run-%s-%d", wf.ID, e.stats.Started+1)
	in := workflowToInput(wf)
	st := &RunState{RunID: runID, WorkflowID: wf.ID, Status: StatusRunning}
	e.putRun(st)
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
	e.stats.Started++
	e.stats.Checkpoints += int64(out.CheckpointCount)
	e.mu.Unlock()
	return &RunResult{
		RunID: runID, Status: RunStatus(out.Status),
		Completed: append([]string(nil), out.Completed...),
		Checkpoint: out.Checkpoint,
	}, nil
}
