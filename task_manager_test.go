package main

import "testing"

func TestAddTask(t *testing.T) {
	tests := []struct {
		name       string
		title      string
		wantErr    bool
		wantTasks  int
		wantNextID int
	}{
		{
			name:       "test1",
			title:      "学习 Go",
			wantErr:    false,
			wantTasks:  1,
			wantNextID: 2,
		},
		{
			name:       "test2",
			title:      "",
			wantErr:    true,
			wantTasks:  0,
			wantNextID: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := TaskManager{Tasks: []Task{}, NextID: 1}
			res := m.AddTask(tt.title)
			if len(m.Tasks) != tt.wantTasks {
				t.Errorf("task中任务的数量不对")
			}
			if m.NextID != tt.wantNextID {
				t.Errorf("下一个任务的ID不对")
			}
			// if res != nil && tt.wantErr == false {
			// 	t.Errorf("任务执行出错")
			// }
			// if res == nil && tt.wantErr == true {
			// 	t.Errorf("任务执行出错")
			// }
			if (res != nil) != tt.wantErr {
				t.Errorf("期望错误状态为 %t，实际错误为 %v", tt.wantErr, res)
			}
		})
	}

}
