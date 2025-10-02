package main

import (
	"encoding/json"
	"os"
)

const storageFile = "tasks.json"

// Save tasks to a JSON file
func (tm *TaskManager) Save() error {
	data, err := json.MarshalIndent(tm.tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(storageFile, data, 0644)
}

// Load tasks from JSON file
func (tm *TaskManager) Load() error {
	if _, err := os.Stat(storageFile); os.IsNotExist(err) {
		return nil // no file yet
	}
	data, err := os.ReadFile(storageFile)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &tm.tasks)
}
