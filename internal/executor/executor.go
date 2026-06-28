package executor

import (
	"context"
	"os"
	"os/exec"
	"sync"

	"github.com/RPW-11/cli-task-runner/internal/graph"
)

const MAX_WORKERS = 4

type Executor struct {
	mu        sync.Mutex
	logMu     sync.Mutex
	completed map[string]struct{}
	tasks     []*graph.Node
}

func NewExecutor(tasks []*graph.Node) *Executor {
	return &Executor{
		completed: make(map[string]struct{}),
		tasks:     tasks,
	}
}

type taskResult struct {
	key string
	err error
}

// Run dispatches tasks concurrently, respecting dependency order.
// A task is only dispatched once all its Deps have completed.
func (e *Executor) Run(ctx context.Context) error {
	n := len(e.tasks)
	if n == 0 {
		return nil
	}

	nodeByKey := make(map[string]*graph.Node, n)
	pendingDeps := make(map[string]int, n)
	for _, t := range e.tasks {
		nodeByKey[t.Key] = t
		pendingDeps[t.Key] = len(t.Deps)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	ready := make(chan *graph.Node, n)
	resultCh := make(chan taskResult, n)

	for i := 0; i < MAX_WORKERS; i++ {
		go func() {
			for node := range ready {
				err := e.execute(ctx, node.Key, node.Cmd)
				resultCh <- taskResult{key: node.Key, err: err}
			}
		}()
	}

	inFlight := 0
	for _, t := range e.tasks {
		if pendingDeps[t.Key] == 0 {
			inFlight++
			ready <- t
		}
	}

	var firstErr error
	for inFlight > 0 {
		result := <-resultCh
		inFlight--
		if result.err != nil {
			if firstErr == nil {
				firstErr = result.err
			}
			cancel()
			continue
		}
		e.completeTask(result.key)
		for _, waiter := range nodeByKey[result.key].In {
			pendingDeps[waiter]--
			if pendingDeps[waiter] == 0 {
				inFlight++
				ready <- nodeByKey[waiter]
			}
		}
	}

	close(ready)
	return firstErr
}

func (e *Executor) execute(ctx context.Context, key, cmd string) error {
	stdout := &CommandLogger{taskName: key, mu: &e.logMu, out: os.Stdout}
	stderr := &CommandLogger{taskName: key, mu: &e.logMu, out: os.Stdout, isError: true}

	c := exec.CommandContext(ctx, "sh", "-c", cmd)
	c.Stdout = stdout
	c.Stderr = stderr

	err := c.Run()
	stdout.Flush()
	stderr.Flush()
	return err
}

func (e *Executor) completeTask(name string) {
	e.mu.Lock()
	e.completed[name] = struct{}{}
	e.mu.Unlock()
}
