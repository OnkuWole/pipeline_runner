# Pipeline Runner - Mini Airflow in Go

A lightweight data pipeline orchestrator inspired by Apache Airflow, built entirely in Go. This tool allows you to define, validate, and execute DAGs (Directed Acyclic Graphs) of tasks with dependency management, retry logic, and comprehensive logging.

## Features

- **DAG Definition**: Define pipelines using simple YAML files
- **Task Types**: Support for shell commands and Go functions
- **Dependency Management**: Automatic topological sorting with cycle detection
- **Retry Logic**: Configurable retries with exponential backoff
- **Logging**: Console and file-based logging per task
- **CLI Interface**: Easy-to-use command-line interface
- **Reports**: JSON export of execution results

## Project Structure

```
pipeline_runner/
├── cmd/
│   └── pipeline/
│       └── main.go           # CLI entry point
├── internal/
│   ├── dag/
│   │   ├── dag.go            # DAG data structures
│   │   └── loader.go         # YAML parsing
│   ├── task/
│   │   ├── task.go           # Task definitions
│   │   └── executor.go       # Task execution engine
│   ├── scheduler/
│   │   └── scheduler.go      # Topological sorting
│   └── utils/
│       └── logger.go         # Logging utilities
├── examples/
│   ├── sample_dag.yaml       # Example DAG
│   └── sample_tasks.go       # Example Go tasks
├── tests/
│   ├── dag_test.go
│   ├── scheduler_test.go
│   └── task_test.go
├── go.mod
├── go.sum
└── README.md
```

## Installation

```bash
# Clone the repository
cd pipeline_runner

# Install dependencies
go mod download

# Build the CLI tool
go build -o pipeline ./cmd/pipeline

# Or install globally
go install ./cmd/pipeline
```

## Usage

### Build and Validate a DAG

```bash
./pipeline build examples/sample_dag.yaml
```

### Run a DAG

```bash
./pipeline run examples/sample_dag.yaml
```

### List Tasks in a DAG

```bash
./pipeline list-tasks examples/sample_dag.yaml
```

### Export Execution Report

```bash
./pipeline export-report examples/sample_dag.yaml
```

## DAG Definition

Define your pipeline in YAML format:

```yaml
id: "my_pipeline"
tasks:
  - id: "extract"
    command: "python3 scripts/extract.py"
    retries: 2
    retry_delay: 5
  
  - id: "transform"
    module: "examples/sample_tasks.go:TransformTask"
    retries: 1
    retry_delay: 3
  
  - id: "load"
    command: "python3 scripts/load.py"
    retries: 3
    retry_delay: 10

dependencies:
  transform: ["extract"]
  load: ["transform"]
```

### Task Types

1. **Shell Commands**: Use `command` field to run external programs
2. **Go Functions**: Use `module` field with format `file:FunctionName`

### Task Configuration

- `id`: Unique task identifier (required)
- `command`: Shell command to execute
- `module`: Go function reference (alternative to command)
- `retries`: Number of retry attempts (default: 0)
- `retry_delay`: Seconds between retries (default: 1)

### Dependencies

The `dependencies` map defines task execution order:
```yaml
dependencies:
  task_b: ["task_a"]           # task_b runs after task_a
  task_d: ["task_b", "task_c"] # task_d runs after both b and c
```

## Go Task Functions

Create custom tasks in Go:

```go
package main

import (
    "fmt"
    "github.com/pipeline-runner/pipeline/internal/task"
)

func MyCustomTask(t *task.Task) error {
    fmt.Printf("Running task: %s\n", t.ID)
    // Your task logic here
    return nil
}
```

Register in your DAG YAML:
```yaml
tasks:
  - id: "custom"
    module: "path/to/file.go:MyCustomTask"
```

## Logging

Logs are written to:
- **Console**: Real-time execution logs
- **Files**: `logs/<dag_id>/<task_id>.log`

## Reports

Execution reports are saved to:
- `reports/<dag_id>_report.json`

Report format:
```json
{
  "dag_id": "my_pipeline",
  "start_time": "2024-01-15T10:30:00Z",
  "end_time": "2024-01-15T10:32:15Z",
  "status": "success",
  "tasks": [
    {
      "task_id": "extract",
      "status": "success",
      "attempts": 1,
      "duration_ms": 1250
    }
  ]
}
```

## Testing

Run tests:
```bash
go test ./tests/...
```

Run with verbose output:
```bash
go test -v ./tests/...
```

## Examples

See the `examples/` directory for:
- `sample_dag.yaml`: Complete DAG example
- `sample_tasks.go`: Go task implementations

## Error Handling

- **Cycle Detection**: DAGs with circular dependencies are rejected
- **Missing Dependencies**: References to non-existent tasks fail validation
- **Task Failures**: Failed tasks are retried based on configuration
- **Graceful Degradation**: Errors are logged with full context

## Limitations

- Sequential execution only (no parallel task execution)
- Limited to local execution (no distributed workers)
- Go function tasks require source file access

## Future Enhancements

- Parallel task execution
- Web UI for monitoring
- Database backend for state management
- Docker container tasks
- Scheduled/cron-based execution
- Task output/artifact management

## License

MIT License

## Contributing

Contributions welcome! Please submit issues and pull requests.

