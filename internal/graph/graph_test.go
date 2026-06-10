package graph

import "testing"

func TestNewGraph(t *testing.T) {
	g := NewGraph()
	if g == nil {
		t.Fatal("expected non-nil graph")
	}
	if g.Len() != 0 {
		t.Errorf("expected 0 nodes, got %d", g.Len())
	}
}

func TestAddNode(t *testing.T) {
	g := NewGraph()
	g.AddNode("build", "go build ./...")
	if g.Len() != 1 {
		t.Errorf("expected 1 node, got %d", g.Len())
	}
}

func TestAddNode_Overwrite(t *testing.T) {
	g := NewGraph()
	g.AddNode("build", "go build ./...")
	g.AddNode("build", "go build -v ./...")
	if g.Len() != 1 {
		t.Errorf("expected 1 node after overwrite, got %d", g.Len())
	}
}

func TestAddEdge_SourceNotFound(t *testing.T) {
	g := NewGraph()
	g.AddNode("test", "go test ./...")

	err := g.AddEdge("build", "test")
	if err == nil {
		t.Error("expected error when source node does not exist")
	}
}

func TestAddEdge_DependencyNotFound(t *testing.T) {
	g := NewGraph()
	g.AddNode("test", "go test ./...")

	err := g.AddEdge("test", "build")
	if err == nil {
		t.Error("expected error when dependency node does not exist")
	}
}

func TestAddEdge_Valid(t *testing.T) {
	g := NewGraph()
	g.AddNode("build", "go build ./...")
	g.AddNode("test", "go test ./...")

	err := g.AddEdge("test", "build")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestTopologicalSort_Cycle(t *testing.T) {
	g := NewGraph()
	g.AddNode("a", "cmd-a")
	g.AddNode("b", "cmd-b")
	g.AddNode("c", "cmd-c")

	g.AddEdge("a", "b")
	g.AddEdge("b", "c")
	g.AddEdge("c", "a")

	_, err := g.TopologicalSort()
	if err == nil {
		t.Error("expected error for cycle a→b→c→a")
	}
}

func TestAddEdge_MultipleDependencies(t *testing.T) {
	g := NewGraph()
	g.AddNode("lint", "golangci-lint run")
	g.AddNode("build", "go build ./...")
	g.AddNode("test", "go test ./...")

	if err := g.AddEdge("test", "lint"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := g.AddEdge("test", "build"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

