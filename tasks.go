package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
	"time"
)

type Task struct {
	Id        int
	Name      string
	Status    string
	CreatedAt string
	UpdatedAt string
}

func ValidateTaskId(taskId string) int {
	if taskId == "" {
		log.Fatal("Task ID cannot be empty")
	}

	taskIdInt, err := strconv.Atoi(taskId)

	if err != nil {
		log.Fatalf("Invalid task ID: %v", err)
	}

	return taskIdInt
}

func ValidateTaskName(taskName string) string {
	if taskName == "" {
		log.Fatal("Task name cannot be empty")
	}

	return taskName
}

func GetTasks() []Task {
	var tasks []Task

	fileData, err := os.ReadFile(filename)

	if os.IsNotExist(err) {
		fmt.Print("Tasks file does not exist, creating a new one.\n")
		fileData = []byte("[]")
		os.WriteFile(filename, fileData, 0644)
		fmt.Print("Created tasks file.\n")
	} else if err != nil {
		log.Fatalf("Error reading tasks file (%s): %v", filename, err)
	}

	err = json.Unmarshal(fileData, &tasks)

	if err != nil {
		log.Fatalf("Error decoding tasks file (%s): %v", filename, err)
	}

	return tasks
}

func WriteTasks(tasks []Task) {
	b, err := json.MarshalIndent(tasks, "", "  ")

	if err != nil {
		log.Fatalf("Error marshaling tasks: %v", err)
	}

	os.WriteFile(filename, b, 0644)
}

func GetTaskIndexById(tasks []Task, taskId int) int {
	return slices.IndexFunc(tasks, func(t Task) bool {
		return t.Id == taskId
	})
}

func AddTask(taskName string) {
	tasks := GetTasks()

	taskId := 1
	if len(tasks) > 0 {
		taskId = tasks[len(tasks)-1].Id + 1
	}

	now := time.Now().UTC().Format(time.RFC3339)

	tasks = append(tasks, Task{
		Id:        taskId,
		Name:      taskName,
		Status:    "todo",
		CreatedAt: now,
		UpdatedAt: now,
	})

	WriteTasks(tasks)

	fmt.Printf("Task %d added: %s\n", taskId, taskName)
}

func UpdateTask(taskId int, taskName string) {
	tasks := GetTasks()

	taskIndex := GetTaskIndexById(tasks, taskId)

	if taskIndex != -1 {
		tasks[taskIndex].Name = taskName
		tasks[taskIndex].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	} else {
		log.Fatalf("Task %d not found", taskId)
	}

	WriteTasks(tasks)

	fmt.Printf("Task %d updated: %s\n", taskId, taskName)
}

func DeleteTask(taskId int) {
	tasks := GetTasks()

	taskIndex := GetTaskIndexById(tasks, taskId)

	if taskIndex != -1 {
		tasks = slices.Delete(tasks, taskIndex, taskIndex+1)
	} else {
		log.Fatalf("Task %d not found", taskId)
	}

	WriteTasks(tasks)

	fmt.Printf("Task %d deleted\n", taskId)
}

func MarkTaskAsInProgress(taskId int) {
	tasks := GetTasks()
	taskIndex := GetTaskIndexById(tasks, taskId)

	if taskIndex != -1 {
		tasks[taskIndex].Status = "in-progress"
		tasks[taskIndex].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	} else {
		log.Fatalf("Task %d not found", taskId)
	}

	WriteTasks(tasks)

	fmt.Printf("Task %d marked as in progress\n", taskId)
}

func MarkTaskAsDone(taskId int) {
	tasks := GetTasks()
	taskIndex := GetTaskIndexById(tasks, taskId)

	if taskIndex != -1 {
		tasks[taskIndex].Status = "done"
		tasks[taskIndex].UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	} else {
		log.Fatalf("Task %d not found", taskId)
	}

	WriteTasks(tasks)

	fmt.Printf("Task %d marked as done\n", taskId)
}

func ListTasks(status *string) {
	tasks := GetTasks()

	if status != nil {
		tasks = slices.DeleteFunc(tasks, func(t Task) bool {
			return t.Status != *status
		})

		if len(tasks) == 0 {
			fmt.Printf("No tasks found with status: %s\n", *status)
			return
		}
	}

	fmt.Println("Tasks:")
	for _, task := range tasks {
		fmt.Printf("%d. %s - %s\n", task.Id, task.Name, task.Status)
	}
}
