package main

import (
	"fmt"
)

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
