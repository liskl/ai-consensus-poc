package websocket

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/liskl/ai-consensus-poc/internal/events"
)

func TestNewHub(t *testing.T) {
	hub := NewHub(nil)
	if hub == nil {
		t.Fatal("NewHub returned nil")
	}
	if hub.ClientCount() != 0 {
		t.Errorf("New hub should have 0 clients, got %d", hub.ClientCount())
	}
}

func TestNewHubWithEventBus(t *testing.T) {
	bus := events.NewBus()
	hub := NewHub(bus)
	defer hub.Stop()

	if hub == nil {
		t.Fatal("NewHub returned nil")
	}

	// Verify event bus subscription
	if bus.SubscriberCount() != 1 {
		t.Errorf("Expected 1 subscriber on event bus, got %d", bus.SubscriberCount())
	}
}

func TestHubStop(t *testing.T) {
	bus := events.NewBus()
	hub := NewHub(bus)

	hub.Stop()

	if bus.SubscriberCount() != 0 {
		t.Errorf("Expected 0 subscribers after stop, got %d", bus.SubscriberCount())
	}
}

func TestHubBroadcast(t *testing.T) {
	hub := NewHub(nil)
	go hub.Run()

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer server.Close()

	// Convert http:// to ws://
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect a client
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	// Wait for registration
	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 1 {
		t.Errorf("Expected 1 client, got %d", hub.ClientCount())
	}

	// Broadcast a message
	testMessage := []byte(`{"type":"test","data":"hello"}`)
	hub.Broadcast(testMessage)

	// Read the message
	conn.SetReadDeadline(time.Now().Add(time.Second))
	_, message, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("Failed to read message: %v", err)
	}

	if string(message) != string(testMessage) {
		t.Errorf("Expected %q, got %q", testMessage, message)
	}
}

func TestHubBroadcastEvent(t *testing.T) {
	hub := NewHub(nil)
	go hub.Run()

	server := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	time.Sleep(50 * time.Millisecond)

	// Broadcast an event
	event := events.NewEvent(events.EventMessage, events.MessageData{
		From:    "brain",
		To:      "child-1",
		Content: "Test message",
	})
	hub.BroadcastEvent(event)

	// Read and parse the message
	conn.SetReadDeadline(time.Now().Add(time.Second))
	_, message, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("Failed to read message: %v", err)
	}

	var received events.Event
	if err := json.Unmarshal(message, &received); err != nil {
		t.Fatalf("Failed to unmarshal event: %v", err)
	}

	if received.Type != events.EventMessage {
		t.Errorf("Expected EventMessage, got %v", received.Type)
	}
}

func TestHubMultipleClients(t *testing.T) {
	hub := NewHub(nil)
	go hub.Run()

	server := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	// Connect multiple clients
	var conns []*websocket.Conn
	for i := 0; i < 3; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		if err != nil {
			t.Fatalf("Failed to connect client %d: %v", i, err)
		}
		conns = append(conns, conn)
	}
	defer func() {
		for _, conn := range conns {
			conn.Close()
		}
	}()

	time.Sleep(100 * time.Millisecond)

	if hub.ClientCount() != 3 {
		t.Errorf("Expected 3 clients, got %d", hub.ClientCount())
	}

	// Broadcast a message
	testMessage := []byte(`{"test":"broadcast"}`)
	hub.Broadcast(testMessage)

	// All clients should receive the message
	var wg sync.WaitGroup
	for i, conn := range conns {
		wg.Add(1)
		go func(i int, c *websocket.Conn) {
			defer wg.Done()
			c.SetReadDeadline(time.Now().Add(time.Second))
			_, message, err := c.ReadMessage()
			if err != nil {
				t.Errorf("Client %d failed to read: %v", i, err)
				return
			}
			if string(message) != string(testMessage) {
				t.Errorf("Client %d: expected %q, got %q", i, testMessage, message)
			}
		}(i, conn)
	}
	wg.Wait()
}

func TestHubClientDisconnect(t *testing.T) {
	hub := NewHub(nil)
	go hub.Run()

	server := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}

	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 1 {
		t.Errorf("Expected 1 client, got %d", hub.ClientCount())
	}

	// Disconnect
	conn.Close()

	// Wait for unregistration
	time.Sleep(100 * time.Millisecond)

	if hub.ClientCount() != 0 {
		t.Errorf("Expected 0 clients after disconnect, got %d", hub.ClientCount())
	}
}

func TestEventBusIntegration(t *testing.T) {
	bus := events.NewBus()
	hub := NewHub(bus)
	go hub.Run()
	defer hub.Stop()

	server := httptest.NewServer(http.HandlerFunc(hub.ServeWS))
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	time.Sleep(50 * time.Millisecond)

	// Publish an event via the event bus
	bus.PublishMessage("brain", "child-1", "Hello from event bus", "task-123", 1)

	// The WebSocket client should receive it
	conn.SetReadDeadline(time.Now().Add(time.Second))
	_, message, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("Failed to read message: %v", err)
	}

	var event events.Event
	if err := json.Unmarshal(message, &event); err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	if event.Type != events.EventMessage {
		t.Errorf("Expected EventMessage, got %v", event.Type)
	}
}

func TestHubHandler(t *testing.T) {
	hub := NewHub(nil)
	go hub.Run()

	handler := hub.Handler()
	if handler == nil {
		t.Fatal("Handler returned nil")
	}

	server := httptest.NewServer(handler)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http")

	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("Failed to connect via Handler: %v", err)
	}
	defer conn.Close()

	time.Sleep(50 * time.Millisecond)

	if hub.ClientCount() != 1 {
		t.Errorf("Expected 1 client, got %d", hub.ClientCount())
	}
}

func TestBroadcastChannelFull(t *testing.T) {
	hub := NewHub(nil)
	// Don't run the hub, so the broadcast channel fills up

	// This should not block
	for i := 0; i < 300; i++ {
		hub.Broadcast([]byte("test"))
	}

	// If we get here without blocking, the test passes
}
