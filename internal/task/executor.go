package task

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/pipeline-runner/pipeline/internal/utils"
)

// Executor executes tasks
type Executor struct {
	dagID      string
	logger     *utils.Logger
	taskLogger *utils.Logger
}

// NewExecutor creates a new executor
func NewExecutor(dagID string, logger *utils.Logger) *Executor {
	return &Executor{
		dagID:  dagID,
		logger: logger,
	}
}

// Execute runs a task with retry logic
func (e *Executor) Execute(task *Task) TaskResult {
	result := TaskResult{
		TaskID:   task.ID,
		Status:   StatusPending,
		Attempts: 0,
	}

	// Setup task logging
	logDir := filepath.Join("logs", e.dagID)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		result.Status = StatusFailed
		result.Error = fmt.Sprintf("failed to create log directory: %v", err)
		return result
	}

	logFile := filepath.Join(logDir, fmt.Sprintf("%s.log", task.ID))
	e.taskLogger = utils.NewFileLogger(logFile, task.ID, utils.INFO)

	e.logger.Info("Starting task: %s", task.ID)
	e.taskLogger.Info("Task started: %s", task.ID)

	startTime := time.Now()
	maxAttempts := task.Retries + 1

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		result.Attempts = attempt
		result.Status = StatusRunning

		e.logger.Info("  Attempt %d/%d", attempt, maxAttempts)
		e.taskLogger.Info("Attempt %d/%d", attempt, maxAttempts)

		var err error
		if task.Command != "" {
			err = e.executeCommand(task)
		} else if task.Module != "" {
			err = e.executeModule(task)
		} else {
			err = fmt.Errorf("task has no command or module defined")
		}

		if err == nil {
			result.Status = StatusSuccess
			result.Duration = time.Since(startTime)
			e.logger.Info("  Task succeeded: %s", task.ID)
			e.taskLogger.Info("Task succeeded")
			return result
		}

		e.logger.Warn("  Attempt %d failed: %v", attempt, err)
		e.taskLogger.Error("Attempt %d failed: %v", attempt, err)

		result.Error = err.Error()

		// Sleep before retry (except on last attempt)
		if attempt < maxAttempts {
			delay := time.Duration(task.RetryDelay) * time.Second
			// Simple exponential backoff
			if attempt > 1 {
				delay = delay * time.Duration(attempt)
			}
			e.logger.Info("  Retrying in %v...", delay)
			e.taskLogger.Info("Retrying in %v...", delay)
			time.Sleep(delay)
		}
	}

	result.Status = StatusFailed
	result.Duration = time.Since(startTime)
	e.logger.Error("Task failed after %d attempts: %s", result.Attempts, task.ID)
	e.taskLogger.Error("Task failed after %d attempts", result.Attempts)

	return result
}

// executeCommand runs a shell command
func (e *Executor) executeCommand(task *Task) error {
	e.taskLogger.Info("Executing command: %s", task.Command)

	// Parse command
	parts := strings.Fields(task.Command)
	if len(parts) == 0 {
		return fmt.Errorf("empty command")
	}

	cmd := exec.Command(parts[0], parts[1:]...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	// Log output
	if stdout.Len() > 0 {
		e.taskLogger.Info("STDOUT:\n%s", stdout.String())
	}
	if stderr.Len() > 0 {
		e.taskLogger.Warn("STDERR:\n%s", stderr.String())
	}

	if err != nil {
		return fmt.Errorf("command failed: %w", err)
	}

	return nil
}

// executeModule runs a Go function
func (e *Executor) executeModule(task *Task) error {
	e.taskLogger.Info("Executing module: %s", task.Module)

	// Parse module string: "file.go:FunctionName"
	parts := strings.Split(task.Module, ":")
	if len(parts) != 2 {
		return fmt.Errorf("invalid module format, expected 'file.go:FunctionName'")
	}

	// For this implementation, we'll use a task registry pattern
	// In a real-world scenario, you might use plugins or dynamic loading
	fn, exists := GetTaskFunction(parts[1])
	if !exists {
		return fmt.Errorf("task function not found: %s", parts[1])
	}

	// Execute the function
	if err := fn(task); err != nil {
		return fmt.Errorf("module execution failed: %w", err)
	}

	e.taskLogger.Info("Module executed successfully")
	return nil
}

// TaskFunction is a function signature for Go task functions
type TaskFunction func(*Task) error

// Task registry
var taskRegistry = make(map[string]TaskFunction)

// RegisterTaskFunction registers a Go function as a task
func RegisterTaskFunction(name string, fn TaskFunction) {
	taskRegistry[name] = fn
}

// GetTaskFunction retrieves a registered task function
func GetTaskFunction(name string) (TaskFunction, bool) {
	fn, exists := taskRegistry[name]
	return fn, exists
}

