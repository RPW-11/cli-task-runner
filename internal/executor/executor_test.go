package executor

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/RPW-11/cli-task-runner/internal/graph"
)

func newTestLogger(taskName string, out *bytes.Buffer) *CommandLogger {
	return &CommandLogger{
		taskName: taskName,
		mu:       &sync.Mutex{},
		out:      out,
	}
}

func TestCommandLogger_Write_SingleLine(t *testing.T) {
	var out bytes.Buffer
	l := newTestLogger("build", &out)

	l.Write([]byte("compiling...\n"))

	if got := out.String(); got != "\033[32m[build]\033[0m compiling...\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestCommandLogger_Write_MultiLine(t *testing.T) {
	var out bytes.Buffer
	l := newTestLogger("lint", &out)

	l.Write([]byte("line1\nline2\nline3\n"))

	expected := "\033[32m[lint]\033[0m line1\n\033[32m[lint]\033[0m line2\n\033[32m[lint]\033[0m line3\n"
	if got := out.String(); got != expected {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestCommandLogger_Write_Buffering(t *testing.T) {
	var out bytes.Buffer
	l := newTestLogger("test", &out)

	l.Write([]byte("partial"))

	if out.Len() != 0 {
		t.Errorf("expected no output before newline, got %q", out.String())
	}

	l.Write([]byte(" line\n"))

	if got := out.String(); got != "\033[32m[test]\033[0m partial line\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestCommandLogger_Flush(t *testing.T) {
	var out bytes.Buffer
	l := newTestLogger("run", &out)

	l.Write([]byte("no newline at end"))
	l.Flush()

	if got := out.String(); got != "\033[32m[run]\033[0m no newline at end\n" {
		t.Errorf("unexpected output: %q", got)
	}
}

func TestCommandLogger_Flush_Empty(t *testing.T) {
	var out bytes.Buffer
	l := newTestLogger("run", &out)

	l.Flush()

	if out.Len() != 0 {
		t.Errorf("expected no output for empty flush, got %q", out.String())
	}
}

func TestRun_Empty(t *testing.T) {
	e := NewExecutor(nil)
	if err := e.Run(context.Background()); err != nil {
		t.Errorf("expected nil error for empty task list, got %v", err)
	}
}

func TestRun_SingleTask(t *testing.T) {
	tasks := []*graph.Node{
		{Key: "a", Cmd: "true", Deps: []string{}, In: []string{}},
	}
	e := NewExecutor(tasks)
	if err := e.Run(context.Background()); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestRun_TaskFails(t *testing.T) {
	tasks := []*graph.Node{
		{Key: "a", Cmd: "false", Deps: []string{}, In: []string{}},
	}
	e := NewExecutor(tasks)
	if err := e.Run(context.Background()); err == nil {
		t.Error("expected error from failing task")
	}
}

func TestRun_DependencyOrder(t *testing.T) {
	f, err := os.CreateTemp("", "executor-test-*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	f.Close()

	tasks := []*graph.Node{
		{Key: "b", Cmd: fmt.Sprintf("printf B >> '%s'", f.Name()), Deps: []string{}, In: []string{"a"}},
		{Key: "a", Cmd: fmt.Sprintf("printf A >> '%s'", f.Name()), Deps: []string{"b"}, In: []string{}},
	}
	e := NewExecutor(tasks)
	if err := e.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	content, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "BA" {
		t.Errorf("expected order BA, got %q", string(content))
	}
}

func TestRun_Parallel(t *testing.T) {
	tasks := []*graph.Node{
		{Key: "a", Cmd: "sleep 0.1", Deps: []string{}, In: []string{}},
		{Key: "b", Cmd: "sleep 0.1", Deps: []string{}, In: []string{}},
	}
	e := NewExecutor(tasks)
	start := time.Now()
	if err := e.Run(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if elapsed := time.Since(start); elapsed >= 200*time.Millisecond {
		t.Errorf("expected parallel execution under 200ms, took %v", elapsed)
	}
}

func TestRun_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	tasks := []*graph.Node{
		{Key: "a", Cmd: "sleep 10", Deps: []string{}, In: []string{}},
	}
	e := NewExecutor(tasks)
	if err := e.Run(ctx); err == nil {
		t.Error("expected error for cancelled context")
	}
}

func TestRun_ErrorCancelsOthers(t *testing.T) {
	tasks := []*graph.Node{
		{Key: "fail", Cmd: "false", Deps: []string{}, In: []string{}},
		{Key: "slow", Cmd: "sleep 10", Deps: []string{}, In: []string{}},
	}
	e := NewExecutor(tasks)
	start := time.Now()
	if err := e.Run(context.Background()); err == nil {
		t.Error("expected error from failing task")
	}
	if elapsed := time.Since(start); elapsed >= 5*time.Second {
		t.Errorf("expected fast cancellation, took %v", elapsed)
	}
}
