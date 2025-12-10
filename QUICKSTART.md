# Pipeline Runner - Quick Start Guide

Get up and running with Pipeline Runner in 5 minutes!

## Installation

### Option 1: Automated Script

```bash
chmod +x scripts/install.sh
./scripts/install.sh
```

### Option 2: Manual Build

```bash
# Download dependencies
go mod download

# Build the binary
go build -o pipeline ./cmd/pipeline

# Verify installation
./pipeline --help
```

## Your First Pipeline

### Step 1: Run Simple Example

```bash
./pipeline run examples/simple_dag.yaml
```

Expected output:
```
════════════════════════════════════════════
  Starting DAG Execution: simple_demo
════════════════════════════════════════════

[1/2] Executing: hello
  ✓ Success (attempt 1, 0.23s)

[2/2] Executing: world
  ✓ Success (attempt 1, 0.19s)

════════════════════════════════════════════
  ✓ DAG Completed Successfully
  Total Duration: 0.45s
════════════════════════════════════════════
```

### Step 2: Validate a DAG

```bash
./pipeline build examples/sample_dag.yaml
```

This will show:
- Task count
- Execution order
- Dependencies
- Validation status

### Step 3: List Tasks

```bash
./pipeline list-tasks examples/sample_dag.yaml
```

## Creating Your First DAG

### 1. Create a YAML File

Create `my_pipeline.yaml`:

```yaml
id: "my_first_pipeline"

tasks:
  - id: "step1"
    command: "echo Starting pipeline..."
    retries: 0
    retry_delay: 1

  - id: "step2"
    command: "echo Processing data..."
    retries: 2
    retry_delay: 3

  - id: "step3"
    command: "echo Pipeline complete!"
    retries: 0
    retry_delay: 1

dependencies:
  step2: ["step1"]
  step3: ["step2"]
```

### 2. Validate It

```bash
./pipeline build my_pipeline.yaml
```

### 3. Run It

```bash
./pipeline run my_pipeline.yaml
```

### 4. Check Logs

```bash
cat logs/my_first_pipeline/step2.log
```

## Using Go Functions as Tasks

### 1. Create Task Functions

Create `my_tasks.go`:

```go
package main

import (
    "fmt"
    "github.com/pipeline-runner/pipeline/internal/task"
)

func init() {
    task.RegisterTaskFunction("MyTask", MyTask)
}

func MyTask(t *task.Task) error {
    fmt.Printf("Running custom task: %s\n", t.ID)
    // Your logic here
    return nil
}

func main() {}
```

### 2. Reference in DAG

```yaml
tasks:
  - id: "custom_task"
    module: "my_tasks.go:MyTask"
    retries: 1
    retry_delay: 2
```

### 3. Build and Run

```bash
go build -o my_tasks my_tasks.go
./pipeline run my_dag.yaml
```

## Advanced Features

### Retry Logic

Tasks automatically retry on failure with exponential backoff:

```yaml
tasks:
  - id: "flaky_task"
    command: "python3 might_fail.py"
    retries: 3          # Try up to 4 times (1 initial + 3 retries)
    retry_delay: 5      # Wait 5s, 10s, 15s between retries
```

### Complex Dependencies

Multiple dependencies (task runs after ALL dependencies complete):

```yaml
dependencies:
  final_task: ["task_a", "task_b", "task_c"]
```

Sequential chain:

```yaml
dependencies:
  task2: ["task1"]
  task3: ["task2"]
  task4: ["task3"]
```

Diamond pattern:

```yaml
dependencies:
  task_b: ["task_a"]
  task_c: ["task_a"]
  task_d: ["task_b", "task_c"]
```

### Export Reports

Generate JSON execution report:

```bash
./pipeline export-report examples/sample_dag.yaml
```

Check the report:

```bash
cat reports/sample_pipeline_report.json
```

Report format:

```json
{
  "dag_id": "sample_pipeline",
  "start_time": "2024-01-15T10:00:00Z",
  "end_time": "2024-01-15T10:02:15Z",
  "status": "success",
  "tasks": [
    {
      "task_id": "extract_data",
      "status": "success",
      "attempts": 1,
      "duration_ms": 1250
    }
  ]
}
```

## Running Tests

```bash
# Run all tests
go test ./tests/...

# Run specific test
go test -run TestTopologicalSort ./tests/

# With coverage
go test -cover ./tests/...

# Verbose output
go test -v ./tests/...
```

## Common Commands

```bash
# Build the CLI
make build

# Run tests
make test

# Format code
make fmt

# Run example
make run-example

# Clean artifacts
make clean

# Install to GOPATH
make install
```

## Example Workflows

### Data Pipeline

```yaml
id: "etl_pipeline"
tasks:
  - id: "extract"
    command: "python3 extract.py"
  - id: "transform"
    command: "python3 transform.py"
  - id: "load"
    command: "python3 load.py"
dependencies:
  transform: ["extract"]
  load: ["transform"]
```

### Machine Learning Pipeline

```yaml
id: "ml_pipeline"
tasks:
  - id: "prepare_data"
    command: "python3 prepare.py"
  - id: "train_model"
    command: "python3 train.py"
    retries: 2
    retry_delay: 10
  - id: "evaluate"
    command: "python3 evaluate.py"
  - id: "deploy"
    command: "python3 deploy.py"
dependencies:
  train_model: ["prepare_data"]
  evaluate: ["train_model"]
  deploy: ["evaluate"]
```

### Multi-Stage Build

```yaml
id: "build_pipeline"
tasks:
  - id: "compile"
    command: "go build ./..."
  - id: "test"
    command: "go test ./..."
  - id: "lint"
    command: "golint ./..."
  - id: "package"
    command: "tar -czf app.tar.gz ."
dependencies:
  test: ["compile"]
  lint: ["compile"]
  package: ["test", "lint"]
```

## Troubleshooting

### Task Fails Immediately

Check the task log:
```bash
cat logs/<dag_id>/<task_id>.log
```

### Cycle Detected Error

Use `build` command to see dependency graph:
```bash
./pipeline build your_dag.yaml
```

### Command Not Found

Ensure commands are in PATH or use absolute paths:
```yaml
command: "/usr/bin/python3 script.py"
```

### Go Function Not Found

Verify function is registered in `init()`:
```go
func init() {
    task.RegisterTaskFunction("FunctionName", FunctionName)
}
```

## Next Steps

1. **Read the Architecture**: See [ARCHITECTURE.md](ARCHITECTURE.md)
2. **Explore Examples**: Check `examples/` directory
3. **Run Sample Pipeline**: Try `examples/sample_dag.yaml`
4. **Create Custom Tasks**: Write Go functions
5. **Contribute**: See [CONTRIBUTING.md](CONTRIBUTING.md)

## Getting Help

- 📖 Read the [README](README.md)
- 🏗️ Check [ARCHITECTURE.md](ARCHITECTURE.md)
- 🤝 See [CONTRIBUTING.md](CONTRIBUTING.md)
- 🐛 Report issues on GitHub
- 💬 Ask questions in Discussions

## Resources

- **Examples**: `examples/` directory
- **Tests**: `tests/` directory for usage patterns
- **Logs**: `logs/<dag_id>/` after execution
- **Reports**: `reports/` after using export-report

---

Happy orchestrating! 🚀

