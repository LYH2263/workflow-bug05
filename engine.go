package workflow

import (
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
	return e.compiled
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
