// Package domain defines domain types and errors.
package domain

import (
	"encoding/json"
	"fmt"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	// TaskStatusTodo represents a task that has not started
	TaskStatusTodo TaskStatus = "todo"
	// TaskStatusInProgress represents a task in progress
	TaskStatusInProgress TaskStatus = "in_progress"
	// TaskStatusDone represents a completed task
	TaskStatusDone TaskStatus = "done"
)

// IsValid verifies that the status is one of the allowed values
func (status TaskStatus) IsValid() bool {
	switch status {
	case TaskStatusTodo, TaskStatusInProgress, TaskStatusDone:
		return true
	default:
		return false
	}
}

// UnmarshalJSON validates the status when deserializing
func (status *TaskStatus) UnmarshalJSON(data []byte) error {
	var raw string
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	statusTask := TaskStatus(raw)
	if !statusTask.IsValid() {
		return fmt.Errorf("estado de tarea inválido: %q", raw)
	}

	*status = statusTask
	return nil
}
