# Task Tracker

A command-line task tracker written in Go. Tasks are stored locally in a JSON file (`tasks.json`).

See more: https://roadmap.sh/projects/task-tracker

## Features

- Add, update, and delete tasks
- Mark tasks as `todo`, `in-progress`, or `done`
- List all tasks or filter by status
- Interactive mode and one-shot CLI mode

## Build

```sh
go build -o task-tracker main.go
```

## Usage

### Interactive mode

Run without arguments to enter interactive mode:

```sh
./task-tracker
```

### One-shot mode

Pass a command directly as arguments:

```sh
./task-tracker add "Buy groceries"
./task-tracker list
./task-tracker mark-done 1
```

### Commands

| Command | Description |
|---|---|
| `add <description>` | Add a new task |
| `update <id> <description>` | Update a task's description |
| `delete <id>` | Delete a task |
| `mark-in-progress <id>` | Mark a task as in-progress |
| `mark-done <id>` | Mark a task as done |
| `list` | List all tasks |
| `list <status>` | List tasks filtered by status (`todo`, `in-progress`, `done`) |
| `help` | Show help message |
| `exit` | Exit interactive mode |

## Data Storage

Tasks are persisted to `tasks.json` in the current working directory.
