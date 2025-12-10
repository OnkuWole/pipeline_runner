package tests

import (
	"testing"

	"github.com/pipeline-runner/pipeline/internal/dag"
	"github.com/pipeline-runner/pipeline/internal/scheduler"
	"github.com/pipeline-runner/pipeline/internal/task"
)

func TestTopologicalSortSimple(t *testing.T) {
	d := dag.NewDAG("test_dag")

	task1 := task.NewTask("task1")
	task1.Command = "echo test1"

	task2 := task.NewTask("task2")
	task2.Command = "echo test2"

	d.AddTask(task1)
	d.AddTask(task2)

	// task2 depends on task1
	d.Dependencies["task2"] = []string{"task1"}

	sched := scheduler.NewScheduler(d)
	order, err := sched.TopologicalSort()

	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 2 {
		t.Errorf("Expected 2 tasks in order, got %d", len(order))
	}

	// task1 should come before task2
	task1Index := -1
	task2Index := -1
	for i, id := range order {
		if id == "task1" {
			task1Index = i
		}
		if id == "task2" {
			task2Index = i
		}
	}

	if task1Index == -1 || task2Index == -1 {
		t.Error("Both tasks should be in the order")
	}

	if task1Index >= task2Index {
		t.Error("task1 should come before task2")
	}
}

func TestTopologicalSortComplex(t *testing.T) {
	d := dag.NewDAG("test_dag")

	// Create a diamond dependency structure
	//     A
	//    / \
	//   B   C
	//    \ /
	//     D

	taskA := task.NewTask("A")
	taskA.Command = "echo A"

	taskB := task.NewTask("B")
	taskB.Command = "echo B"

	taskC := task.NewTask("C")
	taskC.Command = "echo C"

	taskD := task.NewTask("D")
	taskD.Command = "echo D"

	d.AddTask(taskA)
	d.AddTask(taskB)
	d.AddTask(taskC)
	d.AddTask(taskD)

	d.Dependencies["B"] = []string{"A"}
	d.Dependencies["C"] = []string{"A"}
	d.Dependencies["D"] = []string{"B", "C"}

	sched := scheduler.NewScheduler(d)
	order, err := sched.TopologicalSort()

	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 4 {
		t.Errorf("Expected 4 tasks in order, got %d", len(order))
	}

	// Build position map
	pos := make(map[string]int)
	for i, id := range order {
		pos[id] = i
	}

	// Verify ordering constraints
	if pos["A"] >= pos["B"] {
		t.Error("A should come before B")
	}
	if pos["A"] >= pos["C"] {
		t.Error("A should come before C")
	}
	if pos["B"] >= pos["D"] {
		t.Error("B should come before D")
	}
	if pos["C"] >= pos["D"] {
		t.Error("C should come before D")
	}
}

func TestTopologicalSortCycleDetection(t *testing.T) {
	d := dag.NewDAG("test_dag")

	// Create a cycle: A -> B -> C -> A

	taskA := task.NewTask("A")
	taskA.Command = "echo A"

	taskB := task.NewTask("B")
	taskB.Command = "echo B"

	taskC := task.NewTask("C")
	taskC.Command = "echo C"

	d.AddTask(taskA)
	d.AddTask(taskB)
	d.AddTask(taskC)

	d.Dependencies["B"] = []string{"A"}
	d.Dependencies["C"] = []string{"B"}
	d.Dependencies["A"] = []string{"C"} // Creates cycle

	sched := scheduler.NewScheduler(d)
	_, err := sched.TopologicalSort()

	if err == nil {
		t.Error("Expected error for cycle detection")
	}
}

func TestTopologicalSortNoDependencies(t *testing.T) {
	d := dag.NewDAG("test_dag")

	task1 := task.NewTask("task1")
	task1.Command = "echo test1"

	task2 := task.NewTask("task2")
	task2.Command = "echo test2"

	task3 := task.NewTask("task3")
	task3.Command = "echo test3"

	d.AddTask(task1)
	d.AddTask(task2)
	d.AddTask(task3)

	// No dependencies

	sched := scheduler.NewScheduler(d)
	order, err := sched.TopologicalSort()

	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(order) != 3 {
		t.Errorf("Expected 3 tasks in order, got %d", len(order))
	}
}

func TestGetExecutionLevels(t *testing.T) {
	d := dag.NewDAG("test_dag")

	// Create structure:
	//     A
	//    / \
	//   B   C
	//    \ /
	//     D

	taskA := task.NewTask("A")
	taskA.Command = "echo A"

	taskB := task.NewTask("B")
	taskB.Command = "echo B"

	taskC := task.NewTask("C")
	taskC.Command = "echo C"

	taskD := task.NewTask("D")
	taskD.Command = "echo D"

	d.AddTask(taskA)
	d.AddTask(taskB)
	d.AddTask(taskC)
	d.AddTask(taskD)

	d.Dependencies["B"] = []string{"A"}
	d.Dependencies["C"] = []string{"A"}
	d.Dependencies["D"] = []string{"B", "C"}

	sched := scheduler.NewScheduler(d)
	levels, err := sched.GetExecutionLevels()

	if err != nil {
		t.Fatalf("GetExecutionLevels failed: %v", err)
	}

	// Expected levels:
	// Level 0: [A]
	// Level 1: [B, C]
	// Level 2: [D]

	if len(levels) != 3 {
		t.Errorf("Expected 3 levels, got %d", len(levels))
	}

	if len(levels[0]) != 1 || levels[0][0] != "A" {
		t.Errorf("Expected level 0 to be [A], got %v", levels[0])
	}

	if len(levels[1]) != 2 {
		t.Errorf("Expected level 1 to have 2 tasks, got %d", len(levels[1]))
	}

	if len(levels[2]) != 1 || levels[2][0] != "D" {
		t.Errorf("Expected level 2 to be [D], got %v", levels[2])
	}
}

func TestValidateDAG(t *testing.T) {
	d := dag.NewDAG("test_dag")

	task1 := task.NewTask("task1")
	task1.Command = "echo test1"

	task2 := task.NewTask("task2")
	task2.Command = "echo test2"

	d.AddTask(task1)
	d.AddTask(task2)
	d.Dependencies["task2"] = []string{"task1"}

	sched := scheduler.NewScheduler(d)
	err := sched.ValidateDAG()

	if err != nil {
		t.Errorf("ValidateDAG should pass for valid DAG, got error: %v", err)
	}
}

