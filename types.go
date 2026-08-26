package workflow

// StepDef defines one workflow step node.
type StepDef struct {
	ID   string
	Name string
}

// Edge connects two steps in the DAG.
type Edge struct {
	From string
	To   string
}

// Workflow is a DAG workflow definition.
type Workflow struct {
	ID    string
	Steps []StepDef
	Edges []Edge
}

// RunStatus tracks workflow run lifecycle.
type RunStatus string

const (
	StatusPending   RunStatus = "pending"
	StatusRunning   RunStatus = "running"
	StatusCompleted RunStatus = "completed"
	StatusFailed    RunStatus = "failed"
	StatusPaused    RunStatus = "paused"
)

// RunState is observable run progress.
type RunState struct {
	RunID       string
	WorkflowID  string
	Status      RunStatus
	Completed   []string
	Checkpoint  string
	CurrentStep string
}

// RunResult is returned by Run and Resume.
type RunResult struct {
	RunID      string
	Status     RunStatus
	Completed  []string
	Checkpoint string
}

// Stats exposes engine counters.
type Stats struct {
	Compiled  int64
	Started   int64
	Resumed   int64
	Checkpoints int64
}
