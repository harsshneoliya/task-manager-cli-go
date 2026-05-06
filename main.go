package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var tasks []Task

const fileName = "tasks.json"

func loadTasks() {
	data, err := os.ReadFile(fileName)

	if err != nil {
		if os.IsNotExist(err) {
			return
		}

		fmt.Println("Error reading file:", err)
		return
	}

	err = json.Unmarshal(data, &tasks)

	if err != nil {
		fmt.Println("Error parsing JSON:", err)
	}
}

func saveTasks() {
	data, err := json.MarshalIndent(tasks, "", "  ")

	if err != nil {
		fmt.Println("Error converting to JSON:", err)
		return
	}

	err = os.WriteFile(fileName, data, 0644)

	if err != nil {
		fmt.Println("Error saving file:", err)
	}
}

func addTask(name string) {
	id := 1

	if len(tasks) > 0 {
		id = tasks[len(tasks)-1].ID + 1
	}

	task := Task{
		ID:   id,
		Name: name,
	}

	tasks = append(tasks, task)

	saveTasks()

	fmt.Println("Task added successfully")
}

func listTasks() {
	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}

	fmt.Println("Tasks:")

	for _, task := range tasks {
		fmt.Printf("%d - %s\n", task.ID, task.Name)
	}
}

func deleteTask(id int) {
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)

			saveTasks()

			fmt.Println("Task deleted successfully")
			return
		}
	}

	fmt.Println("Task not found")
}

func main() {
	loadTasks()

	args := os.Args

	if len(args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("add <task>")
		fmt.Println("list")
		fmt.Println("delete <id>")
		return
	}

	command := args[1]

	switch command {

	case "add":
		if len(args) < 3 {
			fmt.Println("Please provide a task")
			return
		}

		addTask(args[2])

	case "list":
		listTasks()

	case "delete":
		if len(args) < 3 {
			fmt.Println("Please provide task ID")
			return
		}

		id, err := strconv.Atoi(args[2])

		if err != nil {
			fmt.Println("Invalid ID")
			return
		}

		deleteTask(id)

	default:
		fmt.Println("Invalid command")
	}
}
