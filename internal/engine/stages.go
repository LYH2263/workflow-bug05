package engine

import (
	"context"
	"fmt"

	"github.com/LYH2263/go-workflow/internal/checkpoint"
	"github.com/LYH2263/go-workflow/internal/dag"
	"github.com/LYH2263/go-workflow/internal/runner"
)

// WorkflowInput is the orchestrator-facing workflow definition.
type WorkflowInput struct {
	ID    string
	Steps []StepInput
	Edges []EdgeInput
}

// StepInput is one step in WorkflowInput.
type StepInput struct {
	ID   string
	Name string
}

// EdgeInput is one edge in WorkflowInput.
type EdgeInput struct {
	From string
	To   string
}

// CompileResult holds validated DAG order.
type CompileResult struct {
	ID    string
	Order []string
}

// RunOutput is the orchestrator run/resume result.
type RunOutput struct {
	Status          string
	Completed       []string
	Checkpoint      string
	CurrentStep     string
	CheckpointCount int
}

// Stages implements compile/run/resume pipeline stages.
type Stages struct {
	runner  *runner.Runner
	pipe    *runner.Pipeline
	cpStore checkpoint.Store
}

// NewStages wires pipeline dependencies.
func NewStages(r *runner.Runner, p *runner.Pipeline, cp checkpoint.Store) *Stages {
	return &Stages{runner: r, pipe: p, cpStore: cp}
}

// SetCheckpointStore replaces checkpoint store on pipeline.
func (s *Stages) SetCheckpointStore(cp checkpoint.Store) {
	s.cpStore = cp
	s.pipe = runner.NewPipeline(s.runner, cp)
}

// CompileDAG builds and validates the workflow DAG.
func (s *Stages) CompileDAG(ctx context.Context, in *WorkflowInput) (*CompileResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	g := dag.NewGraph(in.ID)
	for _, st := range in.Steps {
		if err := g.AddNode(st.ID, st.Name); err != nil {
			return nil, err
		}
	}
	for _, e := range in.Edges {
		if err := g.AddEdge(e.From, e.To); err != nil {
			return nil, err
		}
	}
	if err := dag.Validate(g); err != nil {
		return nil, err
	}
	order, err := dag.TopologicalOrder(g)
	if err != nil {
		return nil, err
	}
	return &CompileResult{ID: in.ID, Order: order}, nil
}

// RunSteps executes all steps in DAG order with checkpoints.
func (s *Stages) RunSteps(ctx context.Context, runID string, in *WorkflowInput) (*RunOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	compiled, err := s.CompileDAG(ctx, in)
	if err != nil {
		return nil, err
	}
	names := make(map[string]string, len(in.Steps))
	for _, st := range in.Steps {
		names[st.ID] = st.Name
	}
	completed, err := s.pipe.ExecuteOrder(ctx, runID, in.ID, compiled.Order, names, nil)
	if err != nil {
		return nil, err
	}
	cpID := fmt.Sprintf("cp-%s-%d", runID, len(completed))
	return &RunOutput{
		Status: "completed", Completed: completed,
		Checkpoint: cpID, CurrentStep: lastOf(completed),
		CheckpointCount: len(completed),
	}, nil
}

// ResumeFromCheckpoint loads checkpoint and runs remaining steps.
func (s *Stages) ResumeFromCheckpoint(ctx context.Context, runID, wfID string) (*RunOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rec, err := s.cpStore.Load(runID)
	if err != nil {
		return nil, err
	}
	if err := s.cpStore.Validate(rec); err != nil {
		return nil, err
	}
	if len(rec.Order) == 0 {
		return nil, fmt.Errorf("checkpoint: missing dag order")
	}
	skip := make(map[string]bool, len(rec.Completed))
	for _, id := range rec.Completed {
		skip[id] = true
	}
	names := rec.Names
	if names == nil {
		names = make(map[string]string)
		for _, id := range rec.Order {
			names[id] = id
		}
	}
	more, err := s.pipe.ExecuteOrder(ctx, runID, wfID, rec.Order, names, skip)
	if err != nil {
		return nil, err
	}
	all := append(append([]string(nil), rec.Completed...), more...)
	cpID := fmt.Sprintf("cp-%s-%d", runID, len(all))
	return &RunOutput{
		Status: "completed", Completed: all,
		Checkpoint: cpID, CurrentStep: lastOf(all),
		CheckpointCount: len(more),
	}, nil
}

func lastOf(ss []string) string {
	if len(ss) == 0 {
		return ""
	}
	return ss[len(ss)-1]
}
