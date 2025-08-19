package main

import (
	"log"
	"os"
	"slices"
)

const filename string = "tasks.json"

var operations = []string{
	"add",
	"update",
	"delete",
	"mark-in-progress",
	"mark-done",
	"list",
	"list-done",
	"list-pending",
	"list-in-progress",
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("No operation specified. Valid operations are: %v", operations)
	}

	operation := os.Args[1]

	if !slices.Contains(operations, operation) {
		log.Fatalf("Invalid operation: %s. Valid operations are: %v", operation, operations)
	}

	switch operation {
	case "add":
		if len(os.Args) < 3 {
			log.Fatal("Task name is required")
		}

		taskName := os.Args[2]

		taskName = ValidateTaskName(taskName)

		AddTask(taskName)
	case "update":
		if len(os.Args) < 3 {
			log.Fatal("Task ID is required")
		}

		taskId := os.Args[2]

		taskIdInt := ValidateTaskId(taskId)

		if len(os.Args) < 4 {
			log.Fatal("New task name is required")
		}

		newTaskName := os.Args[3]

		newTaskName = ValidateTaskName(newTaskName)

		UpdateTask(taskIdInt, newTaskName)
	case "delete":
		if len(os.Args) < 3 {
			log.Fatal("Task ID is required")
		}

		taskId := os.Args[2]

		taskIdInt := ValidateTaskId(taskId)

		DeleteTask(taskIdInt)
	case "mark-in-progress":
		if len(os.Args) < 3 {
			log.Fatal("Task ID is required")
		}

		taskId := os.Args[2]

		taskIdInt := ValidateTaskId(taskId)

		MarkTaskAsInProgress(taskIdInt)
	case "mark-done":
		if len(os.Args) < 3 {
			log.Fatal("Task ID is required")
		}

		taskId := os.Args[2]

		taskIdInt := ValidateTaskId(taskId)

		MarkTaskAsDone(taskIdInt)
	case "list":
		if len(os.Args) == 2 {
			ListTasks(nil)
		} else {
			status := os.Args[2]

			if len(os.Args) > 3 {
				log.Fatal("Invalid number of arguments")
			}

			switch status {
			case "done":
				ListTasks(&status)
			case "todo":
				ListTasks(&status)
			case "in-progress":
				ListTasks(&status)
			default:
				log.Fatalf("Invalid status: %s. Valid statuses are: done, todo, in-progress", status)
			}
		}
	}
}
