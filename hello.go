package main

import (
	"fmt"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

type TaskManager struct {
	NextID int
}

func addTask(tasks []Task, manager *TaskManager, title string) []Task {
	id := manager.NextID
	task := Task{id, title, false}
	tasks = append(tasks, task)
	manager.NextID += 1
	return tasks
}

func deleteTask(tasks []Task, id int) []Task {
	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return tasks
		}
	}
	return tasks
}

func listTasks(tasks []Task) {
	if len(tasks) > 0 {
		for _, task := range tasks {
			fmt.Printf("ID: %d | Title: %s | Done: %t\n", task.ID, task.Title, task.Done)
		}
	} else {
		fmt.Printf("暂无任务")
	}
}

func main() {
	var tasks []Task
	// 对manager对象进行初始化
	manager := &TaskManager{
		NextID: 1,
	}
	// task1 := Task{1, "学习 Go", false}
	// task2 := Task{2, "阅读 6.824", false}
	// task3 := Task{3, "完成代码练习", false}

	tasks = addTask(tasks, manager, "学习 Go")
	tasks = addTask(tasks, manager, "阅读 6.824")
	tasks = deleteTask(tasks, 2)
	tasks = addTask(tasks, manager, "完成代码练习")
	listTasks(tasks)
}
