package main

import "time"

// Task represents a single to-do item
type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
	DueDate   time.Time `json:"due_date,omitempty"`
	Priority  string    `json:"priority,omitempty"` // low, medium, high
}
