package llm

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

// GeminiProvider implements the Provider interface for Google's Gemini models
type GeminiProvider struct {
	client   *genai.Client
	config   *ProviderConfig
	models   map[string]*genai.GenerativeModel
	modelsMu sync.RWMutex
}

// NewGeminiProvider creates a new Gemini provider
func NewGeminiProvider(config *ProviderConfig) (*GeminiProvider, error) {
	if config == nil {
		return nil, fmt.Errorf("config is required")
	}

	if config.APIKey == "" {
		return nil, fmt.Errorf("API key is required for Gemini provider")
	}

	// Set defaults
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}
	if config.RetryConfig.MaxRetries == 0 {
		config.RetryConfig = DefaultRetryConfig()
	}

	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	// Create client with API key
	client, err := genai.NewClient(ctx, option.WithAPIKey(config.APIKey))
	if err != nil {
		return nil, NewProviderError("gemini", "client_creation_failed",
			fmt.Sprintf("failed to create Gemini client: %v", err), false, err)
	}

	provider := &GeminiProvider{
		client: client,
		config: config,
		models: make(map[string]*genai.GenerativeModel),
	}

	return provider, nil
}

// Name returns the provider name
func (g *GeminiProvider) Name() string {
	return "gemini"
}

// GenerateContent generates content from a request
func (g *GeminiProvider) GenerateContent(ctx context.Context, req *GenerateRequest) (*GenerateResponse, error) {
	if req == nil {
		return nil, NewProviderError("gemini", "invalid_request", "request is nil", false, nil)
	}

	model, err := g.getModel(req.Model)
	if err != nil {
		return nil, err
	}

	// Configure generation settings
	if err := g.configureModel(model, req); err != nil {
		return nil, err
	}

	// Convert messages to Gemini format
	parts, err := g.convertMessagesToParts(req.Messages, req.SystemPrompt)
	if err != nil {
		return nil, err
	}

	// Start chat session if we have multiple messages
	if len(req.Messages) > 1 {
		return g.generateWithChat(ctx, model, req, parts)
	}

	// Single shot generation
	return g.generateSingle(ctx, model, req, parts)
}

// GenerateContentStream generates content with streaming
func (g *GeminiProvider) GenerateContentStream(ctx context.Context, req *GenerateRequest) (<-chan *StreamChunk, error) {
	if req == nil {
		return nil, NewProviderError("gemini", "invalid_request", "request is nil", false, nil)
	}

	model, err := g.getModel(req.Model)
	if err != nil {
		return nil, err
	}

	// Configure generation settings
	if err := g.configureModel(model, req); err != nil {
		return nil, err
	}

	// Convert messages to Gemini format
	parts, err := g.convertMessagesToParts(req.Messages, req.SystemPrompt)
	if err != nil {
		return nil, err
	}

	chunkChan := make(chan *StreamChunk, 10)

	go func() {
		defer close(chunkChan)

		var iter *genai.GenerateContentResponseIterator

		if len(req.Messages) > 1 {
			// Multi-turn conversation
			session := model.StartChat()

			// Add history (all but last message)
			for i := 0; i < len(req.Messages)-1; i++ {
				msg := req.Messages[i]
				content := []*genai.Content{
					{
						Parts: []genai.Part{genai.Text(msg.Content)},
						Role:  g.convertRole(msg.Role),
					},
				}
				session.History = append(session.History, content...)
			}

			// Send last message
			lastMsg := req.Messages[len(req.Messages)-1]
			iter = session.SendMessageStream(ctx, genai.Text(lastMsg.Content))
		} else {
			// Single message
			iter = model.GenerateContentStream(ctx, parts...)
		}

		var fullContent strings.Builder
		var usage *TokenUsage

		for {
			resp, err := iter.Next()
			if err != nil {
				if err.Error() != "iterator done" {
					chunkChan <- &StreamChunk{
						Error: NewProviderError("gemini", "stream_error",
							fmt.Sprintf("streaming error: %v", err), true, err),
						Done: true,
					}
				}
				break
			}

			chunk := &StreamChunk{}

			// Process candidates
			if len(resp.Candidates) > 0 {
				candidate := resp.Candidates[0]

				if candidate.Content != nil {
					for _, part := range candidate.Content.Parts {
						if text, ok := part.(genai.Text); ok {
							content := string(text)
							chunk.ContentDelta = content
							fullContent.WriteString(content)
						}

						// Handle function calls
						if funcCall, ok := part.(genai.FunctionCall); ok {
							toolCall := g.convertFunctionCallToToolCall(funcCall)
							chunk.ToolCallDelta = &ToolCallDelta{
								ID:   toolCall.ID,
								Type: toolCall.Type,
								Function: &struct {
									Name      string `json:"name,omitempty"`
									Arguments string `json:"arguments,omitempty"`
								}{
									Name: toolCall.Function.Name,
								},
							}
						}
					}
				}

				// Check finish reason
				if candidate.FinishReason != genai.FinishReasonUnspecified {
					finishReason := g.convertFinishReason(candidate.FinishReason)
					chunk.FinishReason = &finishReason
				}
			}

			// Add usage info (usually in last chunk)
			if resp.UsageMetadata != nil {
				usage = &TokenUsage{
					PromptTokens:     int(resp.UsageMetadata.PromptTokenCount),
					CompletionTokens: int(resp.UsageMetadata.CandidatesTokenCount),
					TotalTokens:      int(resp.UsageMetadata.TotalTokenCount),
				}
				chunk.Usage = usage
			}

			chunkChan <- chunk
		}

		// Send final chunk
		chunkChan <- &StreamChunk{
			Done:  true,
			Usage: usage,
		}
	}()

	return chunkChan, nil
}

