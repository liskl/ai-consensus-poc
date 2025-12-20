package events

import (
	"sync"
)

// Subscriber is a function that receives events.
type Subscriber func(Event)

// Bus is an event bus that broadcasts events to subscribers.
// It is safe for concurrent use.
type Bus struct {
	mu          sync.RWMutex
	subscribers map[string]Subscriber
	nextID      int
}

// NewBus creates a new event bus.
func NewBus() *Bus {
	return &Bus{
		subscribers: make(map[string]Subscriber),
	}
}

// Subscribe registers a subscriber to receive events.
// Returns an unsubscribe function that can be called to remove the subscription.
func (b *Bus) Subscribe(sub Subscriber) func() {
	b.mu.Lock()
	defer b.mu.Unlock()

	id := b.nextID
	b.nextID++
	key := string(rune('a' + id%26)) + string(rune('0'+id/26))
	b.subscribers[key] = sub

	return func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		delete(b.subscribers, key)
	}
}

// Publish sends an event to all subscribers.
// Events are delivered asynchronously to avoid blocking the publisher.
func (b *Bus) Publish(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, sub := range b.subscribers {
		// Deliver asynchronously to avoid blocking
		go sub(event)
	}
}

// PublishSync sends an event to all subscribers synchronously.
// Use this when you need to ensure delivery before continuing.
func (b *Bus) PublishSync(event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, sub := range b.subscribers {
		sub(event)
	}
}

// SubscriberCount returns the current number of subscribers.
func (b *Bus) SubscriberCount() int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.subscribers)
}

// PublishMessage is a convenience method to publish a message event.
func (b *Bus) PublishMessage(from, to, content string, taskID string, iteration int) {
	b.Publish(NewEvent(EventMessage, MessageData{
		From:      from,
		To:        to,
		Content:   content,
		TaskID:    taskID,
		Iteration: iteration,
	}))
}

// PublishNodeUpdate is a convenience method to publish a node update event.
func (b *Bus) PublishNodeUpdate(nodeID string, nodeType NodeType, activity float64, status NodeStatus, taskID string) {
	b.Publish(NewEvent(EventNodeUpdate, NodeUpdateData{
		NodeID:   nodeID,
		NodeType: nodeType,
		Activity: activity,
		Status:   status,
		TaskID:   taskID,
	}))
}

// PublishEdgeUpdate is a convenience method to publish an edge update event.
func (b *Bus) PublishEdgeUpdate(from, to string, strength float64, messageCount int) {
	b.Publish(NewEvent(EventEdgeUpdate, EdgeUpdateData{
		From:         from,
		To:           to,
		Strength:     strength,
		MessageCount: messageCount,
	}))
}

// PublishTaskStart is a convenience method to publish a task start event.
func (b *Bus) PublishTaskStart(taskID, prompt string) {
	b.Publish(NewEvent(EventTaskStart, TaskStartData{
		TaskID: taskID,
		Prompt: prompt,
	}))
}

// PublishTaskEnd is a convenience method to publish a task end event.
func (b *Bus) PublishTaskEnd(taskID string, success bool, finalAnswer, errorMsg string, iterations int, duration int64) {
	b.Publish(NewEvent(EventTaskEnd, TaskEndData{
		TaskID:      taskID,
		Success:     success,
		FinalAnswer: finalAnswer,
		Error:       errorMsg,
		Iterations:  iterations,
	}))
}

// PublishIteration is a convenience method to publish an iteration event.
func (b *Bus) PublishIteration(taskID string, iteration, subtaskCount int) {
	b.Publish(NewEvent(EventIteration, IterationData{
		TaskID:       taskID,
		Iteration:    iteration,
		SubtaskCount: subtaskCount,
	}))
}

// PublishError is a convenience method to publish an error event.
func (b *Bus) PublishError(nodeID, taskID, errorMsg string) {
	b.Publish(NewEvent(EventError, ErrorData{
		NodeID: nodeID,
		TaskID: taskID,
		Error:  errorMsg,
	}))
}

// PublishChildRemoved is a convenience method to publish a child removed event.
func (b *Bus) PublishChildRemoved(childID, reason string) {
	b.Publish(NewEvent(EventChildRemoved, ChildRemovedData{
		ChildID: childID,
		Reason:  reason,
	}))
}
