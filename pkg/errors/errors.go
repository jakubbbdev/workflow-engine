package errors

import "fmt"

type WorkflowError struct {
	TaskID     string
	WorkflowID string
	Message    string
	Cause      error
}

func (e *WorkflowError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("workflow %s, task %s: %s: %v", e.WorkflowID, e.TaskID, e.Message, e.Cause)
	}
	return fmt.Sprintf("workflow %s, task %s: %s", e.WorkflowID, e.TaskID, e.Message)
}

func (e *WorkflowError) Unwrap() error {
	return e.Cause
}

func NewWorkflowError(workflowID, taskID, message string, cause error) *WorkflowError {
	return &WorkflowError{
		WorkflowID: workflowID,
		TaskID:     taskID,
		Message:    message,
		Cause:      cause,
	}
}
