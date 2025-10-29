package engine

import (
	"fmt"
	"time"

	"crazygo/internal/task"
)

type Workflow struct {
	ID          string
	Name        string
	Description string
	Tasks       map[string]task.Task
	TaskList    []task.Task
	CreatedAt   time.Time
}

func NewWorkflow(id, name, description string) *Workflow {
	return &Workflow{
		ID:          id,
		Name:        name,
		Description: description,
		Tasks:       make(map[string]task.Task),
		TaskList:    make([]task.Task, 0),
		CreatedAt:   time.Now(),
	}
}

func (w *Workflow) AddTask(t task.Task) error {
	if _, exists := w.Tasks[t.ID()]; exists {
		return fmt.Errorf("task %s already exists in workflow", t.ID())
	}
	w.Tasks[t.ID()] = t
	w.TaskList = append(w.TaskList, t)
	return nil
}

func (w *Workflow) GetTask(id string) (task.Task, bool) {
	t, ok := w.Tasks[id]
	return t, ok
}

func (w *Workflow) Validate() error {
	for _, t := range w.TaskList {
		for _, depID := range t.GetDependencies() {
			if _, exists := w.Tasks[depID]; !exists {
				return fmt.Errorf("task %s depends on non-existent task %s", t.ID(), depID)
			}
		}
	}
	return nil
}

func (w *Workflow) GetReadyTasks(completed map[string]bool) []task.Task {
	ready := make([]task.Task, 0)
	for _, t := range w.TaskList {
		allDepsCompleted := true
		for _, depID := range t.GetDependencies() {
			if !completed[depID] {
				allDepsCompleted = false
				break
			}
		}
		if allDepsCompleted && !completed[t.ID()] {
			if result := t.GetResult(); result == nil || result.Status == task.StatusPending {
				ready = append(ready, t)
			}
		}
	}
	return ready
}
