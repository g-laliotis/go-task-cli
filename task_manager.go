package main

import (
	"fmt"
	"time"
)

type TaskManager struct {
	tasks []Task
}

// Add a new task
func (tm *TaskManager) AddTask(title string, dueDate time.Time, priority string) {
	task := Task{
		ID:        len(tm.tasks) + 1,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now(),
		DueDate:   dueDate,
		Priority:  priority,
	}
	tm.tasks = append(tm.tasks, task)
	fmt.Println("✅ Task added:", title)
}

// List tasks with optional filters
func (tm *TaskManager) ListTasks(priority string, dueFilter string) {
	for _, task := range tm.tasks {
		// Filter by priority
		if priority != "" && task.Priority != priority {
			continue
		}

		// Filter by due date
		if dueFilter == "today" && !task.DueDate.IsZero() {
			today := time.Now().Format("2006-01-02")
			if task.DueDate.Format("2006-01-02") != today {
				continue
			}
		}
		if dueFilter == "overdue" && !task.DueDate.IsZero() {
			if task.DueDate.After(time.Now()) {
				continue
			}
		}

		// Display task
		status := "❌"
		if task.Completed {
			status = "✅"
		}
		due := "No due date"
		if !task.DueDate.IsZero() {
			due = task.DueDate.Format("2006-01-02")
		}
		fmt.Printf("[%d] %s (%s) - Priority: %s - Due: %s\n",
			task.ID, task.Title, status, task.Priority, due)
	}
}

// Mark task as completed
func (tm *TaskManager) CompleteTask(id int) {
	for i, task := range tm.tasks {
		if task.ID == id {
			tm.tasks[i].Completed = true
			fmt.Println("🎉 Task completed:", task.Title)
			return
		}
	}
	fmt.Println("⚠️ Task not found")
}
