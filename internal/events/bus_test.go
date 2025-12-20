package events

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewBus(t *testing.T) {
	bus := NewBus()
	if bus == nil {
		t.Fatal("NewBus returned nil")
	}
	if bus.SubscriberCount() != 0 {
		t.Errorf("New bus should have 0 subscribers, got %d", bus.SubscriberCount())
	}
}

func TestSubscribeAndPublish(t *testing.T) {
	bus := NewBus()
	received := make(chan Event, 1)

	unsubscribe := bus.Subscribe(func(e Event) {
		received <- e
	})
	defer unsubscribe()

	if bus.SubscriberCount() != 1 {
		t.Errorf("Expected 1 subscriber, got %d", bus.SubscriberCount())
	}

	event := NewEvent(EventMessage, MessageData{
		From:    "brain",
		To:      "child-1",
		Content: "Hello",
	})

	bus.Publish(event)

	select {
	case e := <-received:
		if e.Type != EventMessage {
			t.Errorf("Expected EventMessage, got %v", e.Type)
		}
	case <-time.After(time.Second):
		t.Error("Timed out waiting for event")
	}
}

func TestPublishSync(t *testing.T) {
	bus := NewBus()
	var receivedCount atomic.Int32

	bus.Subscribe(func(e Event) {
		receivedCount.Add(1)
	})
	bus.Subscribe(func(e Event) {
		receivedCount.Add(1)
	})

	event := NewEvent(EventMessage, MessageData{Content: "test"})
	bus.PublishSync(event)

	// With PublishSync, both subscribers should have received the event immediately
	if receivedCount.Load() != 2 {
		t.Errorf("Expected 2 receivers, got %d", receivedCount.Load())
	}
}

func TestUnsubscribe(t *testing.T) {
	bus := NewBus()
	var received atomic.Bool

	unsubscribe := bus.Subscribe(func(e Event) {
		received.Store(true)
	})

	if bus.SubscriberCount() != 1 {
		t.Errorf("Expected 1 subscriber, got %d", bus.SubscriberCount())
	}

	unsubscribe()

	if bus.SubscriberCount() != 0 {
		t.Errorf("Expected 0 subscribers after unsubscribe, got %d", bus.SubscriberCount())
	}

	bus.PublishSync(NewEvent(EventMessage, nil))

	if received.Load() {
		t.Error("Unsubscribed handler should not receive events")
	}
}

func TestMultipleSubscribers(t *testing.T) {
	bus := NewBus()
	var wg sync.WaitGroup
	var count atomic.Int32

	// Add 5 subscribers
	for i := 0; i < 5; i++ {
		wg.Add(1)
		bus.Subscribe(func(e Event) {
			count.Add(1)
			wg.Done()
		})
	}

	if bus.SubscriberCount() != 5 {
		t.Errorf("Expected 5 subscribers, got %d", bus.SubscriberCount())
	}

	bus.Publish(NewEvent(EventMessage, nil))

	// Wait for all subscribers to receive the event
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		if count.Load() != 5 {
			t.Errorf("Expected 5 receives, got %d", count.Load())
		}
	case <-time.After(time.Second):
		t.Error("Timed out waiting for all subscribers")
	}
}

func TestConcurrentPublish(t *testing.T) {
	bus := NewBus()
	var count atomic.Int32

	bus.Subscribe(func(e Event) {
		count.Add(1)
	})

	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bus.PublishSync(NewEvent(EventMessage, nil))
		}()
	}

	wg.Wait()

	if count.Load() != 100 {
		t.Errorf("Expected 100 receives, got %d", count.Load())
	}
}

