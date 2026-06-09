package graph

import "errors"

// Node contains the command (cmd) of the given key and other dependency commands
type Node struct {
	cmd  string
	deps []string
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
		cmd:  cmd,
		deps: make([]string, 0),
	}
}

// AddEdge adds edge to the key. Returns an error if the node does not exist
func (g *Graph) AddEdge(key, n string) error {
	node, ok := g.m[key]
	if !ok {
		return errors.New("key does not exists")
	}
	if _, ok := g.m[n]; !ok {
		return errors.New("dependency node does not exist")
	}
	if g.canReach(n, key) {
		return errors.New("cycle insertion")
	}

	node.deps = append(node.deps, n)
	return nil
}

func (g *Graph) canReach(src, target string) bool {
	s := []string{src}
	vis := make(map[string]struct{})

	for len(s) > 0 {
		curr := s[len(s)-1]
		s = s[:len(s)-1]

		if curr == target {
			return true
		}

		if _, ok := vis[curr]; ok {
			continue
		}

		vis[curr] = struct{}{}
		for _, n := range g.m[curr].deps {
			s = append(s, n)
		}
	}

	return false
}
