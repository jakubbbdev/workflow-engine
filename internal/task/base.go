package task

import (
	"context"
	"time"
)

type Status string

const (
	StatusPending   Status = "pending"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusSkipped   Status = "skipped"
)

type Task interface {
	ID() string
	Name() string
	Execute(ctx context.Context) error
	GetDependencies() []string
	GetTimeout() time.Duration
	GetResult() *Result
	SetResult(result *Result)
}

type Result struct {
	TaskID    string
	Status    Status
	Error     error
	StartTime time.Time
	EndTime   time.Time
	Output    map[string]interface{}
}

func (r *Result) Duration() time.Duration {
	return r.EndTime.Sub(r.StartTime)
}

type BaseTask struct {
	id           string
	name         string
	dependencies []string
	timeout      time.Duration
	result       *Result
	mu           chan struct{}
}

func NewBaseTask(id, name string, dependencies []string, timeout time.Duration) *BaseTask {
	return &BaseTask{
		id:           id,
		name:         name,
		dependencies: dependencies,
		timeout:      timeout,
		mu:           make(chan struct{}, 1),
	}
}

func (bt *BaseTask) ID() string {
	return bt.id
}

func (bt *BaseTask) Name() string {
	return bt.name
}

func (bt *BaseTask) GetDependencies() []string {
	return bt.dependencies
}

func (bt *BaseTask) GetTimeout() time.Duration {
	return bt.timeout
}

func (bt *BaseTask) GetResult() *Result {
	bt.mu <- struct{}{}
	defer func() { <-bt.mu }()
	return bt.result
}

func (bt *BaseTask) SetResult(result *Result) {
	bt.mu <- struct{}{}
	defer func() { <-bt.mu }()
	bt.result = result
}
