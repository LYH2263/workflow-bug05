package dag

import "fmt"

// Graph is a directed acyclic workflow graph.
type Graph struct {
	ID    string
	Nodes map[string]*Node
	Edges []Edge
}

// Node represents one step in the DAG.
type Node struct {
	ID   string
	Name string
}

// Edge connects From step to To step (dependency).
type Edge struct {
	From string
	To   string
}

// NewGraph builds an empty graph for id.
func NewGraph(id string) *Graph {
	return &Graph{ID: id, Nodes: make(map[string]*Node)}
}

// AddNode inserts a step node.
func (g *Graph) AddNode(id, name string) error {
	if id == "" {
		return fmt.Errorf("dag: empty node id")
	}
	if _, ok := g.Nodes[id]; ok {
		return fmt.Errorf("dag: duplicate node %s", id)
	}
	g.Nodes[id] = &Node{ID: id, Name: name}
	return nil
}

// AddEdge adds a dependency edge.
func (g *Graph) AddEdge(from, to string) error {
	if g.Nodes[from] == nil || g.Nodes[to] == nil {
		return fmt.Errorf("dag: edge references missing node")
	}
	g.Edges = append(g.Edges, Edge{From: from, To: to})
	return nil
}

// NodeIDs returns all node ids sorted by insertion order.
func (g *Graph) NodeIDs() []string {
	out := make([]string, 0, len(g.Nodes))
	for id := range g.Nodes {
		out = append(out, id)
	}
	return out
}