// ListModels returns available models for this provider
func (g *GeminiProvider) ListModels(ctx context.Context) ([]ModelInfo, error) {
	// Note: The Gemini API doesn't expose a models list endpoint in the current SDK
	// We'll return the known available models
	models := []ModelInfo{
		{
			ID:            "gemini-1.5-pro",
			Name:          "Gemini 1.5 Pro",
			Description:   "High-performance multimodal model",
			ContextWindow: 2097152, // 2M tokens
			MaxTokens:     8192,
			Capabilities:  []string{"text", "function_calling", "streaming", "multimodal"},
		},
		{
			ID:            "gemini-1.5-flash",
			Name:          "Gemini 1.5 Flash",
			Description:   "Fast and efficient model for high-frequency tasks",
			ContextWindow: 1048576, // 1M tokens
			MaxTokens:     8192,
			Capabilities:  []string{"text", "function_calling", "streaming", "multimodal"},
		},
		{
			ID:            "gemini-1.0-pro",
			Name:          "Gemini 1.0 Pro",
			Description:   "Production-ready model for text tasks",
			ContextWindow: 30720,
			MaxTokens:     2048,
			Capabilities:  []string{"text", "function_calling", "streaming"},
		},
	}

	return models, nil
}

// ValidateConfig validates the provider configuration
func (g *GeminiProvider) ValidateConfig() error {
	if g.config == nil {
		return fmt.Errorf("config is nil")
	}

	if g.config.APIKey == "" {
		return fmt.Errorf("API key is required")
	}

	return nil
}

// Close closes the provider and cleans up resources
func (g *GeminiProvider) Close() error {
	if g.client != nil {
		return g.client.Close()
	}
	return nil
}

// Helper methods

func (g *GeminiProvider) getModel(modelName string) (*genai.GenerativeModel, error) {
	if modelName == "" {
		modelName = "gemini-1.5-pro" // Default model
	}

	g.modelsMu.RLock()
	if model, exists := g.models[modelName]; exists {
		g.modelsMu.RUnlock()
		return model, nil
	}
	g.modelsMu.RUnlock()

	g.modelsMu.Lock()
	defer g.modelsMu.Unlock()

	// Double-check after acquiring write lock
	if model, exists := g.models[modelName]; exists {
		return model, nil
	}

	model := g.client.GenerativeModel(modelName)
	g.models[modelName] = model

	return model, nil
}

