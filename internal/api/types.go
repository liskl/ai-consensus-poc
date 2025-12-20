// Package api provides HTTP request/response types for the consensus system.
package api

import "time"

// TaskRequest represents a request to start a new consensus task.
type TaskRequest struct {
	// Prompt is the goal or instruction for the AI agents to work on.
	Prompt string `json:"prompt"`
}

// TaskResponse represents the response when a task is created.
type TaskResponse struct {
	// TaskID is the unique identifier for the created task.
	TaskID string `json:"task_id"`
	// Status is the current status of the task (e.g., "started", "processing", "completed").
	Status string `json:"status"`
}

// TaskStatusResponse represents the full status of a task including result.
type TaskStatusResponse struct {
	// TaskID is the unique identifier for the task.
	TaskID string `json:"task_id"`
	// Status is the current status of the task.
	Status string `json:"status"`
	// Result contains the final answer when status is "completed".
	Result string `json:"result,omitempty"`
	// Iteration is the current iteration number in the feedback loop.
	Iteration int `json:"iteration,omitempty"`
	// Error contains error message if status is "error".
	Error string `json:"error,omitempty"`
	// CreatedAt is when the task was created.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is when the task was last updated.
	UpdatedAt time.Time `json:"updated_at"`
}

// ExecuteRequest represents a request from the brain to a child to execute a subtask.
type ExecuteRequest struct {
	// TaskID is the parent task identifier.
	TaskID string `json:"task_id"`
	// SubtaskID is the unique identifier for this specific subtask.
	SubtaskID string `json:"subtask_id"`
	// Instruction is the specific task for the child to execute.
	Instruction string `json:"instruction"`
	// Iteration is the current iteration in the feedback loop.
	Iteration int `json:"iteration"`
	// Model is the Claude model to use for this execution (optional, uses child's default if empty).
	Model string `json:"model,omitempty"`
}

// ExecuteResponse represents the child's acknowledgment of task receipt.
type ExecuteResponse struct {
	// TaskID is the parent task identifier.
	TaskID string `json:"task_id"`
	// SubtaskID is the subtask identifier.
	SubtaskID string `json:"subtask_id"`
	// Status is the acknowledgment status (e.g., "accepted").
	Status string `json:"status"`
}

// ChildResult represents the result from a child agent after executing a subtask.
type ChildResult struct {
	// ChildID identifies which child agent produced this result.
	ChildID string `json:"child_id"`
	// TaskID is the parent task identifier.
	TaskID string `json:"task_id"`
	// SubtaskID is the subtask identifier.
	SubtaskID string `json:"subtask_id"`
	// Response is the output from the Claude Code execution.
	Response string `json:"response"`
	// Error contains any error message if the execution failed.
	Error string `json:"error,omitempty"`
	// Duration is how long the execution took.
	Duration time.Duration `json:"duration"`
	// CompletedAt is when the subtask completed.
	CompletedAt time.Time `json:"completed_at"`
}

// BrainDecision represents the brain's decision after reviewing child results.
type BrainDecision struct {
	// Done indicates whether the task is complete (true) or needs more iterations (false).
	Done bool `json:"done"`
	// NextTasks contains subtasks for the next iteration if Done is false.
	NextTasks []ExecuteRequest `json:"next_tasks,omitempty"`
	// FinalAnswer contains the synthesized answer if Done is true.
	FinalAnswer string `json:"final_answer,omitempty"`
	// Reasoning explains the brain's decision.
	Reasoning string `json:"reasoning"`
	// Confidence is a 1-10 rating of how confident the brain is in the answer.
	Confidence int `json:"confidence,omitempty"`
}

// HealthResponse represents the health check response.
type HealthResponse struct {
	// Status is "ok" if the service is healthy.
	Status string `json:"status"`
	// Service identifies the service type (e.g., "brain", "child-1").
	Service string `json:"service,omitempty"`
	// Version is the service version.
	Version string `json:"version,omitempty"`
}

// Task status constants
const (
	StatusPending    = "pending"
	StatusStarted    = "started"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusError      = "error"
)

// RegisterRequest represents a child registering with the brain.
type RegisterRequest struct {
	// ChildID is the unique identifier for this child (e.g., "child-1").
	ChildID string `json:"child_id"`
	// URL is the base URL where this child can be reached (e.g., "http://localhost:8081").
	URL string `json:"url"`
}

// RegisterResponse represents the brain's acknowledgment of child registration.
type RegisterResponse struct {
	// Status is "ok" if registration succeeded.
	Status string `json:"status"`
	// Message provides additional information.
	Message string `json:"message,omitempty"`
}

// RegisteredChild represents a child that has registered with the brain.
type RegisteredChild struct {
	// ChildID is the unique identifier for this child.
	ChildID string `json:"child_id"`
	// URL is the base URL where this child can be reached.
	URL string `json:"url"`
	// Model is the Claude model this child is configured to use.
	Model string `json:"model"`
	// RegisteredAt is when the child registered.
	RegisteredAt time.Time `json:"registered_at"`
	// LastSeen is the last time the child was active.
	LastSeen time.Time `json:"last_seen"`
}

// ChildConfigRequest represents a request to update a child's configuration.
type ChildConfigRequest struct {
	// Model is the Claude model to use for this child.
	Model string `json:"model"`
}

// ChildConfigResponse represents the response after updating a child's configuration.
type ChildConfigResponse struct {
	// Status is "ok" if the update succeeded.
	Status string `json:"status"`
	// ChildID is the child that was updated.
	ChildID string `json:"child_id"`
	// Model is the new model configuration.
	Model string `json:"model"`
}

// AvailableModelsResponse represents the list of available Claude models.
type AvailableModelsResponse struct {
	// Models is a list of available model identifiers.
	Models []ModelInfo `json:"models"`
}

// ModelInfo represents information about a Claude model.
type ModelInfo struct {
	// ID is the model identifier (e.g., "claude-sonnet-4-20250514").
	ID string `json:"id"`
	// Name is a human-readable name for the model.
	Name string `json:"name"`
	// Description is a brief description of the model.
	Description string `json:"description"`
}
