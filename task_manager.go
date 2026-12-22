package main

import "fmt"

type TaskManager struct {
	Tasks  []Task
	NextID int
}

type MyError struct {
	ID int
}

type ErrorMessage struct{}

// fmt.Sprintf() 是 Go 标准库 fmt 提供的一个函数，作用是：按照指定格式，把变量的值填入字符串，并返回生成后的字符串。
func (e MyError) Error() string {
	return fmt.Sprintf("任务 ID %d 不存在", e.ID)
}

func (t ErrorMessage) Error() string {
	return "不允许添加空标题"
}

func (m *TaskManager) AddTask(title string) error {
	if len(title) > 0 {
		id := m.NextID
		task := Task{id, title, false}
		m.Tasks = append(m.Tasks, task)
		m.NextID += 1
		return nil
	} else {
		return ErrorMessage{}
	}
}

func (m *TaskManager) DeleteTask(id int) error {
	for i, task := range m.Tasks {
		if task.ID == id {
			m.Tasks = append(m.Tasks[:i], m.Tasks[i+1:]...)
			return nil
		}
	}
	return MyError{ID: id}
}

func (m *TaskManager) ListTasks() {
	if len(m.Tasks) > 0 {
		for _, task := range m.Tasks {
			fmt.Printf("ID: %d | Title: %s | Done: %t\n", task.ID, task.Title, task.Done)
		}
	} else {
		fmt.Printf("暂无任务")
	}
}

func (m *TaskManager) MarkDone(id int) error {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Done = true
			return nil
		}
	}
	return MyError{ID: id}
}

func (m *TaskManager) MarkUndone(id int) error {
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Done = false
			return nil
		}
	}
	return MyError{ID: id}
}

func (m *TaskManager) UpdateTask(id int, newTitle string) error {
	if len(newTitle) == 0 {
		return ErrorMessage{}
	}
	for i := range m.Tasks {
		if m.Tasks[i].ID == id {
			m.Tasks[i].Title = newTitle
			return nil
		}
	}
	return MyError{ID: id}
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