func (g *GeminiProvider) configureModel(model *genai.GenerativeModel, req *GenerateRequest) error {
	// Set generation config
	config := &genai.GenerationConfig{}

	if req.Temperature != nil {
		config.Temperature = req.Temperature
	}

	if req.MaxTokens != nil {
		maxTokens := int32(*req.MaxTokens)
		config.MaxOutputTokens = &maxTokens
	}

	if req.TopP != nil {
		config.TopP = req.TopP
	}

	if req.TopK != nil {
		topK := int32(*req.TopK)
		config.TopK = &topK
	}

	if len(req.StopSequences) > 0 {
		config.StopSequences = req.StopSequences
	}

	model.GenerationConfig = *config

	// Configure tools if provided
	if len(req.Tools) > 0 {
		tools, err := g.convertToolsToGemini(req.Tools)
		if err != nil {
			return err
		}
		model.Tools = tools
	}

	return nil
}

func (g *GeminiProvider) convertMessagesToParts(messages []Message, systemPrompt string) ([]genai.Part, error) {
	var parts []genai.Part

	// Add system prompt if provided
	if systemPrompt != "" {
		parts = append(parts, genai.Text(systemPrompt))
	}

	// For single message, just convert to text
	if len(messages) == 1 {
		parts = append(parts, genai.Text(messages[0].Content))
	}

	return parts, nil
}

func (g *GeminiProvider) generateSingle(ctx context.Context, model *genai.GenerativeModel, req *GenerateRequest, parts []genai.Part) (*GenerateResponse, error) {
	resp, err := model.GenerateContent(ctx, parts...)
	if err != nil {
		return nil, NewProviderError("gemini", "generation_failed",
			fmt.Sprintf("content generation failed: %v", err), true, err)
	}

	return g.convertResponse(resp, req.Model)
}

func (g *GeminiProvider) generateWithChat(ctx context.Context, model *genai.GenerativeModel, req *GenerateRequest, parts []genai.Part) (*GenerateResponse, error) {
	session := model.StartChat()

	// Add message history (all but the last message)
	for i := 0; i < len(req.Messages)-1; i++ {
		msg := req.Messages[i]
		content := &genai.Content{
			Parts: []genai.Part{genai.Text(msg.Content)},
			Role:  g.convertRole(msg.Role),
		}
		session.History = append(session.History, content)
	}

	// Send the last message
	lastMsg := req.Messages[len(req.Messages)-1]
	resp, err := session.SendMessage(ctx, genai.Text(lastMsg.Content))
	if err != nil {
		return nil, NewProviderError("gemini", "chat_failed",
			fmt.Sprintf("chat message failed: %v", err), true, err)
	}

	return g.convertResponse(resp, req.Model)
}

func (g *GeminiProvider) convertResponse(resp *genai.GenerateContentResponse, model string) (*GenerateResponse, error) {
	if resp == nil || len(resp.Candidates) == 0 {
		return nil, NewProviderError("gemini", "empty_response", "no candidates in response", false, nil)
	}

	candidate := resp.Candidates[0]
	response := &GenerateResponse{
		Model: model,
	}

	// Extract content and tool calls
	if candidate.Content != nil {
		var contentParts []string
		var toolCalls []ToolCall

		for _, part := range candidate.Content.Parts {
			switch p := part.(type) {
			case genai.Text:
				contentParts = append(contentParts, string(p))
			case genai.FunctionCall:
				toolCall := g.convertFunctionCallToToolCall(p)
				toolCalls = append(toolCalls, toolCall)
			}
		}

		response.Content = strings.Join(contentParts, "")
		response.ToolCalls = toolCalls
	}

	// Set finish reason
	if candidate.FinishReason != genai.FinishReasonUnspecified {
		response.FinishReason = g.convertFinishReason(candidate.FinishReason)
	}

	// Set usage information
	if resp.UsageMetadata != nil {
		response.Usage = TokenUsage{
			PromptTokens:     int(resp.UsageMetadata.PromptTokenCount),
			CompletionTokens: int(resp.UsageMetadata.CandidatesTokenCount),
			TotalTokens:      int(resp.UsageMetadata.TotalTokenCount),
		}
	}

	return response, nil
}

