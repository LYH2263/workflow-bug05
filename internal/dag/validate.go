package dag

import "errors"

var ErrCycle = errors.New("dag: cycle detected")

// Validate checks graph integrity including cycle detection.
func Validate(g *Graph) error {
	if g == nil || len(g.Nodes) == 0 {
		return errors.New("dag: empty graph")
	}
	_, err := TopologicalOrder(g)
	return err
}
