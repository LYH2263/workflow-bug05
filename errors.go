package workflow

import "errors"

var (
	ErrClosed         = errors.New("workflow: engine closed")
	ErrInvalidDAG     = errors.New("workflow: invalid dag")
	ErrCycle          = errors.New("workflow: cycle detected")
	ErrEmptyWorkflow  = errors.New("workflow: empty workflow")
	ErrNotCompiled    = errors.New("workflow: not compiled")
	ErrRunNotFound    = errors.New("workflow: run not found")
	ErrCheckpoint     = errors.New("workflow: checkpoint invalid")
	ErrStepFailed     = errors.New("workflow: step failed")
	ErrNoSteps        = errors.New("workflow: no runnable steps")
	ErrDuplicateStep  = errors.New("workflow: duplicate step id")
	ErrMissingStep    = errors.New("workflow: edge references missing step")
)
