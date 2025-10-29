package tasks

import (
	"context"
	"time"

	"crazygo/internal/task"
)

type DelayTask struct {
	*task.BaseTask
	duration time.Duration
}

func NewDelayTask(id, name string, dependencies []string, duration time.Duration) *DelayTask {
	return &DelayTask{
		BaseTask: task.NewBaseTask(id, name, dependencies, duration+5*time.Second),
		duration: duration,
	}
}

func (dt *DelayTask) Execute(ctx context.Context) error {
	startTime := time.Now()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	elapsed := time.Duration(0)
	for elapsed < dt.duration {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			elapsed += 100 * time.Millisecond
		}
	}

	endTime := time.Now()
	dt.SetResult(&task.Result{
		TaskID:    dt.ID(),
		Status:    task.StatusCompleted,
		StartTime: startTime,
		EndTime:   endTime,
		Output: map[string]interface{}{
			"delay_ms": dt.duration.Milliseconds(),
		},
	})

	return nil
}
