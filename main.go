package main

import (
	"os"

	"github.com/RPW-11/cli-task-runner/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		os.Exit(1)
	}
}
