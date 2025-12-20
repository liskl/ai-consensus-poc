// Package events provides event types and broadcasting for the consensus system.
package events

import "time"

// EventType identifies the type of event.
type EventType string

// Event type constants
const (
	// EventMessage represents a message between services.
	EventMessage EventType = "message"
	// EventNodeUpdate represents a change in node state (activity, status).
	EventNodeUpdate EventType = "node_update"
	// EventEdgeUpdate represents a change in connection strength between nodes.
	EventEdgeUpdate EventType = "edge_update"
	// EventTaskStart represents the start of a new task.
	EventTaskStart EventType = "task_start"
	// EventTaskEnd represents the completion of a task.
	EventTaskEnd EventType = "task_end"
	// EventIteration represents the start of a new iteration in the feedback loop.
	EventIteration EventType = "iteration"
	// EventError represents an error event.
	EventError EventType = "error"
	// EventChildRemoved represents a child being removed (heartbeat timeout).
	EventChildRemoved EventType = "child_removed"
)

// Event is the base event structure sent to WebSocket clients.
type Event struct {
	// Type identifies what kind of event this is.
	Type EventType `json:"type"`
	// Timestamp is when the event occurred.
	Timestamp time.Time `json:"timestamp"`
	// Data contains the event-specific payload.
	Data interface{} `json:"data"`
}

// NewEvent creates a new event with the current timestamp.
func NewEvent(eventType EventType, data interface{}) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data:      data,
	}
}

// MessageData represents a message between services.
type MessageData struct {
	// From identifies the sender (e.g., "brain", "child-1").
	From string `json:"from"`
	// To identifies the recipient (e.g., "child-1", "brain", "all").
	To string `json:"to"`
	// Content is the message content (may be truncated for display).
	Content string `json:"content"`
	// TaskID is the related task identifier.
	TaskID string `json:"task_id,omitempty"`
	// SubtaskID is the related subtask identifier.
	SubtaskID string `json:"subtask_id,omitempty"`
	// Iteration is the current iteration number.
	Iteration int `json:"iteration,omitempty"`
}

// NodeStatus represents the current status of a node.
type NodeStatus string

// Node status constants
const (
	NodeStatusIdle       NodeStatus = "idle"
	NodeStatusProcessing NodeStatus = "processing"
	NodeStatusComplete   NodeStatus = "complete"
	NodeStatusError      NodeStatus = "error"
)

// NodeType represents the type of node.
type NodeType string

// Node type constants
const (
	NodeTypeBrain NodeType = "brain"
	NodeTypeChild NodeType = "child"
)

// NodeUpdateData represents a change in node state.
type NodeUpdateData struct {
	// NodeID identifies the node (e.g., "brain", "child-1").
	NodeID string `json:"node_id"`
	// NodeType is the type of node (brain or child).
	NodeType NodeType `json:"node_type"`
	// Activity is a 0.0 to 1.0 value indicating how active the node is.
	// Used to control size and brightness in the neural graph visualization.
	Activity float64 `json:"activity"`
	// Status is the current status of the node.
	Status NodeStatus `json:"status"`
	// TaskID is the current task being processed.
	TaskID string `json:"task_id,omitempty"`
}

// EdgeUpdateData represents a change in the connection between nodes.
type EdgeUpdateData struct {
	// From is the source node ID.
	From string `json:"from"`
	// To is the target node ID.
	To string `json:"to"`
	// Strength is a 0.0 to 1.0 value indicating connection strength.
	// Used to control line thickness in the neural graph visualization.
	Strength float64 `json:"strength"`
	// MessageCount is the total number of messages exchanged.
	MessageCount int `json:"message_count"`
}

// TaskStartData represents the start of a new task.
type TaskStartData struct {
	// TaskID is the unique task identifier.
	TaskID string `json:"task_id"`
	// Prompt is the original task prompt.
	Prompt string `json:"prompt"`
}

// TaskEndData represents the completion of a task.
type TaskEndData struct {
	// TaskID is the unique task identifier.
	TaskID string `json:"task_id"`
	// Success indicates whether the task completed successfully.
	Success bool `json:"success"`
	// FinalAnswer is the synthesized result if successful.
	FinalAnswer string `json:"final_answer,omitempty"`
	// Error contains the error message if not successful.
	Error string `json:"error,omitempty"`
	// Iterations is the number of iterations completed.
	Iterations int `json:"iterations"`
	// Duration is how long the task took.
	Duration time.Duration `json:"duration"`
}

// IterationData represents the start of a new iteration.
type IterationData struct {
	// TaskID is the unique task identifier.
	TaskID string `json:"task_id"`
	// Iteration is the iteration number (1-based).
	Iteration int `json:"iteration"`
	// SubtaskCount is the number of subtasks in this iteration.
	SubtaskCount int `json:"subtask_count"`
}

// ErrorData represents an error event.
type ErrorData struct {
	// NodeID is the node that experienced the error.
	NodeID string `json:"node_id"`
	// TaskID is the related task identifier.
	TaskID string `json:"task_id,omitempty"`
	// Error is the error message.
	Error string `json:"error"`
}

// ChildRemovedData represents a child being removed from the network.
type ChildRemovedData struct {
	// ChildID is the unique identifier for the removed child.
	ChildID string `json:"child_id"`
	// Reason explains why the child was removed.
	Reason string `json:"reason,omitempty"`
}
