package tests

import (
	"os"
	"testing"

	"github.com/pipeline-runner/pipeline/internal/dag"
	"github.com/pipeline-runner/pipeline/internal/task"
)

func TestNewDAG(t *testing.T) {
	d := dag.NewDAG("test_dag")

	if d.ID != "test_dag" {
		t.Errorf("Expected DAG ID 'test_dag', got '%s'", d.ID)
	}

	if len(d.Tasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(d.Tasks))
	}
}

func TestAddTask(t *testing.T) {
	d := dag.NewDAG("test_dag")
	task1 := task.NewTask("task1")
	task1.Command = "echo test"

	d.AddTask(task1)

	if len(d.Tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(d.Tasks))
	}

	if d.Tasks[0].ID != "task1" {
		t.Errorf("Expected task ID 'task1', got '%s'", d.Tasks[0].ID)
	}
}

func TestGetTask(t *testing.T) {
	d := dag.NewDAG("test_dag")
	task1 := task.NewTask("task1")
	task1.Command = "echo test"
	d.AddTask(task1)

	retrieved := d.GetTask("task1")
	if retrieved == nil {
		t.Error("Expected to retrieve task, got nil")
	}

	if retrieved.ID != "task1" {
		t.Errorf("Expected task ID 'task1', got '%s'", retrieved.ID)
	}

	notFound := d.GetTask("nonexistent")
	if notFound != nil {
		t.Error("Expected nil for non-existent task")
	}
}

func TestValidateEmptyID(t *testing.T) {
	d := dag.NewDAG("")
	task1 := task.NewTask("task1")
	task1.Command = "echo test"
	d.AddTask(task1)

	err := d.Validate()
	if err == nil {
		t.Error("Expected validation error for empty DAG ID")
	}
}

func TestValidateNoTasks(t *testing.T) {
	d := dag.NewDAG("test_dag")

	err := d.Validate()
	if err == nil {
		t.Error("Expected validation error for DAG with no tasks")
	}
}

func TestValidateDuplicateTaskIDs(t *testing.T) {
	d := dag.NewDAG("test_dag")
	task1 := task.NewTask("task1")
	task1.Command = "echo test1"
	task2 := task.NewTask("task1") // Duplicate ID
	task2.Command = "echo test2"

	d.AddTask(task1)
	d.AddTask(task2)

	err := d.Validate()
	if err == nil {
		t.Error("Expected validation error for duplicate task IDs")
	}
}

func TestValidateTaskWithoutCommandOrModule(t *testing.T) {
	d := dag.NewDAG("test_dag")
	task1 := task.NewTask("task1")
	// No command or module set

	d.AddTask(task1)

	err := d.Validate()
	if err == nil {
		t.Error("Expected validation error for task without command or module")
	}
}

func TestValidateInvalidDependency(t *testing.T) {
	d := dag.NewDAG("test_dag")
	task1 := task.NewTask("task1")
	task1.Command = "echo test"
	d.AddTask(task1)

	// Add dependency on non-existent task
	d.Dependencies["task1"] = []string{"nonexistent"}

	err := d.Validate()
	if err == nil {
		t.Error("Expected validation error for invalid dependency")
	}
}

func TestLoadFromYAML(t *testing.T) {
	// Create a temporary YAML file
	yamlContent := `id: "test_dag"
tasks:
  - id: "task1"
    command: "echo test"
    retries: 2
    retry_delay: 5
dependencies:
  task1: []
`

	tmpFile, err := os.CreateTemp("", "test_dag_*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(yamlContent); err != nil {
		t.Fatalf("Failed to write to temp file: %v", err)
	}
	tmpFile.Close()

	// Load DAG
	d, err := dag.LoadFromYAML(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load DAG: %v", err)
	}

	if d.ID != "test_dag" {
		t.Errorf("Expected DAG ID 'test_dag', got '%s'", d.ID)
	}

	if len(d.Tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(d.Tasks))
	}

	if d.Tasks[0].Retries != 2 {
		t.Errorf("Expected 2 retries, got %d", d.Tasks[0].Retries)
	}
}

func TestGetTaskIDs(t *testing.T) {
	d := dag.NewDAG("test_dag")

	task1 := task.NewTask("task1")
	task1.Command = "echo test1"

	task2 := task.NewTask("task2")
	task2.Command = "echo test2"

	d.AddTask(task1)
	d.AddTask(task2)

	ids := d.GetTaskIDs()

	if len(ids) != 2 {
		t.Errorf("Expected 2 task IDs, got %d", len(ids))
	}

	// Check that both IDs are present
	found := map[string]bool{"task1": false, "task2": false}
	for _, id := range ids {
		found[id] = true
	}

	for id, isFound := range found {
		if !isFound {
			t.Errorf("Expected to find task ID '%s'", id)
		}
	}
}

