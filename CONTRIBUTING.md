# Contributing to Pipeline Runner

Thank you for your interest in contributing to Pipeline Runner! This document provides guidelines and instructions for contributing.

## Table of Contents

- [Code of Conduct](#code-of-conduct)
- [Getting Started](#getting-started)
- [Development Setup](#development-setup)
- [How to Contribute](#how-to-contribute)
- [Coding Standards](#coding-standards)
- [Testing](#testing)
- [Pull Request Process](#pull-request-process)

## Code of Conduct

- Be respectful and inclusive
- Welcome newcomers and help them learn
- Focus on constructive feedback
- Respect differing viewpoints and experiences

## Getting Started

1. **Fork the repository**
2. **Clone your fork**:
   ```bash
   git clone https://github.com/yourusername/pipeline-runner.git
   cd pipeline-runner
   ```
3. **Add upstream remote**:
   ```bash
   git remote add upstream https://github.com/pipeline-runner/pipeline.git
   ```

## Development Setup

### Prerequisites

- Go 1.21 or later
- Git
- Make (optional but recommended)

### Install Dependencies

```bash
go mod download
```

### Build the Project

```bash
make build
# or
go build -o pipeline ./cmd/pipeline
```

### Run Tests

```bash
make test
# or
go test ./tests/...
```

## How to Contribute

### Reporting Bugs

Before creating a bug report, please check existing issues. When creating a bug report, include:

- **Clear title and description**
- **Steps to reproduce**
- **Expected vs actual behavior**
- **Go version and OS**
- **Relevant logs or error messages**

Example:
```markdown
**Title**: Task retry fails with negative delay

**Description**: When a task has retry_delay: 0, the retry logic 
fails with a panic.

**Steps to Reproduce**:
1. Create DAG with task having retry_delay: 0
2. Run pipeline
3. Observe panic

**Expected**: Should use default delay of 1 second
**Actual**: Panic with "invalid duration"

**Environment**:
- Go 1.21.0
- Linux Ubuntu 22.04
```

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion:

- **Use a clear title**
- **Provide detailed description**
- **Explain why this would be useful**
- **Provide examples if applicable**

### Contributing Code

1. **Create a branch**:
   ```bash
   git checkout -b feature/your-feature-name
   ```

2. **Make your changes**

3. **Add tests** for new functionality

4. **Run tests**:
   ```bash
   make test
   ```

5. **Format code**:
   ```bash
   make fmt
   ```

6. **Run linter**:
   ```bash
   make vet
   ```

7. **Commit changes**:
   ```bash
   git commit -m "Add feature: your feature description"
   ```

8. **Push to your fork**:
   ```bash
   git push origin feature/your-feature-name
   ```

9. **Create Pull Request**

## Coding Standards

### Go Style Guide

Follow the [Effective Go](https://golang.org/doc/effective_go.html) guidelines and:

- Use `gofmt` for formatting
- Follow Go naming conventions
- Write clear, self-documenting code
- Add comments for exported functions and types
- Keep functions focused and small

### Example

```go
// Good
// CalculateTotal computes the total price including tax
func CalculateTotal(price float64, taxRate float64) float64 {
    return price * (1 + taxRate)
}

// Bad - no comment, unclear naming
func calc(p, t float64) float64 {
    return p * (1 + t)
}
```

### File Organization

- Group related functionality
- Keep files under 500 lines when possible
- Use internal packages for private code
- Export only what's necessary

### Error Handling

```go
// Good
result, err := DoSomething()
if err != nil {
    return fmt.Errorf("failed to do something: %w", err)
}

// Bad - swallowing errors
result, _ := DoSomething()
```

## Testing

### Writing Tests

- Test files should be named `*_test.go`
- Place tests in `tests/` directory or alongside source
- Use table-driven tests when appropriate
- Aim for >70% coverage on new code

### Example Test

```go
func TestTaskValidation(t *testing.T) {
    tests := []struct {
        name    string
        task    *Task
        wantErr bool
    }{
        {
            name: "valid task",
            task: &Task{ID: "test", Command: "echo test"},
            wantErr: false,
        },
        {
            name: "invalid task - no ID",
            task: &Task{Command: "echo test"},
            wantErr: true,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.task.Validate()
            if (err != nil) != tt.wantErr {
                t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

### Running Tests

```bash
# All tests
go test ./tests/...

# With coverage
go test -cover ./tests/...

# Verbose
go test -v ./tests/...

# Specific test
go test -run TestTaskValidation ./tests/...
```

## Pull Request Process

### Before Submitting

- [ ] Code compiles without errors
- [ ] All tests pass
- [ ] Code is formatted (`make fmt`)
- [ ] No linter warnings (`make vet`)
- [ ] Documentation updated if needed
- [ ] CHANGELOG updated (if applicable)

### PR Description Template

```markdown
## Description
Brief description of changes

## Type of Change
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

## Testing
Describe testing performed

## Checklist
- [ ] Tests added/updated
- [ ] Documentation updated
- [ ] No linter errors
```

### Review Process

1. Maintainer reviews your PR
2. Address feedback if requested
3. Once approved, PR will be merged
4. Your contribution will be credited

## Project Structure

```
pipeline_runner/
├── cmd/              # CLI commands
├── internal/         # Private application code
│   ├── dag/         # DAG definitions
│   ├── task/        # Task execution
│   ├── scheduler/   # Scheduling logic
│   └── utils/       # Utilities
├── examples/        # Example DAGs and tasks
├── tests/           # Test files
└── scripts/         # Helper scripts
```

## Areas to Contribute

### Easy Picks (Good First Issues)

- Documentation improvements
- Additional example DAGs
- Test coverage improvements
- Error message improvements

### Medium Complexity

- New CLI commands
- Task execution improvements
- Enhanced logging features
- Configuration options

### Advanced

- Parallel task execution
- Web UI development
- Database backend
- Distributed execution
- Plugin system

## Getting Help

- **Questions**: Open a GitHub issue with the "question" label
- **Discussions**: Use GitHub Discussions
- **Bugs**: Open an issue with reproduction steps

## Recognition

Contributors will be:
- Listed in CONTRIBUTORS.md
- Mentioned in release notes
- Credited in commit history

## License

By contributing, you agree that your contributions will be licensed under the same license as the project (MIT License).

---

Thank you for contributing to Pipeline Runner! 🚀

