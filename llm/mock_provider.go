package llm

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// MockProvider implements the Provider interface for testing
type MockProvider struct {
	name          string
	responses     map[string]string
	functionCalls map[string]interface{}
	shouldError   bool
	errorMessage  string
	config        map[string]interface{}
}

// NewMockProvider creates a new mock provider
func NewMockProvider(name string) *MockProvider {
	return &MockProvider{
		name:          name,
		responses:     make(map[string]string),
		functionCalls: make(map[string]interface{}),
		shouldError:   false,
		config:        make(map[string]interface{}),
	}
}

// Name returns the provider name
func (m *MockProvider) Name() string {
	return m.name
}

// ValidateConfig validates the configuration (no-op for mock)
func (m *MockProvider) ValidateConfig() error {
	if m.shouldError {
		return fmt.Errorf("%s", m.errorMessage)
	}
	return nil
}

// GenerateContent generates a response based on the request
func (m *MockProvider) GenerateContent(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	if m.shouldError {
		return nil, fmt.Errorf("%s", m.errorMessage)
	}

	// Extract prompt from messages
	var prompt string
	for _, msg := range req.Messages {
		if msg.Role == RoleUser {
			prompt = msg.Content
			break
		}
	}

	// Look for a predefined response
	response := m.responses[prompt]
	if response == "" {
		// Generate a default response
		response = fmt.Sprintf("Mock response to: %s", prompt)
	}

	// Check if function calling was requested
	var toolCalls []ToolCall
	if len(req.Tools) > 0 && strings.Contains(strings.ToLower(prompt), "calculate") {
		// Mock a function call for calculator
		toolCalls = []ToolCall{
			{
				ID:   "call_123",
				Type: "function",
				Function: ToolCallFunction{
					Name: "calculator",
					Arguments: map[string]interface{}{
						"operation": "add",
						"a":         2.0,
						"b":         2.0,
					},
				},
			},
		}
	}

	return &GenerateResponse{
		Content:      response,
		ToolCalls:    toolCalls,
		FinishReason: FinishReasonStop,
		Usage: TokenUsage{
			PromptTokens:     len(strings.Fields(prompt)),
			CompletionTokens: len(strings.Fields(response)),
			TotalTokens:      len(strings.Fields(prompt)) + len(strings.Fields(response)),
		},
		Model: req.Model,
		Metadata: map[string]interface{}{
			"mock": true,
		},
	}, nil
}

// GenerateContentStream generates a streaming response
func (m *MockProvider) GenerateContentStream(ctx context.Context, req *GenerateRequest) (<-chan *StreamChunk, error) {
	if m.shouldError {
		return nil, fmt.Errorf("%s", m.errorMessage)
	}

	ch := make(chan *StreamChunk, 10)

	go func() {
		defer close(ch)

		// Extract prompt from messages
		var prompt string
		for _, msg := range req.Messages {
			if msg.Role == RoleUser {
				prompt = msg.Content
				break
			}
		}

		response := m.responses[prompt]
		if response == "" {
			response = fmt.Sprintf("Mock streaming response to: %s", prompt)
		}

		words := strings.Fields(response)
		for i, word := range words {
			select {
			case <-ctx.Done():
				ch <- &StreamChunk{
					ContentDelta: "",
					Error:        ctx.Err(),
					Done:         true,
				}
				return
			case ch <- &StreamChunk{
				ContentDelta: word + " ",
				Error:        nil,
				Done:         i == len(words)-1,
			}:
				// Small delay to simulate streaming
				time.Sleep(10 * time.Millisecond)
			}
		}
	}()

	return ch, nil
}

// ListModels returns available models for this provider
func (m *MockProvider) ListModels(ctx context.Context) ([]ModelInfo, error) {
	if m.shouldError {
		return nil, fmt.Errorf("%s", m.errorMessage)
	}

	return []ModelInfo{
		{
			ID:            "mock-model-1",
			Name:          "Mock Model 1",
			Description:   "A basic mock model for testing",
			ContextWindow: 4096,
			MaxTokens:     1024,
			Capabilities:  []string{"text_generation"},
		},
		{
			ID:            "mock-model-2",
			Name:          "Mock Model 2",
			Description:   "An advanced mock model for testing",
			ContextWindow: 8192,
			MaxTokens:     2048,
			Capabilities:  []string{"text_generation", "function_calling"},
		},
	}, nil
}

// Close closes the provider (no-op for mock)
func (m *MockProvider) Close() error {
	return nil
}

// Mock-specific methods for testing

// SetResponse sets a predefined response for a specific prompt
func (m *MockProvider) SetResponse(prompt, response string) {
	m.responses[prompt] = response
}

// SetError makes the provider return an error
func (m *MockProvider) SetError(shouldError bool, message string) {
	m.shouldError = shouldError
	m.errorMessage = message
}

// SetFunctionCall sets a predefined function call response
func (m *MockProvider) SetFunctionCall(prompt string, functionCall interface{}) {
	m.functionCalls[prompt] = functionCall
}

// GetConfig returns the current configuration
func (m *MockProvider) GetConfig() map[string]interface{} {
	return m.config
}

// ClearResponses clears all predefined responses
func (m *MockProvider) ClearResponses() {
	m.responses = make(map[string]string)
	m.functionCalls = make(map[string]interface{})
}

// NewMockGeminiProvider creates a mock provider configured like Gemini
func NewMockGeminiProvider() *MockProvider {
	mock := NewMockProvider("gemini")
	mock.SetResponse("What is 2+2?", "The answer is 4.")
	mock.SetResponse("Answer: What is 2+2?", "4")
	return mock
}
