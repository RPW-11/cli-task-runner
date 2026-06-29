# cli-task-runner

A CLI task runner written in Go that reads a YAML config, resolves task dependencies, and executes tasks concurrently in dependency order.

## Features

- Dependency-aware task execution using topological sort
- Concurrent execution with a fixed worker pool
- Real-time prefixed output per task — stdout in green, stderr in red

## Installation

```bash
git clone <repo-url>
cd cli-task-runner-go
go build -o taskrun .
```

## Configuration

Define tasks in a YAML file:

```yaml
tasks:
  lint:
    cmd: golangci-lint run
  test:
    cmd: go test ./...
    deps: ["lint"]
  build:
    cmd: go build ./...
    deps: ["lint", "test"]
```

Each task has a `cmd` (shell command) and an optional `deps` list of task names that must complete first.

## Usage

```bash
taskrun <config.yaml> [flags]
```

### Flags

| Flag        | Short | Description                              |
|-------------|-------|------------------------------------------|
| `--dry-run` | `-d`  | Print execution order without running    |
| `--graph`   | `-g`  | Print the task dependency graph          |

### Examples

```bash
# Run all tasks defined in example.yaml
taskrun example.yaml

# Preview execution order without running
taskrun example.yaml --dry-run

# Print the dependency graph
taskrun example.yaml --graph
```

## Development

```bash
make build   # lint, test, then build
make test    # run tests
make lint    # run go vet
make run     # build and run with example.yaml
make clean   # remove the binary
```
