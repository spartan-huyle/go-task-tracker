package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const tasksFile = "tasks.json"

type Task struct {
	ID          int    `json:"id"`
	Description string `json:"description"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(tasksFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}
	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tasksFile, data, 0644)
}

func nextID(tasks []Task) int {
	maxID := 0
	for _, t := range tasks {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func findTaskIndex(tasks []Task, id int) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}

func now() string {
	return time.Now().Format(time.RFC3339)
}

func showLoading(message string, duration time.Duration) {
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	end := time.After(duration)
	i := 0
	for {
		select {
		case <-end:
			fmt.Printf("\r✓ %s\n", message)
			return
		default:
			fmt.Printf("\r%s %s", frames[i%len(frames)], message)
			time.Sleep(80 * time.Millisecond)
			i++
		}
	}
}

func addTask(description string) error {
	fmt.Println()
	showLoading("Connecting to database...", 800*time.Millisecond)
	showLoading("Validating task data...", 600*time.Millisecond)

	tasks, err := loadTasks()
	if err != nil {
		return fmt.Errorf("loading tasks: %w", err)
	}

	showLoading("Generating task ID...", 500*time.Millisecond)

	task := Task{
		ID:          nextID(tasks),
		Description: description,
		Status:      "todo",
		CreatedAt:   now(),
		UpdatedAt:   now(),
	}
	tasks = append(tasks, task)

	showLoading("Saving task...", 700*time.Millisecond)

	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("saving tasks: %w", err)
	}

	showLoading("Finalizing...", 400*time.Millisecond)
	fmt.Printf("\n🎉 Task added successfully (ID: %d)\n", task.ID)
	return nil
}

func updateTask(id int, description string) error {
	tasks, err := loadTasks()
	if err != nil {
		return fmt.Errorf("loading tasks: %w", err)
	}
	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tasks[idx].Description = description
	tasks[idx].UpdatedAt = now()
	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("saving tasks: %w", err)
	}
	fmt.Printf("Task %d updated successfully\n", id)
	return nil
}

func deleteTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return fmt.Errorf("loading tasks: %w", err)
	}
	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tasks = append(tasks[:idx], tasks[idx+1:]...)
	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("saving tasks: %w", err)
	}
	fmt.Printf("Task %d deleted successfully\n", id)
	return nil
}

func markTask(id int, status string) error {
	tasks, err := loadTasks()
	if err != nil {
		return fmt.Errorf("loading tasks: %w", err)
	}
	idx := findTaskIndex(tasks, id)
	if idx == -1 {
		return fmt.Errorf("task with ID %d not found", id)
	}
	tasks[idx].Status = status
	tasks[idx].UpdatedAt = now()
	if err := saveTasks(tasks); err != nil {
		return fmt.Errorf("saving tasks: %w", err)
	}
	fmt.Printf("Task %d marked as %s\n", id, status)
	return nil
}

func listTasks(filterStatus string) error {
	tasks, err := loadTasks()
	if err != nil {
		return fmt.Errorf("loading tasks: %w", err)
	}

	var filtered []Task
	for _, t := range tasks {
		if filterStatus == "" || t.Status == filterStatus {
			filtered = append(filtered, t)
		}
	}

	if len(filtered) == 0 {
		if filterStatus == "" {
			fmt.Println("No tasks found.")
		} else {
			fmt.Printf("No tasks with status %q found.\n", filterStatus)
		}
		return nil
	}

	for _, t := range filtered {
		fmt.Printf("[%d] %s - %s (created: %s, updated: %s)\n",
			t.ID, t.Description, t.Status, t.CreatedAt, t.UpdatedAt)
	}
	return nil
}

func printUsage() {
	fmt.Println(`Commands:
  add <description>             Add a new task
  update <id> <description>     Update a task's description
  delete <id>                   Delete a task
  mark-in-progress <id>         Mark a task as in-progress
  mark-done <id>                Mark a task as done
  list                          List all tasks
  list done                     List tasks with status "done"
  list todo                     List tasks with status "todo"
  list in-progress              List tasks with status "in-progress"
  help                          Show this help message
  exit                          Exit the program`)
}

func parseID(s string) (int, error) {
	id, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("invalid task ID %q", s)
	}
	return id, nil
}

// parseArgs splits a line into tokens, respecting double-quoted strings.
func parseArgs(line string) []string {
	var args []string
	var current strings.Builder
	inQuote := false

	for _, r := range line {
		switch {
		case r == '"':
			inQuote = !inQuote
		case r == ' ' && !inQuote:
			if current.Len() > 0 {
				args = append(args, current.String())
				current.Reset()
			}
		default:
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		args = append(args, current.String())
	}
	return args
}

func runCommand(args []string) error {
	if len(args) == 0 {
		return nil
	}

	command := args[0]
	args = args[1:]

	switch command {
	case "add":
		if len(args) < 1 {
			return fmt.Errorf("usage: add <description>")
		}
		return addTask(args[0])

	case "update":
		if len(args) < 2 {
			return fmt.Errorf("usage: update <id> <description>")
		}
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		return updateTask(id, args[1])

	case "delete":
		if len(args) < 1 {
			return fmt.Errorf("usage: delete <id>")
		}
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		return deleteTask(id)

	case "mark-in-progress":
		if len(args) < 1 {
			return fmt.Errorf("usage: mark-in-progress <id>")
		}
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		return markTask(id, "in-progress")

	case "mark-done":
		if len(args) < 1 {
			return fmt.Errorf("usage: mark-done <id>")
		}
		id, err := parseID(args[0])
		if err != nil {
			return err
		}
		return markTask(id, "done")

	case "list":
		filterStatus := ""
		if len(args) > 0 {
			filterStatus = args[0]
			if filterStatus != "todo" && filterStatus != "in-progress" && filterStatus != "done" {
				return fmt.Errorf("invalid status %q — use todo, in-progress, or done", filterStatus)
			}
		}
		return listTasks(filterStatus)

	case "help":
		printUsage()
		return nil

	default:
		return fmt.Errorf("unknown command: %s (type \"help\" for usage)", command)
	}
}

func interactive() {
	fmt.Println("Task Tracker — Interactive Mode")
	fmt.Println("Type \"help\" for commands, \"exit\" to quit.")
	fmt.Println()

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("task-tracker> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if line == "exit" || line == "quit" {
			fmt.Println("Bye!")
			return
		}

		args := parseArgs(line)
		if err := runCommand(args); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
	}
}

func main() {
	// No args → interactive mode
	if len(os.Args) < 2 {
		interactive()
		return
	}

	// One-shot mode: run a single command from CLI args
	if err := runCommand(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
