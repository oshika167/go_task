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
	Tasks  []Task
	NextID int
}

// func addTask(tasks []Task, manager *TaskManager, title string) []Task {
// 	id := manager.NextID
// 	task := Task{id, title, false}
// 	tasks = append(tasks, task)
// 	manager.NextID += 1
// 	return tasks
// }

func (m *TaskManager) AddTask(title string) {
	id := m.NextID
	task := Task{id, title, false}
	m.Tasks = append(m.Tasks, task)
	m.NextID += 1
}

// func deleteTask(tasks []Task, id int) []Task {
// 	for i, task := range tasks {
// 		if task.ID == id {
// 			tasks = append(tasks[:i], tasks[i+1:]...)
// 			return tasks
// 		}
// 	}
// 	return tasks
// }

func (m *TaskManager) DeleteTask(id int) {
	for i, task := range m.Tasks {
		if task.ID == id {
			m.Tasks = append(m.Tasks[:i], m.Tasks[i+1:]...)
			return
		}
	}
}

// func listTasks(tasks []Task) {
// 	if len(tasks) > 0 {
// 		for _, task := range tasks {
// 			fmt.Printf("ID: %d | Title: %s | Done: %t\n", task.ID, task.Title, task.Done)
// 		}
// 	} else {
// 		fmt.Printf("暂无任务")
// 	}
// }

func (m *TaskManager) ListTasks() {
	if len(m.Tasks) > 0 {
		for _, task := range m.Tasks {
			fmt.Printf("ID: %d | Title: %s | Done: %t\n", task.ID, task.Title, task.Done)
		}
	} else {
		fmt.Printf("暂无任务")
	}
}

func (m *TaskManager) MarkDone(id int) {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Done = true
			return
		}
	}
}

func (m *TaskManager) MarkUndone(id int) {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Done = false
			return
		}
	}
}

func (m *TaskManager) UpdateTask(id int, newTitle string) {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Title = newTitle
			return
		}
	}
}

func (m *TaskManager) GetTask(id int) (Task, bool) {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			task := m.Tasks[i]
			return task, true
		}
	}
	return Task{}, false
}

func main() {

	// 对manager对象进行初始化
	manager := &TaskManager{
		NextID: 1,
	}
	// task1 := Task{1, "学习 Go", false}
	// task2 := Task{2, "阅读 6.824", false}
	// task3 := Task{3, "完成代码练习", false}

	manager.AddTask("学习 Go")
	manager.AddTask("阅读 6.824")
	manager.AddTask("完成代码练习")

	manager.DeleteTask(2)
	manager.ListTasks()
	task, found := manager.GetTask(3)

	if found {
		fmt.Println(task.Title)
	} else {
		fmt.Println("没有找到该任务")
	}

}
