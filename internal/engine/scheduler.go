package engine

import (
	"context"
	"sync"

	"crazygo/internal/logger"
)

type Scheduler struct {
	workflows map[string]*Workflow
	executor  *Executor
	running   map[string]context.CancelFunc
	mu        sync.RWMutex
	eventSubs []chan interface{}
}

func NewScheduler(executor *Executor) *Scheduler {
	return &Scheduler{
		workflows: make(map[string]*Workflow),
		executor:  executor,
		running:   make(map[string]context.CancelFunc),
		eventSubs: make([]chan interface{}, 0),
	}
}

func (s *Scheduler) RegisterWorkflow(w *Workflow) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.workflows[w.ID]; exists {
		return &DuplicateWorkflowError{ID: w.ID}
	}

	s.workflows[w.ID] = w
	logger.Info("Workflow %s registered", w.ID)
	return nil
}

func (s *Scheduler) GetWorkflow(id string) (*Workflow, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	w, ok := s.workflows[id]
	return w, ok
}

func (s *Scheduler) ListWorkflows() []*Workflow {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*Workflow, 0, len(s.workflows))
	for _, w := range s.workflows {
		list = append(list, w)
	}
	return list
}

func (s *Scheduler) RunWorkflow(id string) error {
	s.mu.Lock()
	if _, running := s.running[id]; running {
		s.mu.Unlock()
		return &WorkflowAlreadyRunningError{ID: id}
	}

	w, exists := s.workflows[id]
	if !exists {
		s.mu.Unlock()
		return &WorkflowNotFoundError{ID: id}
	}

	ctx, cancel := context.WithCancel(context.Background())
	s.running[id] = cancel
	s.mu.Unlock()

	go func() {
		err := s.executor.ExecuteWorkflow(ctx, w)
		if err != nil {
			logger.Error("Workflow %s execution failed: %v", id, err)
		}

		s.mu.Lock()
		delete(s.running, id)
		s.mu.Unlock()
		cancel()
	}()

	return nil
}

func (s *Scheduler) StopWorkflow(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	cancel, running := s.running[id]
	if !running {
		return &WorkflowNotRunningError{ID: id}
	}

	cancel()
	delete(s.running, id)
	logger.Info("Workflow %s stopped", id)
	return nil
}

func (s *Scheduler) IsRunning(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	_, running := s.running[id]
	return running
}

type DuplicateWorkflowError struct {
	ID string
}

func (e *DuplicateWorkflowError) Error() string {
	return "workflow already registered: " + e.ID
}

type WorkflowNotFoundError struct {
	ID string
}

func (e *WorkflowNotFoundError) Error() string {
	return "workflow not found: " + e.ID
}

type WorkflowAlreadyRunningError struct {
	ID string
}

func (e *WorkflowAlreadyRunningError) Error() string {
	return "workflow already running: " + e.ID
}

type WorkflowNotRunningError struct {
	ID string
}

func (e *WorkflowNotRunningError) Error() string {
	return "workflow not running: " + e.ID
}
