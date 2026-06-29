package graph

import "errors"

// Node contains the command (cmd) of the given key and other dependency commands
type Node struct {
	Key  string
	Cmd  string
	Deps []string
	In   []string
}

type Graph struct {
	m map[string]*Node
}

func NewGraph() *Graph {
	return &Graph{
		m: make(map[string]*Node),
	}
}

// Len returns the number of nodes in the graph
func (g *Graph) Len() int {
	return len(g.m)
}

// AddNode adds node to the graph with an empty dependency.
func (g *Graph) AddNode(key string, cmd string) {
	g.m[key] = &Node{
		Key:  key,
		Cmd:  cmd,
		Deps: make([]string, 0),
		In:   make([]string, 0),
	}
}

// AddEdge adds edge to the key. Returns an error if the node does not exist
func (g *Graph) AddEdge(key, n string) error {
	node, ok := g.m[key]
	if !ok {
		return errors.New("key does not exists")
	}

	adjNode, ok := g.m[n]
	if !ok {
		return errors.New("dependency node does not exist")
	}

	node.Deps = append(node.Deps, n)
	adjNode.In = append(adjNode.In, key)
	return nil
}

func (g *Graph) Nodes() map[string]*Node {
	return g.m
}

func (g *Graph) TopologicalSort() ([]*Node, error) {
	outDegree := make(map[string]int, g.Len())
	for k, n := range g.m {
		outDegree[k] = len(n.Deps)
	}

	q := []string{}
	for k := range g.m {
		if outDegree[k] == 0 {
			q = append(q, k)
		}
	}

	res := make([]*Node, 0, g.Len())
	for len(q) > 0 {
		t := q[0]
		q = q[1:]
		res = append(res, g.m[t])
		for _, k := range g.m[t].In {
			outDegree[k]--
			if outDegree[k] == 0 {
				q = append(q, k)
			}
		}
	}

	if len(res) != g.Len() {
		return nil, errors.New("cycle detected")
	}
	return res, nil
}
