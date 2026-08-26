package engine

import (
	"context"

	"github.com/LYH2263/go-workflow/internal/checkpoint"
	"github.com/LYH2263/go-workflow/internal/runner"
	"github.com/LYH2263/go-workflow/internal/step"
)

// Orchestrator coordinates DAG compile, run and resume pipelines.
type Orchestrator struct {
	stages *Stages
	cp     checkpoint.Store
}

// New creates an orchestrator with default dependencies.
func New() *Orchestrator {
	reg := step.NewRegistry()
	r := runner.New(reg)
	cp := checkpoint.NewMemoryStore()
	p := runner.NewPipeline(r, cp)
	return &Orchestrator{
		stages: NewStages(r, p, cp),
		cp:     cp,
	}
}

// SetCheckpointStore overrides checkpoint store for stages and pipeline.
func (o *Orchestrator) SetCheckpointStore(s checkpoint.Store) {
	if s == nil {
		return
	}
	o.cp = s
	o.stages.SetCheckpointStore(s)
}

// Compile validates workflow DAG and returns execution order.
func (o *Orchestrator) Compile(ctx context.Context, in *WorkflowInput) (*CompileResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return o.stages.CompileDAG(ctx, in)
}

// Run executes workflow steps with checkpointing.
func (o *Orchestrator) Run(ctx context.Context, runID string, in *WorkflowInput) (*RunOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return o.stages.RunSteps(ctx, runID, in)
}

// Resume continues from last checkpoint.
func (o *Orchestrator) Resume(ctx context.Context, runID, wfID string) (*RunOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return o.stages.ResumeFromCheckpoint(ctx, runID, wfID)
}

// RegisterHandler binds a custom step handler for testing and extensions.
func (o *Orchestrator) RegisterHandler(stepID string, h step.Handler) {
	o.stages.runner.RegisterHandler(stepID, h)
}
