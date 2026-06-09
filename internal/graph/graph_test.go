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

func TestAddEdge_SelfLoop(t *testing.T) {
	g := NewGraph()
	g.AddNode("build", "go build ./...")

	err := g.AddEdge("build", "build")
	if err == nil {
		t.Error("expected error for self-loop")
	}
}

func TestAddEdge_DirectCycle(t *testing.T) {
	g := NewGraph()
	g.AddNode("a", "cmd-a")
	g.AddNode("b", "cmd-b")

	if err := g.AddEdge("a", "b"); err != nil {
		t.Fatalf("unexpected error adding a→b: %v", err)
	}

	err := g.AddEdge("b", "a")
	if err == nil {
		t.Error("expected error for cycle b→a when a→b exists")
	}
}

func TestAddEdge_IndirectCycle(t *testing.T) {
	g := NewGraph()
	g.AddNode("a", "cmd-a")
	g.AddNode("b", "cmd-b")
	g.AddNode("c", "cmd-c")

	if err := g.AddEdge("a", "b"); err != nil {
		t.Fatalf("unexpected error adding a→b: %v", err)
	}
	if err := g.AddEdge("b", "c"); err != nil {
		t.Fatalf("unexpected error adding b→c: %v", err)
	}

	err := g.AddEdge("c", "a")
	if err == nil {
		t.Error("expected error for indirect cycle c→a when a→b→c exists")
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

func TestCanReach(t *testing.T) {
	g := NewGraph()
	g.AddNode("a", "cmd-a")
	g.AddNode("b", "cmd-b")
	g.AddNode("c", "cmd-c")

	g.AddEdge("a", "b")
	g.AddEdge("b", "c")

	if !g.canReach("a", "c") {
		t.Error("expected a to reach c via b")
	}
	if g.canReach("c", "a") {
		t.Error("expected c not to reach a")
	}
}
