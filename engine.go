package workflow

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/LYH2263/go-workflow/internal/checkpoint"
	"github.com/LYH2263/go-workflow/internal/engine"
)

// Engine coordinates DAG compile, step execution, checkpoint and resume.
type Engine struct {
	orch    *engine.Orchestrator
	cpStore checkpoint.Store

	mu      sync.RWMutex
	closed  atomic.Bool
	compiled *CompiledWorkflow
	runs    map[string]*RunState
	stats   Stats
}

// CompiledWorkflow is a validated DAG ready for execution.
type CompiledWorkflow struct {
	ID    string
	Order []string
}

// New constructs an Engine with defaults.
func New(opts ...Option) *Engine {
	e := &Engine{
		orch:    engine.New(),
		cpStore: checkpoint.NewMemoryStore(),
		runs:    make(map[string]*RunState),
	}
	for _, o := range opts {
		o(e)
	}
	e.orch.SetCheckpointStore(e.cpStore)
	return e
}

// Close stops accepting new work.
func (e *Engine) Close() error {
	if !e.closed.CompareAndSwap(false, true) {
		return nil
	}
	return nil
}

// Orchestrator exposes the underlying pipeline for diagnostics.
func (e *Engine) Orchestrator() *engine.Orchestrator {
	return e.orch
}

func (e *Engine) currentCompiled() *CompiledWorkflow {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.compiled
}

// ensureCompiledLocked returns the compiled DAG for wf, compiling it first if
// no matching compiled workflow is present. It holds e.mu for the compare and
// (if needed) delegates to Compile which re-acquires e.mu to publish the
// result and bump the Compiled counter atomically. Returns nil only if a
// fresh compile was required and failed.
func (e *Engine) ensureCompiledLocked(ctx context.Context, wf *Workflow) *CompiledWorkflow {
	e.mu.RLock()
	compiled := e.compiled
	e.mu.RUnlock()
	if compiled != nil && compiled.ID == wf.ID {
		return compiled
	}
	if err := e.Compile(ctx, wf); err != nil {
		return nil
	}
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.compiled
}

// startRun allocates a unique run id derived from the Started counter and
// registers the initial RunState. The id is minted under e.mu so that two
// concurrent Run calls can never collide on the same run id.
func (e *Engine) startRun(wf *Workflow) (string, *RunState) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.stats.Started++
	runID := fmt.Sprintf("run-%s-%d", wf.ID, e.stats.Started)
	st := &RunState{RunID: runID, WorkflowID: wf.ID, Status: StatusRunning}
	e.runs[runID] = st
	return runID, st
}

func (e *Engine) getRun(runID string) *RunState {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.runs[runID]
}

func (e *Engine) putRun(st *RunState) {
	e.mu.Lock()
	e.runs[st.RunID] = st
	e.mu.Unlock()
}
