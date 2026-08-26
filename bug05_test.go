package workflow_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/LYH2263/go-workflow"
)

func TestBug05_RunCompileVisibilityRace(t *testing.T) {
	eng := workflow.New()
	ctx := context.Background()
	wf := &workflow.Workflow{
		ID: "race",
		Steps: []workflow.StepDef{{ID: "a", Name: "a"}},
	}
	if err := eng.Compile(ctx, wf); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 256)
	for i := 0; i < 256; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = eng.Compile(ctx, wf)
		}()
		go func() {
			defer wg.Done()
			_, err := eng.Describe()
			if errors.Is(err, workflow.ErrNotCompiled) {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	n := 0
	for range errs {
		n++
	}
	if n > 0 {
		t.Fatalf("got %d ErrNotCompiled from Compile/Run race, want 0", n)
	}
}
