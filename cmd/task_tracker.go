package main

import (
	"fmt"
	"os"
	"encoding/json"
	"strconv"
)

type Task struct {
	ID	int	`json:"id"`
	TaskMsg	string	`json:"taskmsg"`
}

func lastID (tasks []Task) int {
	max := 0
	for _, t := range tasks {
		if t.ID > max {
			max = t.ID
		}
	}
	return max
}

func loadTasks (filename string) ([]Task, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return []Task{}, nil //return empty slice is file DNE
	}
	var tasks []Task
	err = json.Unmarshal(data,  &tasks)
	return tasks, err
}

func saveTasks (filename string, tasks []Task) error {
	data, err := json.Marshal(tasks)
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func main () {

	taskfile := "tasks.json"

	switch os.Args[1]{

	case "add":
		if len(os.Args) < 3 {
			fmt.Println ("usage: task_tracker add <task msg>")
		}

		//fmt.Println(os.Args[2:])
		tasks, err := loadTasks(taskfile)
		if err != nil {
			fmt.Println("error loading tasks:", err)
			os.Exit(1)
		}
		newTask := Task{ID: lastID(tasks) + 1, TaskMsg: os.Args[2]}
		tasks = append(tasks, newTask)
		saveTasks(taskfile, tasks)

	case "update":
		if len(os.Args) < 4 {
			fmt.Println ("usage: task_tracker update <id> <task msg>")
		}

		//fmt.Println(os.Args[2:])
		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("invalid id")
			os.Exit(1)
		}

		tasks, err := loadTasks(taskfile)
		if err != nil {
			fmt.Println("error loading tasks:", err)
			os.Exit(1)
		}
		for i, t := range tasks {
			if t.ID == id {
				tasks[i].TaskMsg = os.Args[3]
				saveTasks(taskfile, tasks)
				fmt.Println("updated task ", id)
				return
			}
		}
		fmt.Println("task not found: ", id)

	case "delete":
		if len(os.Args) < 4 {
			fmt.Println ("usage: task_tracker delete <id>")
		}

		//fmt.Println(os.Args[2:])

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("invalid id")
			os.Exit(1)
		}

		tasks, err := loadTasks(taskfile)
		if err != nil {
			fmt.Println("error loading tasks:", err)
			os.Exit(1)
		}

		for i, t := range tasks {
			if t.ID == id {
				tasks = append(tasks[:i], tasks[i+1:]...)	
				saveTasks(taskfile, tasks)
				fmt.Println("deleted task ", id)
				return
			}
		}
	default:
		fmt.Println("expected add, delete, update subcommands (case)")
		os.Exit(1)
	}
}
