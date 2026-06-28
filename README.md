# cli-task-runner

A CLI task runner written in Go that reads a YAML config, resolves task dependencies, and executes tasks concurrently in dependency order.

## Features

- Dependency-aware task execution using topological sort
- Concurrent execution with a fixed worker pool
- Real-time prefixed output per task — stdout in green, stderr in red

## Configuration

Define tasks in a YAML file:

```yaml
tasks:
  lint:
    cmd: golangci-lint run
    deps: []
  test:
    cmd: go test ./...
    deps: ["lint"]
  build:
    cmd: go build ./...
    deps: ["lint", "test"]
```

Each task has a `cmd` (shell command) and an optional `deps` list of task names that must complete first.

## Usage

> Note: CLI argument support is not yet implemented. The config file path is currently hardcoded.

```bash
go run ./cmd/main.go
```
