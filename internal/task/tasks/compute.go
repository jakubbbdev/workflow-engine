package tasks

import (
	"context"
	"math"
	"time"

	"crazygo/internal/task"
)

type ComputeTask struct {
	*task.BaseTask
	iterations int
	operation  string
}

func NewComputeTask(id, name string, dependencies []string, iterations int, operation string) *ComputeTask {
	return &ComputeTask{
		BaseTask:   task.NewBaseTask(id, name, dependencies, 30*time.Second),
		iterations: iterations,
		operation:  operation,
	}
}

func (ct *ComputeTask) Execute(ctx context.Context) error {
	startTime := time.Now()

	var result float64 = 1.0

	for i := 0; i < ct.iterations; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			switch ct.operation {
			case "prime":
				result = ct.calculatePrime(i + 1000)
			case "fibonacci":
				result = ct.calculateFibonacci(i + 30)
			case "sqrt":
				result = math.Sqrt(float64(i) + 1000)
			default:
				result = math.Sin(float64(i)) * math.Cos(float64(i))
			}
		}
	}

	endTime := time.Now()
	ct.SetResult(&task.Result{
		TaskID:    ct.ID(),
		Status:    task.StatusCompleted,
		StartTime: startTime,
		EndTime:   endTime,
		Output: map[string]interface{}{
			"result":     result,
			"iterations": ct.iterations,
		},
	})

	return nil
}

func (ct *ComputeTask) calculatePrime(n int) float64 {
	if n < 2 {
		return 0
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return float64(i)
		}
	}
	return float64(n)
}

func (ct *ComputeTask) calculateFibonacci(n int) float64 {
	if n <= 1 {
		return float64(n)
	}
	a, b := 0.0, 1.0
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}
