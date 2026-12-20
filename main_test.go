package main

import "testing"
import "fmt"

func TestAddTask(t *testing.T) {
	var res error
	var n int
	// 1. 初始化 TaskManager，NextID 设置为 1
	m := TaskManager{Tasks: []Task{}, NextID: 1}
	// 2. 调用 AddTask，添加一个名为 "学习 Go" 的任务
	res = m.AddTask("学习 Go")
	n = len(m.Tasks)
	// 3. 检查是否返回错误
	if res != nil {
		t.Errorf("返回错误")
	}
	// 4. 检查任务数量是否为 1
	if len(m.Tasks) != 1 {
		t.Errorf("任务数量不为 1")
	}
	// 5. 检查新任务的 ID 是否为 1
	if m.Tasks[n-1].ID != 1 {
		t.Errorf("任务数量不为 1")
	}
	// 6. 检查新任务的标题是否为 "学习 Go"
	if m.Tasks[n-1].Title != "学习 Go" {
		t.Errorf("任务标题不是学习go")
	}
	// 7. 检查新任务的 Done 是否为 false
	if m.Tasks[n-1].Done == true {
		t.Errorf("任务不是false")
	}
	fmt.Println("当前只有一个ID为1的未完成任务并且标题是学习go")
}
