package claude

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
)

func TestNewClient(t *testing.T) {
	client := NewClient()
	if client == nil {
		t.Fatal("NewClient returned nil")
	}
	if client.Timeout != 5*time.Minute {
		t.Errorf("Expected default timeout of 5 minutes, got %v", client.Timeout)
	}
	if client.MaxTokens != 4096 {
		t.Errorf("Expected default MaxTokens of 4096, got %v", client.MaxTokens)
	}
	if client.Model != anthropic.ModelClaude4Sonnet20250514 {
		t.Errorf("Expected default model to be Claude 4 Sonnet, got %v", client.Model)
	}
}

func TestClientWithOptions(t *testing.T) {
	client := NewClient().
		WithSystemPrompt("You are a helpful assistant").
		WithTimeout(10 * time.Second).
		WithMaxTokens(2048).
		WithModel(anthropic.ModelClaudeSonnet4_0)

	if client.SystemPrompt != "You are a helpful assistant" {
		t.Errorf("SystemPrompt not set correctly")
	}
	if client.Timeout != 10*time.Second {
		t.Errorf("Timeout not set correctly")
	}
	if client.MaxTokens != 2048 {
		t.Errorf("MaxTokens not set correctly, got %v", client.MaxTokens)
	}
	if client.Model != anthropic.ModelClaudeSonnet4_0 {
		t.Errorf("Model not set correctly, got %v", client.Model)
	}
}

func TestNewClientWithAPIKey(t *testing.T) {
	client := NewClientWithAPIKey("test-api-key")
	if client == nil {
		t.Fatal("NewClientWithAPIKey returned nil")
	}
	if client.Timeout != 5*time.Minute {
		t.Errorf("Expected default timeout of 5 minutes, got %v", client.Timeout)
	}
}

func TestGetAPIKey(t *testing.T) {
	// GetAPIKey just reads from environment, which we don't want to require for tests
	// This test just ensures the function exists and doesn't panic
	_ = GetAPIKey()
}

func TestMockClient(t *testing.T) {
	mock := NewMockClient()
	mock.SetDefaultResponse("Default answer")

	resp, err := mock.Execute(context.Background(), "Any prompt")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if resp.Text != "Default answer" {
		t.Errorf("Expected default response, got %q", resp.Text)
	}
}

func TestMockClientWithResponses(t *testing.T) {
	mock := NewMockClient()
	mock.AddResponse("greeting", Response{Text: "Hello!", Duration: 10 * time.Millisecond})
	mock.AddResponse("farewell", Response{Text: "Goodbye!", Duration: 10 * time.Millisecond})

	// Test exact match
	resp, err := mock.Execute(context.Background(), "greeting")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if resp.Text != "Hello!" {
		t.Errorf("Expected 'Hello!', got %q", resp.Text)
	}

	// Test partial match
	resp, err = mock.Execute(context.Background(), "Say a greeting please")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if resp.Text != "Hello!" {
		t.Errorf("Expected 'Hello!' for partial match, got %q", resp.Text)
	}
}

func TestMockClientWithError(t *testing.T) {
	mock := NewMockClient()
	expectedErr := errors.New("mock error")
	mock.SetError(expectedErr)

	_, err := mock.Execute(context.Background(), "Any prompt")
	if err != expectedErr {
		t.Errorf("Expected error %v, got %v", expectedErr, err)
	}
}

func TestMockClientCallTracking(t *testing.T) {
	mock := NewMockClient()
	mock.SetDefaultResponse("OK")

	mock.Execute(context.Background(), "First call")
	mock.Execute(context.Background(), "Second call")
	mock.Execute(context.Background(), "Third call")

	if mock.CallCount() != 3 {
		t.Errorf("Expected 3 calls, got %d", mock.CallCount())
	}

	if mock.LastCall() != "Third call" {
		t.Errorf("Expected 'Third call', got %q", mock.LastCall())
	}

	expectedCalls := []string{"First call", "Second call", "Third call"}
	for i, call := range mock.Calls {
		if call != expectedCalls[i] {
			t.Errorf("Call %d: expected %q, got %q", i, expectedCalls[i], call)
		}
	}
}

func TestMockClientLastCallEmpty(t *testing.T) {
	mock := NewMockClient()
	if mock.LastCall() != "" {
		t.Errorf("Expected empty string for no calls, got %q", mock.LastCall())
	}
}

func TestResponseStruct(t *testing.T) {
	resp := Response{
		Text:       "Test response",
		Duration:   500 * time.Millisecond,
		TokensUsed: 100,
	}

	if resp.Text != "Test response" {
		t.Errorf("Text mismatch")
	}
	if resp.Duration != 500*time.Millisecond {
		t.Errorf("Duration mismatch")
	}
	if resp.TokensUsed != 100 {
		t.Errorf("TokensUsed mismatch")
	}
}

func TestExecutorInterface(t *testing.T) {
	// Verify that both Client and MockClient implement the Executor interface
	var _ Executor = (*Client)(nil)
	var _ Executor = (*MockClient)(nil)
}

func TestContainsHelper(t *testing.T) {
	tests := []struct {
		s      string
		substr string
		want   bool
	}{
		{"hello world", "world", true},
		{"hello world", "hello", true},
		{"hello world", "foo", false},
		{"short", "longer string", false},
		{"", "", true},
		{"abc", "", true},
	}

	for _, tt := range tests {
		got := contains(tt.s, tt.substr)
		if got != tt.want {
			t.Errorf("contains(%q, %q) = %v, want %v", tt.s, tt.substr, got, tt.want)
		}
	}
}

func TestClientChaining(t *testing.T) {
	// Test that all With* methods return *Client for chaining
	client := NewClient().
		WithSystemPrompt("test").
		WithTimeout(1 * time.Minute).
		WithModel(anthropic.ModelClaude3_5HaikuLatest).
		WithMaxTokens(1000)

	if client == nil {
		t.Fatal("Chaining returned nil")
	}
	if client.SystemPrompt != "test" {
		t.Error("SystemPrompt not preserved after chaining")
	}
	if client.Timeout != 1*time.Minute {
		t.Error("Timeout not preserved after chaining")
	}
	if client.Model != anthropic.ModelClaude3_5HaikuLatest {
		t.Error("Model not preserved after chaining")
	}
	if client.MaxTokens != 1000 {
		t.Error("MaxTokens not preserved after chaining")
	}
}
