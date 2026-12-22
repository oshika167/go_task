package main

import "testing"

// func TestAddTask(t *testing.T) {
// 	var res error
// 	// 1. 初始化 TaskManager，NextID 设置为 1
// 	m := TaskManager{Tasks: []Task{}, NextID: 1}
// 	// 2. 调用 AddTask，添加一个名为 "学习 Go" 的任务
// 	res = m.AddTask("学习 Go")
// 	// 3. 检查是否返回错误
// 	if res != nil {
// 		t.Errorf("返回错误")
// 	}
// 	// 4. 检查任务数量是否为 1
// 	// 此处使用Fatalf，因为假设当前任务数量为0，在此处就应该停止，否则后续的测试会发生panic
// 	if len(m.Tasks) != 1 {
// 		t.Fatalf("期望任务数量为 1，实际得到 %d", len(m.Tasks))
// 	}
// 	// 5. 检查新任务的 ID 是否为 1
// 	if m.Tasks[0].ID != 1 {
// 		t.Errorf("期望 ID 为 1，实际得到 %d", m.Tasks[0].ID)
// 	}
// 	// 6. 检查新任务的标题是否为 "学习 Go"
// 	if m.Tasks[0].Title != "学习 Go" {
// 		t.Errorf("任务标题不是学习go")
// 	}
// 	// 7. 检查新任务的 Done 是否为 false
// 	if m.Tasks[0].Done == true {
// 		t.Errorf("任务不是false")
// 	}
// }

func TestAddTaskEmptyTitle(t *testing.T) {
	var res error
	m := TaskManager{Tasks: []Task{}, NextID: 1}
	res = m.AddTask("")
	if res == nil {
		t.Errorf("返回值是nil")
	}
	if len(m.Tasks) > 0 {
		t.Errorf("Task的长度不为0")
	}
	if m.NextID != 1 {
		t.Errorf("NextID的值不为1")
	}
}

// func TestAddTask(t *testing.T) {
// 	tests := []struct {
// 		name       string
// 		title      string
// 		wantErr    bool
// 		wantTasks  int
// 		wantNextID int
// 	}{
// 		{
// 			name:       "test1",
// 			title:      "学习 Go",
// 			wantErr:    false,
// 			wantTasks:  1,
// 			wantNextID: 2,
// 		},
// 		{
// 			name:       "test2",
// 			title:      "",
// 			wantErr:    true,
// 			wantTasks:  0,
// 			wantNextID: 1,
// 		},
// 	}
// 	for _, tt := range tests {
// 		t.Run(tt.name, func(t *testing.T) {
// 			m := TaskManager{Tasks: []Task{}, NextID: 1}
// 			res := m.AddTask(tt.title)
// 			if len(m.Tasks) != tt.wantTasks {
// 				t.Errorf("task中任务的数量不对")
// 			}
// 			if m.NextID != tt.wantNextID {
// 				t.Errorf("下一个任务的ID不对")
// 			}
// 			// if res != nil && tt.wantErr == false {
// 			// 	t.Errorf("任务执行出错")
// 			// }
// 			// if res == nil && tt.wantErr == true {
// 			// 	t.Errorf("任务执行出错")
// 			// }
// 			if (res != nil) != tt.wantErr {
// 				t.Errorf("期望错误状态为 %t，实际错误为 %v", tt.wantErr, res)
// 			}
// 		})
// 	}

// }
