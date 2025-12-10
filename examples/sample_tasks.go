package main

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/pipeline-runner/pipeline/internal/task"
)

// init registers all task functions
func init() {
	task.RegisterTaskFunction("TransformTask", TransformTask)
	task.RegisterTaskFunction("ReportTask", ReportTask)
	task.RegisterTaskFunction("CleanupTask", CleanupTask)
	task.RegisterTaskFunction("AnalyticsTask", AnalyticsTask)
}

// TransformTask performs data transformation
func TransformTask(t *task.Task) error {
	fmt.Printf("Starting data transformation for task: %s\n", t.ID)

	// Simulate processing time
	time.Sleep(2 * time.Second)

	// Simulate transformation steps
	steps := []string{
		"Parsing input data",
		"Applying business rules",
		"Normalizing values",
		"Aggregating results",
		"Writing transformed data",
	}

	for i, step := range steps {
		fmt.Printf("  [%d/%d] %s...\n", i+1, len(steps), step)
		time.Sleep(300 * time.Millisecond)
	}

	fmt.Println("Data transformation completed successfully")
	return nil
}

// ReportTask generates a report
func ReportTask(t *task.Task) error {
	fmt.Printf("Generating report for task: %s\n", t.ID)

	// Simulate report generation
	time.Sleep(1 * time.Second)

	// Generate mock statistics
	rand.Seed(time.Now().UnixNano())
	stats := map[string]int{
		"Records Processed": rand.Intn(10000) + 1000,
		"Records Valid":     rand.Intn(9000) + 900,
		"Records Invalid":   rand.Intn(100) + 10,
		"Processing Time":   rand.Intn(300) + 60,
	}

	fmt.Println("\n=== Report Summary ===")
	for key, value := range stats {
		fmt.Printf("  %s: %d\n", key, value)
	}
	fmt.Println("======================\n")

	fmt.Println("Report generated successfully")
	return nil
}

// CleanupTask performs cleanup operations
func CleanupTask(t *task.Task) error {
	fmt.Printf("Running cleanup for task: %s\n", t.ID)

	// Simulate cleanup
	cleanupItems := []string{
		"Temporary files",
		"Cache entries",
		"Staging data",
		"Log archives",
	}

	for _, item := range cleanupItems {
		fmt.Printf("  Cleaning up: %s\n", item)
		time.Sleep(200 * time.Millisecond)
	}

	fmt.Println("Cleanup completed successfully")
	return nil
}

// AnalyticsTask performs analytics calculations
func AnalyticsTask(t *task.Task) error {
	fmt.Printf("Running analytics for task: %s\n", t.ID)

	// Simulate analytics processing
	time.Sleep(1500 * time.Millisecond)

	metrics := []string{
		"Computing averages",
		"Calculating percentiles",
		"Generating trends",
		"Building insights",
	}

	for i, metric := range metrics {
		fmt.Printf("  [%d/%d] %s...\n", i+1, len(metrics), metric)
		time.Sleep(400 * time.Millisecond)
	}

	fmt.Println("Analytics completed successfully")
	return nil
}

// main is here to allow this file to be compiled if needed
func main() {
	fmt.Println("This file contains task implementations.")
	fmt.Println("Use it with the pipeline CLI tool.")
}

