package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/LYH2263/go-workflow/internal/buffer"
)

// ImportWorkflowJSON reads a workflow definition from r with an upper byte bound.
func ImportWorkflowJSON(ctx context.Context, r io.Reader, limit int) (*WorkflowInput, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if r == nil {
		return nil, fmt.Errorf("import: nil reader")
	}
	var sl buffer.Slice
	raw, err := sl.ReadFromLimited(r, limit)
	if err != nil {
		return nil, fmt.Errorf("import: read: %w", err)
	}
	var in WorkflowInput
	if err := json.Unmarshal(raw, &in); err != nil {
		return nil, fmt.Errorf("import: decode: %w", err)
	}
	if in.ID == "" {
		return nil, fmt.Errorf("import: missing workflow id")
	}
	if len(in.Steps) == 0 {
		return nil, fmt.Errorf("import: empty workflow")
	}
	return &in, nil
}

// ImportAndCompile loads JSON and validates the DAG in one call.
func (o *Orchestrator) ImportAndCompile(ctx context.Context, r io.Reader, limit int) (*CompileResult, error) {
	in, err := ImportWorkflowJSON(ctx, r, limit)
	if err != nil {
		return nil, err
	}
	return o.Compile(ctx, in)
}