func TestNewEvent(t *testing.T) {
	before := time.Now()
	event := NewEvent(EventNodeUpdate, NodeUpdateData{
		NodeID:   "child-1",
		Activity: 0.8,
		Status:   NodeStatusProcessing,
	})
	after := time.Now()

	if event.Type != EventNodeUpdate {
		t.Errorf("Expected EventNodeUpdate, got %v", event.Type)
	}

	if event.Timestamp.Before(before) || event.Timestamp.After(after) {
		t.Error("Event timestamp should be between before and after")
	}

	data, ok := event.Data.(NodeUpdateData)
	if !ok {
		t.Fatal("Event data should be NodeUpdateData")
	}

	if data.NodeID != "child-1" {
		t.Errorf("Expected NodeID 'child-1', got %q", data.NodeID)
	}
}

func TestPublishMessage(t *testing.T) {
	bus := NewBus()
	received := make(chan Event, 1)

	bus.Subscribe(func(e Event) {
		received <- e
	})

	bus.PublishMessage("brain", "child-1", "Do the thing", "task-123", 1)

	select {
	case e := <-received:
		if e.Type != EventMessage {
			t.Errorf("Expected EventMessage, got %v", e.Type)
		}
		data, ok := e.Data.(MessageData)
		if !ok {
			t.Fatal("Expected MessageData")
		}
		if data.From != "brain" {
			t.Errorf("Expected From 'brain', got %q", data.From)
		}
		if data.To != "child-1" {
			t.Errorf("Expected To 'child-1', got %q", data.To)
		}
	case <-time.After(time.Second):
		t.Error("Timed out")
	}
}

func TestPublishNodeUpdate(t *testing.T) {
	bus := NewBus()
	received := make(chan Event, 1)

	bus.Subscribe(func(e Event) {
		received <- e
	})

	bus.PublishNodeUpdate("child-2", NodeTypeChild, 0.75, NodeStatusComplete, "task-456")

	select {
	case e := <-received:
		if e.Type != EventNodeUpdate {
			t.Errorf("Expected EventNodeUpdate, got %v", e.Type)
		}
		data, ok := e.Data.(NodeUpdateData)
		if !ok {
			t.Fatal("Expected NodeUpdateData")
		}
		if data.Activity != 0.75 {
			t.Errorf("Expected Activity 0.75, got %f", data.Activity)
		}
		if data.Status != NodeStatusComplete {
			t.Errorf("Expected status Complete, got %v", data.Status)
		}
	case <-time.After(time.Second):
		t.Error("Timed out")
	}
}

func TestPublishEdgeUpdate(t *testing.T) {
	bus := NewBus()
	received := make(chan Event, 1)

	bus.Subscribe(func(e Event) {
		received <- e
	})

	bus.PublishEdgeUpdate("brain", "child-1", 0.9, 15)

	select {
	case e := <-received:
		if e.Type != EventEdgeUpdate {
			t.Errorf("Expected EventEdgeUpdate, got %v", e.Type)
		}
		data, ok := e.Data.(EdgeUpdateData)
		if !ok {
			t.Fatal("Expected EdgeUpdateData")
		}
		if data.Strength != 0.9 {
			t.Errorf("Expected Strength 0.9, got %f", data.Strength)
		}
		if data.MessageCount != 15 {
			t.Errorf("Expected MessageCount 15, got %d", data.MessageCount)
		}
	case <-time.After(time.Second):
		t.Error("Timed out")
	}
}

func TestEventTypeConstants(t *testing.T) {
	types := []EventType{EventMessage, EventNodeUpdate, EventEdgeUpdate, EventTaskStart, EventTaskEnd, EventIteration, EventError}
	expected := []string{"message", "node_update", "edge_update", "task_start", "task_end", "iteration", "error"}

	for i, et := range types {
		if string(et) != expected[i] {
			t.Errorf("Event type mismatch: got %q, want %q", et, expected[i])
		}
	}
}

func TestNodeStatusConstants(t *testing.T) {
	statuses := []NodeStatus{NodeStatusIdle, NodeStatusProcessing, NodeStatusComplete, NodeStatusError}
	expected := []string{"idle", "processing", "complete", "error"}

	for i, s := range statuses {
		if string(s) != expected[i] {
			t.Errorf("Node status mismatch: got %q, want %q", s, expected[i])
		}
	}
}
