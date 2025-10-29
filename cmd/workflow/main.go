package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"crazygo/internal/config"
	"crazygo/internal/engine"
	"crazygo/internal/events"
	"crazygo/internal/logger"
	"crazygo/internal/task"
	"crazygo/internal/task/tasks"
)

type TaskDefinition struct {
	ID           string                 `json:"id"`
	Name         string                 `json:"name"`
	Type         string                 `json:"type"`
	Dependencies []string               `json:"dependencies,omitempty"`
	Config       map[string]interface{} `json:"config,omitempty"`
}

type WorkflowDefinition struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Tasks       []TaskDefinition `json:"tasks"`
}

func loadWorkflow(file string) (*WorkflowDefinition, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read workflow file: %w", err)
	}

	var def WorkflowDefinition
	if err := json.Unmarshal(data, &def); err != nil {
		return nil, fmt.Errorf("failed to parse workflow: %w", err)
	}

	return &def, nil
}

func createWorkflowFromDefinition(def *WorkflowDefinition) (*engine.Workflow, error) {
	wf := engine.NewWorkflow(def.ID, def.Name, def.Description)

	for _, taskDef := range def.Tasks {
		deps := taskDef.Dependencies
		if deps == nil {
			deps = []string{}
		}

		t, err := task.CreateTask(
			taskDef.Type,
			taskDef.ID,
			taskDef.Name,
			deps,
			taskDef.Config,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create task %s: %w", taskDef.ID, err)
		}

		if err := wf.AddTask(t); err != nil {
			return nil, fmt.Errorf("failed to add task to workflow: %w", err)
		}
	}

	return wf, nil
}

func registerTaskFactories() {
	task.RegisterFactory("compute", func(id, name string, dependencies []string, config map[string]interface{}) task.Task {
		iterations := 1000
		if i, ok := config["iterations"].(int); ok {
			iterations = i
		}
		operation := "default"
		if op, ok := config["operation"].(string); ok {
			operation = op
		}
		return tasks.NewComputeTask(id, name, dependencies, iterations, operation)
	})

	task.RegisterFactory("delay", func(id, name string, dependencies []string, config map[string]interface{}) task.Task {
		duration := 1 * time.Second
		if d, ok := config["duration"].(string); ok {
			if parsed, err := time.ParseDuration(d); err == nil {
				duration = parsed
			}
		}
		return tasks.NewDelayTask(id, name, dependencies, duration)
	})

	task.RegisterFactory("transform", func(id, name string, dependencies []string, config map[string]interface{}) task.Task {
		input := ""
		if i, ok := config["input"].(string); ok {
			input = i
		}
		transform := "default"
		if t, ok := config["transform"].(string); ok {
			transform = t
		}
		return tasks.NewTransformTask(id, name, dependencies, input, transform)
	})
}

func runExampleWorkflow(scheduler *engine.Scheduler, eventBus *events.EventBus) {
	exampleWorkflow := engine.NewWorkflow("example-1", "Example Workflow", "A demonstration workflow")

	compute1, _ := task.CreateTask("compute", "comp1", "Compute Task 1", []string{}, map[string]interface{}{
		"iterations": 5000,
		"operation":  "prime",
	})

	compute2, _ := task.CreateTask("compute", "comp2", "Compute Task 2", []string{}, map[string]interface{}{
		"iterations": 3000,
		"operation":  "fibonacci",
	})

	delay1, _ := task.CreateTask("delay", "delay1", "Delay Task", []string{}, map[string]interface{}{
		"duration": "2s",
	})

	transform1, _ := task.CreateTask("transform", "trans1", "Transform Task", []string{"comp1", "comp2"}, map[string]interface{}{
		"input":     "Hello World",
		"transform": "uppercase",
	})

	final, _ := task.CreateTask("transform", "final", "Final Task", []string{"delay1", "trans1"}, map[string]interface{}{
		"input":     "Workflow Complete",
		"transform": "repeat",
	})

	exampleWorkflow.AddTask(compute1)
	exampleWorkflow.AddTask(compute2)
	exampleWorkflow.AddTask(delay1)
	exampleWorkflow.AddTask(transform1)
	exampleWorkflow.AddTask(final)

	scheduler.RegisterWorkflow(exampleWorkflow)

	fmt.Println("Running example workflow...")
	if err := scheduler.RunWorkflow("example-1"); err != nil {
		fmt.Printf("Error running workflow: %v\n", err)
		return
	}

	time.Sleep(15 * time.Second)
	eventBus.Close()
}

func main() {
	cfg := config.DefaultConfig()

	switch cfg.LogLevel {
	case "debug":
		logger.SetLevel(logger.DEBUG)
	case "warn":
		logger.SetLevel(logger.WARN)
	case "error":
		logger.SetLevel(logger.ERROR)
	default:
		logger.SetLevel(logger.INFO)
	}

	registerTaskFactories()

	eventBus := events.NewEventBus()
	executor := engine.NewExecutor(eventBus, cfg.MaxWorkers)
	scheduler := engine.NewScheduler(executor)

	if len(os.Args) > 1 && os.Args[1] == "example" {
		runExampleWorkflow(scheduler, eventBus)
		return
	}

	if _, err := os.Stat(cfg.WorkflowFile); err == nil {
		def, err := loadWorkflow(cfg.WorkflowFile)
		if err != nil {
			fmt.Printf("Error loading workflow: %v\n", err)
			os.Exit(1)
		}

		wf, err := createWorkflowFromDefinition(def)
		if err != nil {
			fmt.Printf("Error creating workflow: %v\n", err)
			os.Exit(1)
		}

		if err := scheduler.RegisterWorkflow(wf); err != nil {
			fmt.Printf("Error registering workflow: %v\n", err)
			os.Exit(1)
		}

		if err := scheduler.RunWorkflow(wf.ID); err != nil {
			fmt.Printf("Error running workflow: %v\n", err)
			os.Exit(1)
		}

		time.Sleep(30 * time.Second)
		eventBus.Close()
	} else {
		fmt.Println("No workflow file found. Running example workflow...")
		fmt.Println("Usage: go run cmd/workflow/main.go [example|workflow.json]")
		runExampleWorkflow(scheduler, eventBus)
	}
}
