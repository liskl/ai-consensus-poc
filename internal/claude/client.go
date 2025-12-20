// Package claude provides a wrapper around the Anthropic API for executing prompts.
package claude

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
)

// Executor defines the interface for executing Claude prompts.
// This interface allows for mocking in tests.
type Executor interface {
	// Execute runs a prompt through Claude and returns the response.
	Execute(ctx context.Context, prompt string) (Response, error)
	// ExecuteWithModel runs a prompt with a specific model.
	ExecuteWithModel(ctx context.Context, prompt string, model string) (Response, error)
}

// Response contains the result of a Claude execution.
type Response struct {
	// Text is the generated text response.
	Text string
	// Duration is how long the execution took.
	Duration time.Duration
	// TokensUsed is the number of tokens consumed (if available).
	TokensUsed int
}

// Client wraps the Anthropic SDK for simplified usage.
type Client struct {
	// SystemPrompt is prepended to all prompts.
	SystemPrompt string
	// Timeout is the maximum time to wait for a response.
	Timeout time.Duration
	// Model is the Claude model to use.
	Model anthropic.Model
	// MaxTokens is the maximum number of tokens to generate.
	MaxTokens int64
	// client is the underlying Anthropic client.
	client anthropic.Client
}

// NewClient creates a new Claude client with default settings.
func NewClient() *Client {
	// Create Anthropic client - it will use ANTHROPIC_API_KEY env var by default
	client := anthropic.NewClient()

	return &Client{
		Timeout:   5 * time.Minute,
		Model:     anthropic.ModelClaude4Sonnet20250514,
		MaxTokens: 4096,
		client:    client,
	}
}

// NewClientWithAPIKey creates a new Claude client with an explicit API key.
func NewClientWithAPIKey(apiKey string) *Client {
	client := anthropic.NewClient(option.WithAPIKey(apiKey))

	return &Client{
		Timeout:   5 * time.Minute,
		Model:     anthropic.ModelClaude4Sonnet20250514,
		MaxTokens: 4096,
		client:    client,
	}
}

// WithSystemPrompt sets the system prompt for all executions.
func (c *Client) WithSystemPrompt(prompt string) *Client {
	c.SystemPrompt = prompt
	return c
}

// WithTimeout sets the timeout for executions.
func (c *Client) WithTimeout(timeout time.Duration) *Client {
	c.Timeout = timeout
	return c
}

// WithModel sets the Claude model to use.
func (c *Client) WithModel(model anthropic.Model) *Client {
	c.Model = model
	return c
}

// WithMaxTokens sets the maximum tokens to generate.
func (c *Client) WithMaxTokens(maxTokens int64) *Client {
	c.MaxTokens = maxTokens
	return c
}

// Execute runs a prompt through Claude and returns the response.
func (c *Client) Execute(ctx context.Context, prompt string) (Response, error) {
	return c.ExecuteWithModel(ctx, prompt, string(c.Model))
}

// ExecuteWithModel runs a prompt with a specific model.
func (c *Client) ExecuteWithModel(ctx context.Context, prompt string, model string) (Response, error) {
	start := time.Now()

	// Use the specified model or fall back to default
	useModel := anthropic.Model(model)
	if model == "" {
		useModel = c.Model
	}

	// Apply timeout
	if c.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, c.Timeout)
		defer cancel()
	}

	// Build the message request
	params := anthropic.MessageNewParams{
		Model:     useModel,
		MaxTokens: c.MaxTokens,
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
	}

	// Add system prompt if set
	if c.SystemPrompt != "" {
		params.System = []anthropic.TextBlockParam{
			{Text: c.SystemPrompt},
		}
	}

	// Make the API call
	message, err := c.client.Messages.New(ctx, params)
	if err != nil {
		return Response{}, fmt.Errorf("anthropic API error: %w", err)
	}

	// Extract text from response
	var text string
	for _, block := range message.Content {
		if block.Type == "text" {
			text += block.Text
		}
	}

	// Calculate tokens used
	tokensUsed := int(message.Usage.InputTokens + message.Usage.OutputTokens)

	return Response{
		Text:       text,
		Duration:   time.Since(start),
		TokensUsed: tokensUsed,
	}, nil
}

// GetAPIKey returns the API key from environment variable.
func GetAPIKey() string {
	return os.Getenv("ANTHROPIC_API_KEY")
}

// MockClient is a mock implementation of Executor for testing.
type MockClient struct {
	// Responses maps prompts to their mock responses.
	Responses map[string]Response
	// DefaultResponse is returned when no matching prompt is found.
	DefaultResponse Response
	// Error is returned for all calls if set.
	Error error
	// Calls records all prompts that were executed.
	Calls []string
}

// NewMockClient creates a new mock client.
func NewMockClient() *MockClient {
	return &MockClient{
		Responses: make(map[string]Response),
	}
}

// Execute returns a mock response.
func (m *MockClient) Execute(ctx context.Context, prompt string) (Response, error) {
	return m.ExecuteWithModel(ctx, prompt, "")
}

// ExecuteWithModel returns a mock response (model is ignored in mock).
func (m *MockClient) ExecuteWithModel(ctx context.Context, prompt string, model string) (Response, error) {
	m.Calls = append(m.Calls, prompt)

	if m.Error != nil {
		return Response{}, m.Error
	}

	// Check for exact match
	if resp, ok := m.Responses[prompt]; ok {
		return resp, nil
	}

	// Check for partial match
	for key, resp := range m.Responses {
		if contains(prompt, key) {
			return resp, nil
		}
	}

	return m.DefaultResponse, nil
}

// contains checks if s contains substr.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchString(s, substr) >= 0
}

// searchString searches for substr in s.
func searchString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// AddResponse adds a mock response for a prompt.
func (m *MockClient) AddResponse(promptContains string, response Response) {
	m.Responses[promptContains] = response
}

// SetDefaultResponse sets the default response for unmatched prompts.
func (m *MockClient) SetDefaultResponse(text string) {
	m.DefaultResponse = Response{
		Text:     text,
		Duration: 100 * time.Millisecond,
	}
}

// SetError sets an error to be returned for all calls.
func (m *MockClient) SetError(err error) {
	m.Error = err
}

// LastCall returns the last prompt that was executed.
func (m *MockClient) LastCall() string {
	if len(m.Calls) == 0 {
		return ""
	}
	return m.Calls[len(m.Calls)-1]
}

// CallCount returns the number of times Execute was called.
func (m *MockClient) CallCount() int {
	return len(m.Calls)
}
