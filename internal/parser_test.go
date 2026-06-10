package internal

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, content string) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "tasks.yaml")
	if err := os.WriteFile(f, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}
	return f
}

func TestParseConfig_Valid(t *testing.T) {
	path := writeTemp(t, `
tasks:
  build:
    cmd: go build ./...
    deps: []
  test:
    cmd: go test ./...
    deps: [build]
`)
	cfg, err := ParseConfig(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.Tasks) != 2 {
		t.Errorf("expected 2 tasks, got %d", len(cfg.Tasks))
	}
	if cfg.Tasks["build"].Cmd != "go build ./..." {
		t.Errorf("unexpected cmd for build: %q", cfg.Tasks["build"].Cmd)
	}
	if len(cfg.Tasks["test"].Deps) != 1 || cfg.Tasks["test"].Deps[0] != "build" {
		t.Errorf("unexpected deps for test: %v", cfg.Tasks["test"].Deps)
	}
}

func TestParseConfig_FileNotFound(t *testing.T) {
	_, err := ParseConfig("/nonexistent/path/tasks.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}

func TestParseConfig_InvalidYAML(t *testing.T) {
	path := writeTemp(t, `tasks: [invalid: yaml: content`)
	_, err := ParseConfig(path)
	if err == nil {
		t.Error("expected error for invalid YAML")
	}
}

func TestBuildGraph_Valid(t *testing.T) {
	cfg := &Config{
		Tasks: map[string]*TaskDef{
			"lint":  {Cmd: "golangci-lint run", Deps: []string{}},
			"build": {Cmd: "go build ./...", Deps: []string{"lint"}},
			"test":  {Cmd: "go test ./...", Deps: []string{"build"}},
		},
	}
	g, err := cfg.BuildGraph()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Len() != 3 {
		t.Errorf("expected 3 nodes, got %d", g.Len())
	}
	if _, err := g.TopologicalSort(); err != nil {
		t.Errorf("expected valid graph, sort failed: %v", err)
	}
}

func TestBuildGraph_MissingDep(t *testing.T) {
	cfg := &Config{
		Tasks: map[string]*TaskDef{
			"test": {Cmd: "go test ./...", Deps: []string{"build"}},
		},
	}
	_, err := cfg.BuildGraph()
	if err == nil {
		t.Error("expected error when dep is not defined as a task")
	}
}

func TestBuildGraph_CycleDetectedAtSort(t *testing.T) {
	cfg := &Config{
		Tasks: map[string]*TaskDef{
			"a": {Cmd: "cmd-a", Deps: []string{"c"}},
			"b": {Cmd: "cmd-b", Deps: []string{"a"}},
			"c": {Cmd: "cmd-c", Deps: []string{"b"}},
		},
	}
	g, err := cfg.BuildGraph()
	if err != nil {
		t.Fatalf("BuildGraph should not error; cycle caught at sort: %v", err)
	}
	if _, err := g.TopologicalSort(); err == nil {
		t.Error("expected TopologicalSort to detect cycle")
	}
}
