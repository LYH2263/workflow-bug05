package workflow

import (
	"context"
)

// Resume continues a paused workflow run from its last checkpoint.
func (e *Engine) Resume(ctx context.Context, runID string) (*RunResult, error) {
	if e.closed.Load() {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	st := e.getRun(runID)
	if st == nil {
		return nil, ErrRunNotFound
	}
	out, err := e.orch.Resume(ctx, runID, st.WorkflowID)
	if err != nil {
		return nil, err
	}
	st.Status = RunStatus(out.Status)
	st.Completed = append([]string(nil), out.Completed...)
	st.Checkpoint = out.Checkpoint
	st.CurrentStep = out.CurrentStep
	e.putRun(st)
	e.mu.Lock()
	e.stats.Resumed++
	e.stats.Checkpoints += int64(out.CheckpointCount)
	e.mu.Unlock()
	return &RunResult{
		RunID: runID, Status: RunStatus(out.Status),
		Completed: append([]string(nil), out.Completed...),
		Checkpoint: out.Checkpoint,
	}, nil
}

// Status returns current run state.
func (e *Engine) Status(runID string) (*RunState, error) {
	if e.closed.Load() {
		return nil, ErrClosed
	}
	st := e.getRun(runID)
	if st == nil {
		return nil, ErrRunNotFound
	}
	cp := st.Completed
	out := &RunState{
		RunID: st.RunID, WorkflowID: st.WorkflowID, Status: st.Status,
		Completed: append([]string(nil), cp...),
		Checkpoint: st.Checkpoint, CurrentStep: st.CurrentStep,
	}
	return out, nil
}
