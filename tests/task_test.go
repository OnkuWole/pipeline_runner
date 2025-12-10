package tests

import (
	"testing"

	"github.com/pipeline-runner/pipeline/internal/task"
)

func TestNewTask(t *testing.T) {
	tsk := task.NewTask("test_task")

	if tsk.ID != "test_task" {
		t.Errorf("Expected task ID 'test_task', got '%s'", tsk.ID)
	}

	if tsk.Retries != 0 {
		t.Errorf("Expected 0 retries by default, got %d", tsk.Retries)
	}

	if tsk.RetryDelay != 1 {
		t.Errorf("Expected retry delay of 1 by default, got %d", tsk.RetryDelay)
	}
}

func TestTaskRegistration(t *testing.T) {
	// Register a test function
	testFunc := func(tsk *task.Task) error {
		return nil
	}

	task.RegisterTaskFunction("TestFunc", testFunc)

	// Retrieve it
	fn, exists := task.GetTaskFunction("TestFunc")

	if !exists {
		t.Error("Expected task function to be registered")
	}

	if fn == nil {
		t.Error("Expected non-nil function")
	}
}

func TestTaskFunctionNotFound(t *testing.T) {
	_, exists := task.GetTaskFunction("NonExistentFunction")

	if exists {
		t.Error("Should not find non-existent function")
	}
}

func TestTaskResultStructure(t *testing.T) {
	result := task.TaskResult{
		TaskID:   "test_task",
		Status:   task.StatusSuccess,
		Attempts: 1,
	}

	if result.TaskID != "test_task" {
		t.Errorf("Expected task ID 'test_task', got '%s'", result.TaskID)
	}

	if result.Status != task.StatusSuccess {
		t.Errorf("Expected status 'success', got '%s'", result.Status)
	}

	if result.Attempts != 1 {
		t.Errorf("Expected 1 attempt, got %d", result.Attempts)
	}
}

func TestTaskStatus(t *testing.T) {
	statuses := []task.TaskStatus{
		task.StatusPending,
		task.StatusRunning,
		task.StatusSuccess,
		task.StatusFailed,
	}

	expected := []string{"pending", "running", "success", "failed"}

	for i, status := range statuses {
		if string(status) != expected[i] {
			t.Errorf("Expected status '%s', got '%s'", expected[i], status)
		}
	}
}

