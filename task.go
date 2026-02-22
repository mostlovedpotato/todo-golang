package main

import (
	"fmt"
	"os"
)

const taskFile = "tasks.json"

type Task struct {
	ID int `json:"id"`
	Description string `json:"description"`
	Done bool	`json:"done"`
}

// loadTasks() ([]Task, error)
// saveTasks(tasks []Task) error
// parsing command line args 
// os.Args -> first program name
// second is command add, list, etc
// rest are arguments
// example : os.Args []string("./todo", "add", "My new List")
func loadTasks() ([]Task, error) {
	data, err := os.ReadFile(taskFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil
		}
		return nil, err
	}
	var tasks []Task
	err = json.Unmarshal(data, &tasks)
	if err != nil {
		fmt.Printf("Unable to read data: %v\n", err)
		return nil, err
	}
	return tasks, nil
}

func saveTasks(tasks []Task) error {
	data, err := os.MarshalIndent(tasks, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(taskFile, data, 0644)
}

func listTaks() {
	tasks, err := loadTasks()
	if err != nil {
		fmt.Printf("Error loading tasks from JSON %v\n",err)
		return
	}

	if len(tasks) == 0 {
		fmt.Printf("No tasks yet. Please add some with : 'todo add <description>'")
		return
	}
	for _, task := range tasks {
		status := " "
		if task.Done {
			status = "x"
		}
		fmt.Printf("%d, [%s] %s\n", task.ID, status, task.Description)
	}
}


// implement all commands - add, list, done, delete
//func (t Task) 


func main() {
	fmt.Println("Hello starting the App --- | Welcome |")
	fmt.Printf("Number of arguments: %d\n", len(os.Args))
	if len(os.Args) < 2 {
		fmt.Println("Usage: todo <command> [arguments]")
		fmt.Println("Commands: add, list, done, delete")
	}

	command := os.Args[1]

	switch command {
		case "list":
			listTasks()
		case "add":
			if len(os.Args) < 3 {
				fmt.Println("Usage: todo add <description>")
				return
			}
			description := os.Args[2]
			addTask(description)
		case "done":
			if len(os.Args) < 3 {
				fmt.Println("Usage: todo done <task-id>")
				return
			}
			id, err := strconv.Atoi(os.Args[2])
			if err != nil {
				fmt.Println("Invalid task id")
				return
			}
			markDone(id)
		case "delete":
			if len(os.Args) < 3 {
				fmt.Println("Usage: todo delete <task-id>")
				return
			}
			id, err := strconv.Atoi(os.Args[2])
			if err != nil {
				fmt.Println("Invalid Id")
				return
			}
			deleteTask(id)
		default:
			fmt.Println("Unknown command %s\n", command)
	}

}
