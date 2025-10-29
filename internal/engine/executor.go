package engine

import (
	"context"
	"fmt"
	"sync"
	"time"

	"crazygo/internal/events"
	"crazygo/internal/logger"
	"crazygo/internal/task"
	"crazygo/pkg/errors"
)

type Executor struct {
	eventBus   *events.EventBus
	maxWorkers int
	wg         sync.WaitGroup
}

func NewExecutor(eventBus *events.EventBus, maxWorkers int) *Executor {
	if maxWorkers <= 0 {
		maxWorkers = 5
	}
	return &Executor{
		eventBus:   eventBus,
		maxWorkers: maxWorkers,
	}
}

func (e *Executor) ExecuteTask(ctx context.Context, workflowID string, t task.Task) error {
	taskCtx, cancel := context.WithCancel(ctx)
	if timeout := t.GetTimeout(); timeout > 0 {
		taskCtx, cancel = context.WithTimeout(ctx, timeout)
	}
	defer cancel()

	e.eventBus.Publish(events.Event{
		Type:       events.EventTaskStarted,
		TaskID:     t.ID(),
		WorkflowID: workflowID,
		Data:       map[string]interface{}{"name": t.Name()},
	})

	t.SetResult(&task.Result{
		TaskID:    t.ID(),
		Status:    task.StatusRunning,
		StartTime: time.Now(),
	})

	err := t.Execute(taskCtx)

	result := t.GetResult()
	if err != nil {
		if result == nil {
			result = &task.Result{
				TaskID:    t.ID(),
				StartTime: time.Now(),
			}
			t.SetResult(result)
		}
		result.Status = task.StatusFailed
		result.Error = err
		e.eventBus.Publish(events.Event{
			Type:       events.EventTaskFailed,
			TaskID:     t.ID(),
			WorkflowID: workflowID,
			Data: map[string]interface{}{
				"error": err.Error(),
			},
		})
		logger.Error("Task %s failed: %v", t.ID(), err)
		return errors.NewWorkflowError(workflowID, t.ID(), "task execution failed", err)
	}

	result.EndTime = time.Now()
	result.Status = task.StatusCompleted

	e.eventBus.Publish(events.Event{
		Type:       events.EventTaskCompleted,
		TaskID:     t.ID(),
		WorkflowID: workflowID,
		Data: map[string]interface{}{
			"duration_ms": result.Duration().Milliseconds(),
			"output":      result.Output,
		},
	})

	logger.Info("Task %s (%s) completed in %v", t.ID(), t.Name(), result.Duration())
	return nil
}

func (e *Executor) ExecuteWorkflow(ctx context.Context, w *Workflow) error {
	if err := w.Validate(); err != nil {
		return fmt.Errorf("workflow validation failed: %w", err)
	}

	e.eventBus.Publish(events.Event{
		Type:       events.EventWorkflowStart,
		WorkflowID: w.ID,
		Data: map[string]interface{}{
			"name":       w.Name,
			"task_count": len(w.TaskList),
		},
	})

	logger.Info("Starting workflow %s (%s) with %d tasks", w.ID, w.Name, len(w.TaskList))

	completed := make(map[string]bool)
	failed := make(map[string]bool)
	taskQueue := make(chan task.Task, len(w.TaskList))
	var mu sync.Mutex

	var wg sync.WaitGroup
	for i := 0; i < e.maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for t := range taskQueue {
				if err := e.ExecuteTask(ctx, w.ID, t); err != nil {
					mu.Lock()
					failed[t.ID()] = true
					mu.Unlock()
				} else {
					mu.Lock()
					completed[t.ID()] = true
					mu.Unlock()
				}
			}
		}()
	}

	allCompleted := false
	for !allCompleted {
		mu.Lock()
		ready := w.GetReadyTasks(completed)
		mu.Unlock()

		if len(ready) == 0 {
			if len(completed)+len(failed) == len(w.TaskList) {
				allCompleted = true
				break
			}
			time.Sleep(100 * time.Millisecond)
			continue
		}

		for _, t := range ready {
			taskQueue <- t
		}
	}

	close(taskQueue)
	wg.Wait()

	mu.Lock()
	defer mu.Unlock()

	if len(failed) > 0 {
		e.eventBus.Publish(events.Event{
			Type:       events.EventWorkflowError,
			WorkflowID: w.ID,
			Data: map[string]interface{}{
				"failed_tasks": len(failed),
			},
		})
		return fmt.Errorf("workflow completed with %d failed tasks", len(failed))
	}

	e.eventBus.Publish(events.Event{
		Type:       events.EventWorkflowEnd,
		WorkflowID: w.ID,
		Data: map[string]interface{}{
			"completed_tasks": len(completed),
		},
	})

	logger.Info("Workflow %s completed successfully", w.ID)
	return nil
}
