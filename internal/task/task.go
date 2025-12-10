package task

import (
	"time"
)

// TaskStatus represents the execution status of a task
type TaskStatus string

const (
	StatusPending TaskStatus = "pending"
	StatusRunning TaskStatus = "running"
	StatusSuccess TaskStatus = "success"
	StatusFailed  TaskStatus = "failed"
)

// Task represents a single unit of work in a DAG
type Task struct {
	ID         string `yaml:"id"`
	Command    string `yaml:"command,omitempty"`
	Module     string `yaml:"module,omitempty"`
	Retries    int    `yaml:"retries"`
	RetryDelay int    `yaml:"retry_delay"` // in seconds
}

// NewTask creates a new task
func NewTask(id string) *Task {
	return &Task{
		ID:         id,
		Retries:    0,
		RetryDelay: 1,
	}
}

// TaskResult represents the result of a task execution
type TaskResult struct {
	TaskID   string
	Status   TaskStatus
	Attempts int
	Duration time.Duration
	Error    string
}

// ExecutionReport represents a full DAG execution report
type ExecutionReport struct {
	DagID     string       `json:"dag_id"`
	StartTime time.Time    `json:"start_time"`
	EndTime   time.Time    `json:"end_time"`
	Status    string       `json:"status"`
	Tasks     []TaskReport `json:"tasks"`
}

// TaskReport represents a task's execution in a report
type TaskReport struct {
	TaskID     string `json:"task_id"`
	Status     string `json:"status"`
	Attempts   int    `json:"attempts"`
	DurationMs int64  `json:"duration_ms"`
	Error      string `json:"error,omitempty"`
}