func (g *GeminiProvider) convertRole(role MessageRole) string {
	switch role {
	case RoleUser:
		return "user"
	case RoleAssistant:
		return "model" // Gemini uses "model" for assistant
	case RoleSystem:
		return "user" // System messages are typically sent as user messages with special formatting
	default:
		return "user"
	}
}

func (g *GeminiProvider) convertFinishReason(reason genai.FinishReason) FinishReason {
	switch reason {
	case genai.FinishReasonStop:
		return FinishReasonStop
	case genai.FinishReasonMaxTokens:
		return FinishReasonLength
	case genai.FinishReasonSafety:
		return FinishReasonContentFilter
	case genai.FinishReasonRecitation:
		return FinishReasonContentFilter
	default:
		return FinishReasonStop
	}
}

func (g *GeminiProvider) convertToolsToGemini(tools []ToolDefinition) ([]*genai.Tool, error) {
	var geminiTools []*genai.Tool

	for _, tool := range tools {
		if tool.Type != "function" {
			continue
		}

		// Convert function parameters to schema
		schema, err := g.convertParametersToSchema(tool.Function.Parameters)
		if err != nil {
			return nil, fmt.Errorf("failed to convert tool parameters: %w", err)
		}

		funcDecl := &genai.FunctionDeclaration{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			Parameters:  schema,
		}

		geminiTool := &genai.Tool{
			FunctionDeclarations: []*genai.FunctionDeclaration{funcDecl},
		}

		geminiTools = append(geminiTools, geminiTool)
	}

	return geminiTools, nil
}

func (g *GeminiProvider) convertParametersToSchema(params map[string]interface{}) (*genai.Schema, error) {
	// Handle the conversion of type strings to genai.Type
	if typeStr, ok := params["type"].(string); ok {
		// Convert string type to genai.Type
		var schemaType genai.Type
		switch typeStr {
		case "object":
			schemaType = genai.TypeObject
		case "array":
			schemaType = genai.TypeArray
		case "string":
			schemaType = genai.TypeString
		case "number":
			schemaType = genai.TypeNumber
		case "integer":
			schemaType = genai.TypeInteger
		case "boolean":
			schemaType = genai.TypeBoolean
		default:
			schemaType = genai.TypeString // Default to string
		}

		schema := &genai.Schema{
			Type: schemaType,
		}

		// Handle properties for object type
		if schemaType == genai.TypeObject {
			if props, ok := params["properties"].(map[string]interface{}); ok {
				properties := make(map[string]*genai.Schema)
				for propName, propValue := range props {
					if propMap, ok := propValue.(map[string]interface{}); ok {
						propSchema, err := g.convertParametersToSchema(propMap)
						if err != nil {
							return nil, err
						}
						properties[propName] = propSchema
					}
				}
				schema.Properties = properties
			}

			// Handle required fields
			if required, ok := params["required"].([]string); ok {
				schema.Required = required
			} else if required, ok := params["required"].([]interface{}); ok {
				requiredStrings := make([]string, 0, len(required))
				for _, r := range required {
					if s, ok := r.(string); ok {
						requiredStrings = append(requiredStrings, s)
					}
				}
				schema.Required = requiredStrings
			}
		}

		// Handle description
		if desc, ok := params["description"].(string); ok {
			schema.Description = desc
		}

		return schema, nil
	}

	// Fallback: try to unmarshal directly (shouldn't happen normally)
	schemaBytes, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}

	var schema genai.Schema
	if err := json.Unmarshal(schemaBytes, &schema); err != nil {
		return nil, err
	}

	return &schema, nil
}

func (g *GeminiProvider) convertFunctionCallToToolCall(funcCall genai.FunctionCall) ToolCall {
	// Convert function call arguments to map
	args := make(map[string]interface{})
	for key, value := range funcCall.Args {
		args[key] = value
	}

	return ToolCall{
		ID:   fmt.Sprintf("call_%s_%d", funcCall.Name, time.Now().UnixNano()),
		Type: "function",
		Function: ToolCallFunction{
			Name:      funcCall.Name,
			Arguments: args,
		},
	}
}
