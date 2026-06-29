package cmd

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/RPW-11/cli-task-runner/internal"
	"github.com/RPW-11/cli-task-runner/internal/executor"
	"github.com/spf13/cobra"
)

var (
	dryRun    bool
	showGraph bool

	rootCmd = &cobra.Command{
		Use:     "run [config path]",
		Short:   "A CLI task runner that executes tasks defined in a YAML config in dependency order",
		Example: "  run tasks.yaml\n  run tasks.yaml --dry-run\n  run tasks.yaml --graph",
		Args:    cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			cfg, err := internal.ParseConfig(args[0])
			if err != nil {
				log.Fatalf("error parsing config: %v", err)
			}

			g, err := cfg.BuildGraph()
			if err != nil {
				log.Fatalf("error building graph: %v", err)
			}

			if showGraph {
				nodes := g.Nodes()
				keys := make([]string, 0, len(nodes))
				for k := range nodes {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				fmt.Println("Dependency Graph:")
				for _, k := range keys {
					n := nodes[k]
					if len(n.Deps) == 0 {
						fmt.Printf("  %s -> (no deps)\n", n.Key)
					} else {
						fmt.Printf("  %s -> %s\n", n.Key, strings.Join(n.Deps, ", "))
					}
				}
				return
			}

			tasks, err := g.TopologicalSort()
			if err != nil {
				log.Fatalf("error: %v", err)
			}

			if dryRun {
				fmt.Println("Execution order:")
				for i, t := range tasks {
					fmt.Printf("  %d. %s\n", i+1, t.Key)
				}
				return
			}

			e := executor.NewExecutor(tasks)
			if err := e.Run(context.Background()); err != nil {
				os.Exit(1)
			}
		},
	}
)

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().BoolVarP(&dryRun, "dry-run", "d", false, "Print execution order without running")
	rootCmd.PersistentFlags().BoolVarP(&showGraph, "graph", "g", false, "Print the ASCII Directed Acyclic Graph")
}
