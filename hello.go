package main

import (
	"fmt"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

func addTask(tasks []Task, title string) []Task {
	n := len(tasks)
	task := Task{n + 1, title, false}
	tasks = append(tasks, task)
	return tasks
}

//	func deleteTask(tasks []Task, id int) []Task {
//		tasks = append(tasks[:id], tasks[id+1:])
//		return tasks
//	}
func main() {
	var tasks []Task
	// task1 := Task{1, "学习 Go", false}
	// task2 := Task{2, "阅读 6.824", false}
	// task3 := Task{3, "完成代码练习", false}

	tasks = addTask(tasks, "学习 Go")
	tasks = addTask(tasks, "阅读 6.824")
	tasks = addTask(tasks, "完成代码练习")

	for _, task := range tasks {
		fmt.Printf("ID: %d | Title: %s | Done: %t\n", task.ID, task.Title, task.Done)
	}

}
