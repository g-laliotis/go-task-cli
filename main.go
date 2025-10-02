package main

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

func main() {
	tm := TaskManager{}

	// Load tasks from file
	err := tm.Load()
	if err != nil {
		fmt.Println("⚠️ Error loading tasks:", err)
	}

	if len(os.Args) < 2 {
		printUsage()
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go-task-cli add <title> [-due YYYY-MM-DD] [-p low|medium|high]")
			return
		}

		title := os.Args[2]
		var dueDate time.Time
		priority := "medium" // default

		// parse optional flags
		for i := 3; i < len(os.Args); i++ {
			if os.Args[i] == "-due" && i+1 < len(os.Args) {
				parsedDate, err := time.Parse("2006-01-02", os.Args[i+1])
				if err == nil {
					dueDate = parsedDate
				}
				i++
			} else if os.Args[i] == "-p" && i+1 < len(os.Args) {
				priority = os.Args[i+1]
				i++
			}
		}

		tm.AddTask(title, dueDate, priority)
		tm.Save()

	case "list":
		var priority string
		var dueFilter string

		for i := 2; i < len(os.Args); i++ {
			if os.Args[i] == "-p" && i+1 < len(os.Args) {
				priority = os.Args[i+1]
				i++
			} else if os.Args[i] == "-due" && i+1 < len(os.Args) {
				dueFilter = os.Args[i+1] // today | overdue
				i++
			}
		}

		tm.ListTasks(priority, dueFilter)

	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Usage: go-task-cli done <task id>")
			return
		}
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("Invalid task ID")
			return
		}
		tm.CompleteTask(id)
		tm.Save()

	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  go-task-cli add <title> [-due YYYY-MM-DD] [-p low|medium|high]")
	fmt.Println("  go-task-cli list [-p low|medium|high] [-due today|overdue]")
	fmt.Println("  go-task-cli done <task id>")
}
