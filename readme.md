# Go CLI Task Manager

A simple, terminal-based task manager written in **Go**.  
Add, track, complete, and filter tasks with priorities and due dates — all from your command line.  

---

## Table of Contents
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Installation](#installation)
  - [Clone the repository](#clone-the-repository)
  - [Build the binary](#build-the-binary)
  - [Run the program](#run-the-program)
- [Usage](#usage)
  - [Add a task](#add-a-task)
  - [List tasks](#list-tasks)
  - [Complete a task](#complete-a-task)
- [Examples](#examples)
- [Project Structure](#project-structure)
- [Testing](#testing)
- [Future Improvements](#future-improvements)
- [License](#license)

---

## Features
- Add tasks with a **title**, optional **due date**, and **priority** (low, medium, high)
- List tasks with optional filters by **priority** or **due date** (`today`, `overdue`)
- Mark tasks as completed
- Persistent storage using a **JSON file** (`tasks.json`)
- CLI interface with simple and intuitive commands
- Fully tested with Go's `testing` package

---

## Tech Stack
- **Language:** Go  
- **Persistence:** JSON (lightweight and portable)  
- **Testing:** Go `testing` package  
- **CLI Parsing:** Standard Go `os.Args`  

---

## Installation

### Clone the repository
```bash
git clone https://github.com/g-laliotis/Go-CLI-Task-Manager.git
cd go-task-cli
```
### Build the binary
```bash
go build -o go-task-cli
```
### Run the program
```bash
./go-task-cli
```
---

### Usage

### Add a task
- ./go-task-cli add "Task title" -due YYYY-MM-DD -p low|medium|high
### List tasks
```bash
./go-task-cli list
./go-task-cli list -p high         # Filter by priority
./go-task-cli list -due today      # Filter tasks due today
./go-task-cli list -due overdue    # Filter overdue tasks
```
### Complete a task
```bash
./go-task-cli done <task-id>
```
---

### Examples
# Add tasks
```bash
./go-task-cli add "Finish GitHub portfolio" -due 2025-10-05 -p high
./go-task-cli add "Clean apartment" -p low
```
# List all tasks
```bash
./go-task-cli list
```
# List high-priority tasks
```bash
./go-task-cli list -p high
```
# Complete a task
```bash
./go-task-cli done 1
Example output:
[1] Finish GitHub portfolio (❌) - Priority: high - Due: 2025-10-05
[2] Clean apartment (❌) - Priority: low - Due: No due date
```
---

### Project Structure
```bash
go-task-cli/
├── main.go             # CLI entry point
├── task.go             # Task struct definition
├── task_manager.go     # Task operations (add, list, complete)
├── storage.go          # JSON persistence (load/save)
└── task_manager_test.go # Unit tests
```
 ---

### Testing
```bash
Run unit tests with:
go test -v

Covers:
Adding tasks
Completing tasks
Filtering tasks by priority and due date
```
--- 

### Future Improvements
- Support recurring tasks
- Add colored terminal output for better visibility
- Optional TUI (Text User Interface)
- Migrate from JSON to SQLite or BoltDB for more scalable storage

---

### License
This project is licensed under the MIT License. See LICENSE for details.