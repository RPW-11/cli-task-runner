package main

import (
	"context"
	"log"

	"github.com/RPW-11/cli-task-runner/internal"
	"github.com/RPW-11/cli-task-runner/internal/executor"
)

func main() {
	cfg, err := internal.ParseConfig("dummy.yaml")
	if err != nil {
		log.Fatalf("error parsing config: %v", err)
	}

	g, err := cfg.BuildGraph()
	if err != nil {
		log.Fatalf("error building graph: %v", err)
	}

	tasks, err := g.TopologicalSort()
	if err != nil {
		log.Fatalf("error: %v", err)
	}

	e := executor.NewExecutor(tasks)
	if err := e.Run(context.Background()); err != nil {
		log.Fatalf("error running tasks: %v", err)
	}
}
