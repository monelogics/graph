package llm

import (
	"context"
	"fmt"
	"time"
)

// Provider defines the interface for LLM providers
type Provider interface {
	// Name returns the provider name (e.g., "gemini", "openai")
	Name() string
	
	// GenerateContent generates content from a request
	GenerateContent(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error)
	
	// GenerateContentStream generates content with streaming
	GenerateContentStream(ctx context.Context, req *GenerateRequest) (<-chan *StreamChunk, error)
	
	// ListModels returns available models for this provider
	ListModels(ctx context.Context) ([]ModelInfo, error)
	
	// ValidateConfig validates the provider configuration
	ValidateConfig() error
	
	// Close closes the provider and cleans up resources
	Close() error
}

// Message represents a single message in a conversation
type Message struct {
	Role    MessageRole `json:"role"`
	Content string      `json:"content"`
	// ToolCalls for function calling requests
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	// ToolResults for function calling responses
	ToolResults []ToolResult `json:"tool_results,omitempty"`
}

// MessageRole defines the role of a message
type MessageRole string

const (
	RoleSystem    MessageRole = "system"
	RoleUser      MessageRole = "user"
	RoleAssistant MessageRole = "assistant"
	RoleTool      MessageRole = "tool"
)

// ToolCall represents a function call requested by the LLM
type ToolCall struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"` // "function"
	Function ToolCallFunction       `json:"function"`
}

// ToolCallFunction represents the function details in a tool call
type ToolCallFunction struct {
	Name      string                 `json:"name"`
	Arguments map[string]interface{} `json:"arguments"`
}

// ToolResult represents the result of a tool call
type ToolResult struct {
	ToolCallID string      `json:"tool_call_id"`
	Content    interface{} `json:"content"`
	Error      string      `json:"error,omitempty"`
}

// GenerateRequest represents a request to generate content
type GenerateRequest struct {
	// Model to use for generation
	Model string `json:"model"`
	
	// Messages in the conversation
	Messages []Message `json:"messages"`
	
	// SystemPrompt (alternative to system message)
	SystemPrompt string `json:"system_prompt,omitempty"`
	
	// Generation parameters
	Temperature   *float32 `json:"temperature,omitempty"`
	MaxTokens     *int     `json:"max_tokens,omitempty"`
	TopP          *float32 `json:"top_p,omitempty"`
	TopK          *int     `json:"top_k,omitempty"`
	StopSequences []string `json:"stop_sequences,omitempty"`
	
	// Tool definitions for function calling
	Tools []ToolDefinition `json:"tools,omitempty"`
	
	// Tool choice control
	ToolChoice interface{} `json:"tool_choice,omitempty"` // "auto", "none", or specific tool
	
	// Streaming flag
	Stream bool `json:"stream,omitempty"`
	
	// Request metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// ToolDefinition defines a tool/function available to the LLM
type ToolDefinition struct {
	Type     string               `json:"type"` // "function"
	Function FunctionDefinition   `json:"function"`
}

// FunctionDefinition defines a function available to the LLM
type FunctionDefinition struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Parameters  map[string]interface{} `json:"parameters"` // JSON schema
}

// GenerateResponse represents the response from content generation
type GenerateResponse struct {
	// Generated content
	Content string `json:"content"`
	
	// Tool calls requested by the LLM
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	
	// Usage information
	Usage TokenUsage `json:"usage"`
	
	// Model used for generation
	Model string `json:"model"`
	
	// Finish reason
	FinishReason FinishReason `json:"finish_reason"`
	
	// Response metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	
	// Request ID for tracking
	RequestID string `json:"request_id,omitempty"`
}

// StreamChunk represents a chunk in a streaming response
type StreamChunk struct {
	// Content delta
	ContentDelta string `json:"content_delta,omitempty"`
	
	// Tool call delta
	ToolCallDelta *ToolCallDelta `json:"tool_call_delta,omitempty"`
	
	// Usage information (typically in the last chunk)
	Usage *TokenUsage `json:"usage,omitempty"`
	
	// Finish reason (in the last chunk)
	FinishReason *FinishReason `json:"finish_reason,omitempty"`
	
	// Error if any
	Error error `json:"error,omitempty"`
	
	// Indicates if this is the last chunk
	Done bool `json:"done"`
}

// ToolCallDelta represents incremental tool call data in streaming
type ToolCallDelta struct {
	ID       string `json:"id,omitempty"`
	Type     string `json:"type,omitempty"`
	Function *struct {
		Name      string `json:"name,omitempty"`
		Arguments string `json:"arguments,omitempty"`
	} `json:"function,omitempty"`
}

// TokenUsage represents token usage statistics
type TokenUsage struct {
	PromptTokens     int `json:"prompt_tokens"`
	CompletionTokens int `json:"completion_tokens"`
	TotalTokens      int `json:"total_tokens"`
}

// FinishReason indicates why generation stopped
type FinishReason string

const (
	FinishReasonStop        FinishReason = "stop"
	FinishReasonLength      FinishReason = "length"
	FinishReasonToolCalls   FinishReason = "tool_calls"
	FinishReasonContentFilter FinishReason = "content_filter"
	FinishReasonError       FinishReason = "error"
)

// ModelInfo represents information about an available model
type ModelInfo struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	ContextWindow int              `json:"context_window"`
	MaxTokens    int               `json:"max_tokens"`
	Capabilities []string          `json:"capabilities"` // e.g., "function_calling", "streaming"
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// ProviderConfig represents configuration for a provider
type ProviderConfig struct {
	// Provider-specific settings
	APIKey    string            `json:"api_key,omitempty"`
	BaseURL   string            `json:"base_url,omitempty"`
	Timeout   time.Duration     `json:"timeout,omitempty"`
	RetryConfig RetryConfig     `json:"retry_config,omitempty"`
	
	// Additional provider-specific options
	Options map[string]interface{} `json:"options,omitempty"`
}

// RetryConfig defines retry behavior
type RetryConfig struct {
	MaxRetries    int           `json:"max_retries"`
	InitialDelay  time.Duration `json:"initial_delay"`
	MaxDelay      time.Duration `json:"max_delay"`
	BackoffFactor float64       `json:"backoff_factor"`
}

// DefaultRetryConfig returns sensible retry defaults
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:    3,
		InitialDelay:  time.Second,
		MaxDelay:      time.Minute,
		BackoffFactor: 2.0,
	}
}

// ProviderError represents an error from a provider
type ProviderError struct {
	Provider string
	Code     string
	Message  string
	Retryable bool
	Cause    error
}

func (e *ProviderError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s provider error [%s]: %s (caused by: %v)", e.Provider, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("%s provider error [%s]: %s", e.Provider, e.Code, e.Message)
}

func (e *ProviderError) Unwrap() error {
	return e.Cause
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	if provErr, ok := err.(*ProviderError); ok {
		return provErr.Retryable
	}
	return false
}

// NewProviderError creates a new provider error
func NewProviderError(provider, code, message string, retryable bool, cause error) *ProviderError {
	return &ProviderError{
		Provider:  provider,
		Code:      code,
		Message:   message,
		Retryable: retryable,
		Cause:     cause,
	}
}