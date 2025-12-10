package dag

import (
	"fmt"

	"github.com/pipeline-runner/pipeline/internal/task"
)

// DAG represents a Directed Acyclic Graph of tasks
type DAG struct {
	ID           string              `yaml:"id"`
	Tasks        []*task.Task        `yaml:"tasks"`
	Dependencies map[string][]string `yaml:"dependencies"`
}

// NewDAG creates a new DAG instance
func NewDAG(id string) *DAG {
	return &DAG{
		ID:           id,
		Tasks:        []*task.Task{},
		Dependencies: make(map[string][]string),
	}
}

// AddTask adds a task to the DAG
func (d *DAG) AddTask(t *task.Task) {
	d.Tasks = append(d.Tasks, t)
}

// GetTask retrieves a task by ID
func (d *DAG) GetTask(id string) *task.Task {
	for _, t := range d.Tasks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Validate performs validation checks on the DAG
func (d *DAG) Validate() error {
	if d.ID == "" {
		return fmt.Errorf("DAG ID cannot be empty")
	}

	if len(d.Tasks) == 0 {
		return fmt.Errorf("DAG must contain at least one task")
	}

	// Check for duplicate task IDs
	taskIDs := make(map[string]bool)
	for _, t := range d.Tasks {
		if t.ID == "" {
			return fmt.Errorf("task ID cannot be empty")
		}
		if taskIDs[t.ID] {
			return fmt.Errorf("duplicate task ID: %s", t.ID)
		}
		taskIDs[t.ID] = true

		// Validate task has either command or module
		if t.Command == "" && t.Module == "" {
			return fmt.Errorf("task %s must have either 'command' or 'module' defined", t.ID)
		}
		if t.Command != "" && t.Module != "" {
			return fmt.Errorf("task %s cannot have both 'command' and 'module' defined", t.ID)
		}
	}

	// Validate dependencies reference existing tasks
	for taskID, deps := range d.Dependencies {
		if !taskIDs[taskID] {
			return fmt.Errorf("dependency references non-existent task: %s", taskID)
		}
		for _, dep := range deps {
			if !taskIDs[dep] {
				return fmt.Errorf("task %s depends on non-existent task: %s", taskID, dep)
			}
		}
	}

	return nil
}

// GetTaskIDs returns a list of all task IDs
func (d *DAG) GetTaskIDs() []string {
	ids := make([]string, len(d.Tasks))
	for i, t := range d.Tasks {
		ids[i] = t.ID
	}
	return ids
}

// GetDependencies returns the dependency map
func (d *DAG) GetDependencies() map[string][]string {
	return d.Dependencies
}

