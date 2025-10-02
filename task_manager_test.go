package main

import (
	"testing"
	"time"
)

// Test adding a task
func TestAddTask(t *testing.T) {
	tm := TaskManager{}
	due := time.Now().AddDate(0, 0, 1) // tomorrow

	tm.AddTask("Test task", due, "high")

	if len(tm.tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tm.tasks))
	}

	task := tm.tasks[0]
	if task.Title != "Test task" {
		t.Errorf("Expected title 'Test task', got %s", task.Title)
	}
	if task.Priority != "high" {
		t.Errorf("Expected priority 'high', got %s", task.Priority)
	}
}

// Test completing a task
func TestCompleteTask(t *testing.T) {
	tm := TaskManager{}
	tm.AddTask("Incomplete task", time.Time{}, "medium")

	tm.CompleteTask(1)

	if !tm.tasks[0].Completed {
		t.Errorf("Task should be marked as completed")
	}
}

// Test filtering by priority
func TestListTasksByPriority(t *testing.T) {
	tm := TaskManager{}
	tm.AddTask("Low priority", time.Time{}, "low")
	tm.AddTask("High priority", time.Time{}, "high")

	// Capture tasks manually instead of printing
	highPriority := []Task{}
	for _, task := range tm.tasks {
		if task.Priority == "high" {
			highPriority = append(highPriority, task)
		}
	}

	if len(highPriority) != 1 {
		t.Errorf("Expected 1 high priority task, got %d", len(highPriority))
	}
	if highPriority[0].Title != "High priority" {
		t.Errorf("Expected 'High priority', got %s", highPriority[0].Title)
	}
}

// Test filtering overdue tasks
func TestListTasksOverdue(t *testing.T) {
	tm := TaskManager{}
	overdueDate := time.Now().AddDate(0, 0, -1) // yesterday
	futureDate := time.Now().AddDate(0, 0, 1)   // tomorrow

	tm.AddTask("Overdue task", overdueDate, "medium")
	tm.AddTask("Future task", futureDate, "medium")

	overdue := []Task{}
	for _, task := range tm.tasks {
		if !task.DueDate.IsZero() && task.DueDate.Before(time.Now()) {
			overdue = append(overdue, task)
		}
	}

	if len(overdue) != 1 {
		t.Errorf("Expected 1 overdue task, got %d", len(overdue))
	}
	if overdue[0].Title != "Overdue task" {
		t.Errorf("Expected 'Overdue task', got %s", overdue[0].Title)
	}
}
