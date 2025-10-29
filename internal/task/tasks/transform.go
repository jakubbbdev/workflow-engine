package tasks

import (
	"context"
	"fmt"
	"strings"
	"time"

	"crazygo/internal/task"
)

type TransformTask struct {
	*task.BaseTask
	input     string
	transform string
}

func NewTransformTask(id, name string, dependencies []string, input, transform string) *TransformTask {
	return &TransformTask{
		BaseTask:  task.NewBaseTask(id, name, dependencies, 10*time.Second),
		input:     input,
		transform: transform,
	}
}

func (tt *TransformTask) Execute(ctx context.Context) error {
	startTime := time.Now()

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	var output string
	switch tt.transform {
	case "uppercase":
		output = strings.ToUpper(tt.input)
	case "lowercase":
		output = strings.ToLower(tt.input)
	case "reverse":
		runes := []rune(tt.input)
		for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
			runes[i], runes[j] = runes[j], runes[i]
		}
		output = string(runes)
	case "repeat":
		output = strings.Repeat(tt.input, 3)
	default:
		output = fmt.Sprintf("[%s]", tt.input)
	}

	time.Sleep(50 * time.Millisecond)

	endTime := time.Now()
	tt.SetResult(&task.Result{
		TaskID:    tt.ID(),
		Status:    task.StatusCompleted,
		StartTime: startTime,
		EndTime:   endTime,
		Output: map[string]interface{}{
			"input":     tt.input,
			"output":    output,
			"transform": tt.transform,
		},
	})

	return nil
}
