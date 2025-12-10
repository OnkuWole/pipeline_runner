package scheduler

import (
	"fmt"

	"github.com/pipeline-runner/pipeline/internal/dag"
)

// Scheduler handles task scheduling and ordering
type Scheduler struct {
	dag *dag.DAG
}

// NewScheduler creates a new scheduler
func NewScheduler(d *dag.DAG) *Scheduler {
	return &Scheduler{
		dag: d,
	}
}

// TopologicalSort performs topological sorting on the DAG
// Returns an ordered list of task IDs or an error if a cycle is detected
func (s *Scheduler) TopologicalSort() ([]string, error) {
	taskIDs := s.dag.GetTaskIDs()
	dependencies := s.dag.GetDependencies()

	// Build in-degree map
	inDegree := make(map[string]int)
	for _, id := range taskIDs {
		inDegree[id] = 0
	}

	// Build adjacency list (reverse direction for easier processing)
	adjList := make(map[string][]string)
	for _, id := range taskIDs {
		adjList[id] = []string{}
	}

	// Count in-degrees
	for taskID, deps := range dependencies {
		inDegree[taskID] = len(deps)
		for _, dep := range deps {
			adjList[dep] = append(adjList[dep], taskID)
		}
	}

	// Kahn's algorithm for topological sorting
	queue := []string{}
	for _, id := range taskIDs {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}

	result := []string{}
	for len(queue) > 0 {
		// Dequeue
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Process neighbors
		for _, neighbor := range adjList[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	// Check for cycles
	if len(result) != len(taskIDs) {
		return nil, fmt.Errorf("cycle detected in DAG")
	}

	return result, nil
}

// ValidateDAG checks if the DAG is valid (no cycles)
func (s *Scheduler) ValidateDAG() error {
	_, err := s.TopologicalSort()
	return err
}

// GetExecutionLevels returns tasks grouped by execution level
// Tasks in the same level can theoretically run in parallel
func (s *Scheduler) GetExecutionLevels() ([][]string, error) {
	taskIDs := s.dag.GetTaskIDs()
	dependencies := s.dag.GetDependencies()

	// Build in-degree map
	inDegree := make(map[string]int)
	for _, id := range taskIDs {
		inDegree[id] = 0
	}

	// Build adjacency list
	adjList := make(map[string][]string)
	for _, id := range taskIDs {
		adjList[id] = []string{}
	}

	for taskID, deps := range dependencies {
		inDegree[taskID] = len(deps)
		for _, dep := range deps {
			adjList[dep] = append(adjList[dep], taskID)
		}
	}

	levels := [][]string{}
	processed := 0

	for processed < len(taskIDs) {
		currentLevel := []string{}

		for _, id := range taskIDs {
			if inDegree[id] == 0 {
				currentLevel = append(currentLevel, id)
			}
		}

		if len(currentLevel) == 0 {
			return nil, fmt.Errorf("cycle detected in DAG")
		}

		// Process current level
		for _, id := range currentLevel {
			inDegree[id] = -1 // Mark as processed
			for _, neighbor := range adjList[id] {
				inDegree[neighbor]--
			}
		}

		levels = append(levels, currentLevel)
		processed += len(currentLevel)
	}

	return levels, nil
}

