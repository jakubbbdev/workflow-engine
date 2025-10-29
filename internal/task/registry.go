package task

import (
	"sync"
)

type Factory func(id, name string, dependencies []string, config map[string]interface{}) Task

type Registry struct {
	factories map[string]Factory
	mu        sync.RWMutex
}

var globalRegistry = &Registry{
	factories: make(map[string]Factory),
}

func RegisterFactory(taskType string, factory Factory) {
	globalRegistry.mu.Lock()
	defer globalRegistry.mu.Unlock()
	globalRegistry.factories[taskType] = factory
}

func CreateTask(taskType, id, name string, dependencies []string, config map[string]interface{}) (Task, error) {
	globalRegistry.mu.RLock()
	defer globalRegistry.mu.RUnlock()

	factory, ok := globalRegistry.factories[taskType]
	if !ok {
		return nil, &UnknownTaskTypeError{Type: taskType}
	}

	return factory(id, name, dependencies, config), nil
}

type UnknownTaskTypeError struct {
	Type string
}

func (e *UnknownTaskTypeError) Error() string {
	return "unknown task type: " + e.Type
}
