package mlgraph

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/monelogics/ml-graph/llm"
)

// NodeType represents the type of a node
type NodeType string

const (
	NodeTypeStart       NodeType = "start"
	NodeTypeEnd         NodeType = "end"
	NodeTypeFunction    NodeType = "function"
	NodeTypeLLM         NodeType = "llm"
	NodeTypeConditional NodeType = "conditional"
	NodeTypeParallel    NodeType = "parallel"
	NodeTypeSubgraph    NodeType = "subgraph"
	NodeTypeCode        NodeType = "code"
)

// Node represents a computational unit in the graph
type Node interface {
	// Execute runs the node's logic
	Execute(ctx context.Context, state *State) error
	// GetType returns the node type
	GetType() NodeType
	// GetID returns the node's unique identifier
	GetID() string
	// Validate checks if the node is properly configured
	Validate() error
}

// BaseNode provides common functionality for all nodes
type BaseNode struct {
	ID          string
	Type        NodeType
	Name        string
	Description string
	Metadata    map[string]any
}

// GetID returns the node's ID
func (n *BaseNode) GetID() string {
	return n.ID
}

// GetType returns the node's type
func (n *BaseNode) GetType() NodeType {
	return n.Type
}

// StartNode marks the beginning of a graph execution
type StartNode struct {
	BaseNode
}

// NewStartNode creates a new start node
func NewStartNode(id string) *StartNode {
	return &StartNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeStart,
			Name:     "Start",
			Metadata: make(map[string]any),
		},
	}
}

// Execute for StartNode does nothing but marks the start
func (n *StartNode) Execute(ctx context.Context, state *State) error {
	state.SetMetadata("start_node", n.ID)
	return nil
}

// Validate checks if the start node is valid
func (n *StartNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("start node must have an ID")
	}
	return nil
}

// EndNode marks the end of a graph execution
type EndNode struct {
	BaseNode
}

// NewEndNode creates a new end node
func NewEndNode(id string) *EndNode {
	return &EndNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeEnd,
			Name:     "End",
			Metadata: make(map[string]any),
		},
	}
}

// Execute for EndNode marks completion
func (n *EndNode) Execute(ctx context.Context, state *State) error {
	state.SetMetadata("end_node", n.ID)
	state.SetMetadata("completed", true)
	return nil
}

// Validate checks if the end node is valid
func (n *EndNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("end node must have an ID")
	}
	return nil
}

// FunctionNode executes a user-defined function
type FunctionNode struct {
	BaseNode
	Function func(context.Context, *State) error
	// InputKeys specifies which state keys this function needs
	InputKeys []string
	// OutputKeys specifies which state keys this function produces
	OutputKeys []string
}

// NewFunctionNode creates a new function node
func NewFunctionNode(id string, fn func(context.Context, *State) error) *FunctionNode {
	return &FunctionNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeFunction,
			Name:     "Function",
			Metadata: make(map[string]any),
		},
		Function:   fn,
		InputKeys:  []string{},
		OutputKeys: []string{},
	}
}

// Execute runs the function
func (n *FunctionNode) Execute(ctx context.Context, state *State) error {
	if n.Function == nil {
		return fmt.Errorf("function node %s has no function defined", n.ID)
	}

	// Check for required input keys
	for _, key := range n.InputKeys {
		if _, exists := state.Get(key); !exists {
			return fmt.Errorf("required input key %s not found in state", key)
		}
	}

	// Execute the function
	if err := n.Function(ctx, state); err != nil {
		return fmt.Errorf("function node %s failed: %w", n.ID, err)
	}

	// Verify output keys were produced
	for _, key := range n.OutputKeys {
		if _, exists := state.Get(key); !exists {
			return fmt.Errorf("expected output key %s not produced by function", key)
		}
	}

	return nil
}

// Validate checks if the function node is valid
func (n *FunctionNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("function node must have an ID")
	}
	if n.Function == nil {
		return fmt.Errorf("function node %s must have a function", n.ID)
	}
	return nil
}

// LLMNode represents a node that makes LLM calls
type LLMNode struct {
	BaseNode
	// Provider specifies the LLM provider (e.g., "gemini")
	Provider string
	// Model specifies the model to use
	Model string
	// PromptTemplate is a template for generating prompts
	PromptTemplate string
	// SystemPrompt is the system prompt for the LLM
	SystemPrompt string
	// InputKeys are the state keys to use in the prompt
	InputKeys []string
	// OutputKey is where to store the LLM response
	OutputKey string
	// Temperature controls randomness (0.0 to 1.0)
	Temperature float32
	// MaxTokens limits the response length
	MaxTokens int
	// Tools available for function calling
	Tools []Tool
	// Streaming enables streaming response
	Streaming bool
	// StreamOutputKey is where to store streaming chunks (optional)
	StreamOutputKey string
	// ProviderConfig holds provider-specific configuration
	ProviderConfig *llm.ProviderConfig
	// Variables for prompt templating
	Variables map[string]interface{}
	// ConversationKey specifies the state key for conversation history
	ConversationKey string
}

// Tool represents a function that can be called by the LLM
type Tool struct {
	Name        string
	Description string
	Parameters  map[string]ToolParameter
	Function    func(map[string]any) (any, error)
}

// ToolParameter describes a tool parameter
type ToolParameter struct {
	Type        string // "string", "number", "boolean", "object", "array"
	Description string
	Required    bool
	Default     any
}

// NewLLMNode creates a new LLM node
func NewLLMNode(id, provider, model string) *LLMNode {
	return &LLMNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeLLM,
			Name:     "LLM",
			Metadata: make(map[string]any),
		},
		Provider:    provider,
		Model:       model,
		Temperature: 0.7,
		MaxTokens:   1000,
		InputKeys:   []string{},
		Tools:       []Tool{},
	}
}

// Execute runs the LLM call using the configured provider
func (n *LLMNode) Execute(ctx context.Context, state *State) error {
	if n.OutputKey == "" {
		return fmt.Errorf("LLM node %s must have an output key", n.ID)
	}

	// Create or get LLM provider
	provider, err := n.getProvider()
	if err != nil {
		return fmt.Errorf("failed to get LLM provider: %w", err)
	}

	// Build the request
	req, err := n.buildRequest(state)
	if err != nil {
		return fmt.Errorf("failed to build LLM request: %w", err)
	}

	// Execute LLM call
	if n.Streaming {
		return n.executeStreaming(ctx, provider, req, state)
	}
	return n.executeNonStreaming(ctx, provider, req, state)
}

// getProvider returns the LLM provider for this node
func (n *LLMNode) getProvider() (llm.Provider, error) {
	// Try to get existing provider from global registry
	if provider, exists := llm.GetProvider(fmt.Sprintf("%s_%s", n.Provider, n.ID)); exists {
		return provider, nil
	}

	// Create new provider
	config := n.ProviderConfig
	if config == nil {
		config = &llm.ProviderConfig{
			Timeout:     30 * time.Second,
			RetryConfig: llm.DefaultRetryConfig(),
		}
	}

	provider, err := llm.CreateProvider(n.Provider, config)
	if err != nil {
		return nil, err
	}

	// Register provider for reuse
	llm.RegisterProvider(fmt.Sprintf("%s_%s", n.Provider, n.ID), provider)
	return provider, nil
}

// buildRequest builds the LLM request from the node configuration and state
func (n *LLMNode) buildRequest(state *State) (*llm.GenerateRequest, error) {
	req := &llm.GenerateRequest{
		Model: n.Model,
	}

	// Set generation parameters
	if n.Temperature > 0 {
		req.Temperature = &n.Temperature
	}
	if n.MaxTokens > 0 {
		req.MaxTokens = &n.MaxTokens
	}
	req.Stream = n.Streaming

	// Handle conversation history
	if n.ConversationKey != "" {
		if history, exists := state.Get(n.ConversationKey); exists {
			if messages, ok := history.([]llm.Message); ok {
				req.Messages = messages
			}
		}
	}

	// Add tools if configured
	if len(n.Tools) > 0 {
		toolDefs, err := n.convertToolsToLLMFormat()
		if err != nil {
			return nil, fmt.Errorf("failed to convert tools: %w", err)
		}
		req.Tools = toolDefs
	}

	// Build prompt from template or direct content
	if n.PromptTemplate != "" {
		return n.buildFromTemplate(req, state)
	}

	return n.buildFromInputs(req, state)
}

// buildFromTemplate builds request using prompt template
func (n *LLMNode) buildFromTemplate(req *llm.GenerateRequest, state *State) (*llm.GenerateRequest, error) {
	// Create prompt builder
	builder := llm.NewPromptBuilder()

	// Set system prompt if provided
	if n.SystemPrompt != "" {
		builder.SystemPrompt(n.SystemPrompt)
	}

	// Set user prompt from template
	builder.UserPrompt(n.PromptTemplate)

	// Collect variables from state and node variables
	variables := make(map[string]interface{})

	// Add node variables
	if n.Variables != nil {
		for k, v := range n.Variables {
			variables[k] = v
		}
	}

	// Add input keys from state
	for _, key := range n.InputKeys {
		if value, exists := state.Get(key); exists {
			variables[key] = value
		}
	}

	// Add all state data if no specific input keys
	if len(n.InputKeys) == 0 {
		for key, value := range state.All() {
			variables[key] = value
		}
	}

	builder.SetVariables(variables)

	// Build the final request
	builtReq, err := builder.Build()
	if err != nil {
		return nil, err
	}

	// Merge with existing request
	req.Messages = append(req.Messages, builtReq.Messages...)
	if builtReq.SystemPrompt != "" {
		req.SystemPrompt = builtReq.SystemPrompt
	}

	return req, nil
}

// buildFromInputs builds request from input keys and prompts
func (n *LLMNode) buildFromInputs(req *llm.GenerateRequest, state *State) (*llm.GenerateRequest, error) {
	// Add system prompt
	if n.SystemPrompt != "" {
		req.SystemPrompt = n.SystemPrompt
	}

	// Build user message from input keys
	var userContent []string
	for _, key := range n.InputKeys {
		if value, exists := state.Get(key); exists {
			userContent = append(userContent, fmt.Sprintf("%s: %v", key, value))
		}
	}

	// If no input keys specified, create a generic message
	if len(userContent) == 0 {
		userContent = append(userContent, "Please respond based on the current context.")
	}

	req.Messages = append(req.Messages, llm.Message{
		Role:    llm.RoleUser,
		Content: strings.Join(userContent, "\n"),
	})

	return req, nil
}

// executeNonStreaming executes a non-streaming LLM call
func (n *LLMNode) executeNonStreaming(ctx context.Context, provider llm.Provider, req *llm.GenerateRequest, state *State) error {
	response, err := provider.GenerateContent(ctx, req)
	if err != nil {
		return fmt.Errorf("LLM generation failed: %w", err)
	}

	// Store the response
	state.Set(n.OutputKey, response.Content)

	// Store additional response metadata
	state.Set(n.OutputKey+"_usage", response.Usage)
	state.Set(n.OutputKey+"_finish_reason", string(response.FinishReason))

	// Handle tool calls if present
	if len(response.ToolCalls) > 0 {
		state.Set(n.OutputKey+"_tool_calls", response.ToolCalls)

		// Execute tool calls if configured
		if len(n.Tools) > 0 {
			toolResults, err := n.executeToolCalls(response.ToolCalls, state)
			if err != nil {
				return fmt.Errorf("tool execution failed: %w", err)
			}
			state.Set(n.OutputKey+"_tool_results", toolResults)

			// If we have tool results, we might want to continue the conversation
			if n.ConversationKey != "" {
				n.updateConversationWithToolResults(state, req.Messages, response, toolResults)
			}
		}

		// Update conversation history if configured
		if n.ConversationKey != "" {
			n.updateConversationHistory(state, req.Messages, response)
		}
	}

	return nil
}

// executeStreaming executes a streaming LLM call
func (n *LLMNode) executeStreaming(ctx context.Context, provider llm.Provider, req *llm.GenerateRequest, state *State) error {
	chunkChan, err := provider.GenerateContentStream(ctx, req)
	if err != nil {
		return fmt.Errorf("LLM streaming failed: %w", err)
	}

	var fullContent strings.Builder
	var chunks []llm.StreamChunk
	var finalUsage *llm.TokenUsage
	var finalFinishReason *llm.FinishReason

	// Process stream chunks
	for chunk := range chunkChan {
		if chunk.Error != nil {
			return fmt.Errorf("streaming error: %w", chunk.Error)
		}

		chunks = append(chunks, *chunk)

		if chunk.ContentDelta != "" {
			fullContent.WriteString(chunk.ContentDelta)

			// Store intermediate content if streaming output key is configured
			if n.StreamOutputKey != "" {
				state.Set(n.StreamOutputKey, chunk)
			}
		}

		if chunk.Usage != nil {
			finalUsage = chunk.Usage
		}

		if chunk.FinishReason != nil {
			finalFinishReason = chunk.FinishReason
		}

		if chunk.Done {
			break
		}
	}

	// Store final results
	state.Set(n.OutputKey, fullContent.String())

	if finalUsage != nil {
		state.Set(n.OutputKey+"_usage", *finalUsage)
	}

	if finalFinishReason != nil {
		state.Set(n.OutputKey+"_finish_reason", string(*finalFinishReason))
	}

	// Store all chunks if streaming output is configured
	if n.StreamOutputKey != "" {
		state.Set(n.StreamOutputKey+"_all", chunks)
	}

	return nil
}

// updateConversationHistory updates the conversation history in state
func (n *LLMNode) updateConversationHistory(state *State, messages []llm.Message, response *llm.GenerateResponse) {
	// Get existing history
	var history []llm.Message
	if existing, exists := state.Get(n.ConversationKey); exists {
		if msgs, ok := existing.([]llm.Message); ok {
			history = msgs
		}
	}

	// Add new messages
	history = append(history, messages...)

	// Add response as assistant message
	assistantMsg := llm.Message{
		Role:    llm.RoleAssistant,
		Content: response.Content,
	}

	if len(response.ToolCalls) > 0 {
		assistantMsg.ToolCalls = response.ToolCalls
	}

	history = append(history, assistantMsg)

	// Store updated history
	state.Set(n.ConversationKey, history)
}

// SetVariable sets a template variable
func (n *LLMNode) SetVariable(key string, value interface{}) *LLMNode {
	if n.Variables == nil {
		n.Variables = make(map[string]interface{})
	}
	n.Variables[key] = value
	return n
}

// SetVariables sets multiple template variables
func (n *LLMNode) SetVariables(variables map[string]interface{}) *LLMNode {
	if n.Variables == nil {
		n.Variables = make(map[string]interface{})
	}
	for k, v := range variables {
		n.Variables[k] = v
	}
	return n
}

// EnableStreaming enables streaming mode
func (n *LLMNode) EnableStreaming(streamOutputKey string) *LLMNode {
	n.Streaming = true
	n.StreamOutputKey = streamOutputKey
	return n
}

// SetProviderConfig sets the provider configuration
func (n *LLMNode) SetProviderConfig(config *llm.ProviderConfig) *LLMNode {
	n.ProviderConfig = config
	return n
}

// SetConversationHistory sets the conversation history key
func (n *LLMNode) SetConversationHistory(key string) *LLMNode {
	n.ConversationKey = key
	return n
}

// AddTool adds a tool to the LLM node
func (n *LLMNode) AddTool(tool Tool) *LLMNode {
	n.Tools = append(n.Tools, tool)
	return n
}

// AddTools adds multiple tools to the LLM node
func (n *LLMNode) AddTools(tools []Tool) *LLMNode {
	n.Tools = append(n.Tools, tools...)
	return n
}

// convertToolsToLLMFormat converts node tools to LLM format
func (n *LLMNode) convertToolsToLLMFormat() ([]llm.ToolDefinition, error) {
	var toolDefs []llm.ToolDefinition

	for _, tool := range n.Tools {
		// Convert tool parameters to JSON schema
		parameters := make(map[string]interface{})
		properties := make(map[string]interface{})
		required := []string{}

		for paramName, param := range tool.Parameters {
			paramSchema := map[string]interface{}{
				"type":        param.Type,
				"description": param.Description,
			}

			if param.Default != nil {
				paramSchema["default"] = param.Default
			}

			properties[paramName] = paramSchema

			if param.Required {
				required = append(required, paramName)
			}
		}

		parameters["type"] = "object"
		parameters["properties"] = properties
		if len(required) > 0 {
			parameters["required"] = required
		}

		toolDef := llm.ToolDefinition{
			Type: "function",
			Function: llm.FunctionDefinition{
				Name:        tool.Name,
				Description: tool.Description,
				Parameters:  parameters,
			},
		}

		toolDefs = append(toolDefs, toolDef)
	}

	return toolDefs, nil
}

// executeToolCalls executes tool calls from the LLM
func (n *LLMNode) executeToolCalls(toolCalls []llm.ToolCall, state *State) ([]llm.ToolResult, error) {
	var results []llm.ToolResult

	for _, toolCall := range toolCalls {
		if toolCall.Type != "function" {
			continue
		}

		// Find the corresponding tool
		var tool *Tool
		for i := range n.Tools {
			if n.Tools[i].Name == toolCall.Function.Name {
				tool = &n.Tools[i]
				break
			}
		}

		if tool == nil {
			result := llm.ToolResult{
				ToolCallID: toolCall.ID,
				Error:      fmt.Sprintf("tool %s not found", toolCall.Function.Name),
			}
			results = append(results, result)
			continue
		}

		// Execute the tool
		output, err := tool.Function(toolCall.Function.Arguments)
		result := llm.ToolResult{
			ToolCallID: toolCall.ID,
			Content:    output,
		}

		if err != nil {
			result.Error = err.Error()
		}

		results = append(results, result)

		// Store individual tool result in state for debugging
		resultKey := fmt.Sprintf("%s_tool_%s_result", n.OutputKey, tool.Name)
		state.Set(resultKey, result)
	}

	return results, nil
}

// updateConversationWithToolResults updates conversation with tool call results
func (n *LLMNode) updateConversationWithToolResults(state *State, messages []llm.Message, response *llm.GenerateResponse, toolResults []llm.ToolResult) {
	// Get existing history
	var history []llm.Message
	if existing, exists := state.Get(n.ConversationKey); exists {
		if msgs, ok := existing.([]llm.Message); ok {
			history = msgs
		}
	}

	// Add original messages
	history = append(history, messages...)

	// Add assistant message with tool calls
	assistantMsg := llm.Message{
		Role:      llm.RoleAssistant,
		Content:   response.Content,
		ToolCalls: response.ToolCalls,
	}
	history = append(history, assistantMsg)

	// Add tool result messages
	for _, result := range toolResults {
		toolMsg := llm.Message{
			Role:        llm.RoleTool,
			Content:     fmt.Sprintf("%v", result.Content),
			ToolResults: []llm.ToolResult{result},
		}
		if result.Error != "" {
			toolMsg.Content = fmt.Sprintf("Error: %s", result.Error)
		}
		history = append(history, toolMsg)
	}

	// Store updated history
	state.Set(n.ConversationKey, history)
}

// Validate checks if the LLM node is valid
func (n *LLMNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("LLM node must have an ID")
	}
	if n.Provider == "" {
		return fmt.Errorf("LLM node %s must have a provider", n.ID)
	}
	if n.Model == "" {
		return fmt.Errorf("LLM node %s must have a model", n.ID)
	}
	if n.OutputKey == "" {
		return fmt.Errorf("LLM node %s must have an output key", n.ID)
	}
	if n.Temperature < 0 || n.Temperature > 2 {
		return fmt.Errorf("LLM node %s temperature must be between 0 and 2", n.ID)
	}

	// Validate that we have either a template or input keys
	if n.PromptTemplate == "" && len(n.InputKeys) == 0 {
		return fmt.Errorf("LLM node %s must have either a prompt template or input keys", n.ID)
	}

	return nil
}

// ConditionalNode makes decisions based on state
type ConditionalNode struct {
	BaseNode
	// Condition is a function that returns the next node ID based on state
	Condition func(*State) (string, error)
	// Branches maps condition results to node IDs
	Branches map[string]string
	// Default is the node to go to if no branch matches
	Default string
}

// NewConditionalNode creates a new conditional node
func NewConditionalNode(id string, condition func(*State) (string, error)) *ConditionalNode {
	return &ConditionalNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeConditional,
			Name:     "Conditional",
			Metadata: make(map[string]any),
		},
		Condition: condition,
		Branches:  make(map[string]string),
	}
}

// Execute evaluates the condition and determines the next node
func (n *ConditionalNode) Execute(ctx context.Context, state *State) error {
	if n.Condition == nil {
		return fmt.Errorf("conditional node %s has no condition", n.ID)
	}

	result, err := n.Condition(state)
	if err != nil {
		return fmt.Errorf("conditional node %s condition failed: %w", n.ID, err)
	}

	// Store the decision in state for routing
	state.SetMetadata(fmt.Sprintf("conditional_%s_result", n.ID), result)

	// Find the next node
	nextNode, exists := n.Branches[result]
	if !exists && n.Default != "" {
		nextNode = n.Default
	} else if !exists {
		return fmt.Errorf("conditional node %s: no branch for result %s and no default", n.ID, result)
	}

	state.SetMetadata(fmt.Sprintf("conditional_%s_next", n.ID), nextNode)

	return nil
}

// Validate checks if the conditional node is valid
func (n *ConditionalNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("conditional node must have an ID")
	}
	if n.Condition == nil {
		return fmt.Errorf("conditional node %s must have a condition", n.ID)
	}
	if len(n.Branches) == 0 && n.Default == "" {
		return fmt.Errorf("conditional node %s must have at least one branch or a default", n.ID)
	}
	return nil
}

// AddBranch adds a branch to the conditional node
func (n *ConditionalNode) AddBranch(condition, targetNodeID string) {
	n.Branches[condition] = targetNodeID
}

// SetDefault sets the default branch
func (n *ConditionalNode) SetDefault(targetNodeID string) {
	n.Default = targetNodeID
}

// ParallelNode executes multiple nodes in parallel
type ParallelNode struct {
	BaseNode
	// NodeIDs to execute in parallel
	NodeIDs []string
	// WaitAll determines if we wait for all nodes or just one
	WaitAll bool
	// MaxConcurrency limits parallel execution
	MaxConcurrency int
}

// NewParallelNode creates a new parallel node
func NewParallelNode(id string, nodeIDs []string) *ParallelNode {
	return &ParallelNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeParallel,
			Name:     "Parallel",
			Metadata: make(map[string]any),
		},
		NodeIDs:        nodeIDs,
		WaitAll:        true,
		MaxConcurrency: 10,
	}
}

// Execute runs nodes in parallel (placeholder - actual implementation in executor)
func (n *ParallelNode) Execute(ctx context.Context, state *State) error {
	// This will be properly implemented in the executor
	// For now, just mark that parallel execution was requested
	state.SetMetadata(fmt.Sprintf("parallel_%s_nodes", n.ID), n.NodeIDs)
	return nil
}

// Validate checks if the parallel node is valid
func (n *ParallelNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("parallel node must have an ID")
	}
	if len(n.NodeIDs) == 0 {
		return fmt.Errorf("parallel node %s must have at least one node to execute", n.ID)
	}
	if n.MaxConcurrency < 1 {
		return fmt.Errorf("parallel node %s max concurrency must be at least 1", n.ID)
	}
	return nil
}

// SubgraphNode represents a nested graph
type SubgraphNode struct {
	BaseNode
	// GraphID references another graph
	GraphID string
	// InputMapping maps parent state keys to subgraph state keys
	InputMapping map[string]string
	// OutputMapping maps subgraph state keys to parent state keys
	OutputMapping map[string]string
}

// NewSubgraphNode creates a new subgraph node
func NewSubgraphNode(id, graphID string) *SubgraphNode {
	return &SubgraphNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeSubgraph,
			Name:     "Subgraph",
			Metadata: make(map[string]any),
		},
		GraphID:       graphID,
		InputMapping:  make(map[string]string),
		OutputMapping: make(map[string]string),
	}
}

// Execute runs the subgraph (placeholder - actual implementation in executor)
func (n *SubgraphNode) Execute(ctx context.Context, state *State) error {
	// This will be properly implemented in the executor
	// For now, just mark that subgraph execution was requested
	state.SetMetadata(fmt.Sprintf("subgraph_%s_id", n.ID), n.GraphID)
	return nil
}

// Validate checks if the subgraph node is valid
func (n *SubgraphNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("subgraph node must have an ID")
	}
	if n.GraphID == "" {
		return fmt.Errorf("subgraph node %s must reference a graph", n.ID)
	}
	return nil
}

// NodeBuilder provides a fluent interface for building nodes
type NodeBuilder struct {
	node Node
}

// NewNodeBuilder creates a new node builder
func NewNodeBuilder(nodeType NodeType, id string) *NodeBuilder {
	var node Node

	switch nodeType {
	case NodeTypeStart:
		node = NewStartNode(id)
	case NodeTypeEnd:
		node = NewEndNode(id)
	case NodeTypeFunction:
		node = NewFunctionNode(id, nil)
	case NodeTypeLLM:
		node = NewLLMNode(id, "", "")
	case NodeTypeConditional:
		node = NewConditionalNode(id, nil)
	case NodeTypeParallel:
		node = NewParallelNode(id, []string{})
	case NodeTypeSubgraph:
		node = NewSubgraphNode(id, "")
	case NodeTypeCode:
		node = NewCodeNode(id, "")
	default:
		return nil
	}

	return &NodeBuilder{node: node}
}

// WithName sets the node name
func (b *NodeBuilder) WithName(name string) *NodeBuilder {
	switch n := b.node.(type) {
	case *StartNode:
		n.BaseNode.Name = name
	case *EndNode:
		n.BaseNode.Name = name
	case *FunctionNode:
		n.BaseNode.Name = name
	case *LLMNode:
		n.BaseNode.Name = name
	case *ConditionalNode:
		n.BaseNode.Name = name
	case *ParallelNode:
		n.BaseNode.Name = name
	case *SubgraphNode:
		n.BaseNode.Name = name
	case *CodeNode:
		n.BaseNode.Name = name
	}
	return b
}

// WithDescription sets the node description
func (b *NodeBuilder) WithDescription(desc string) *NodeBuilder {
	switch n := b.node.(type) {
	case *StartNode:
		n.BaseNode.Description = desc
	case *EndNode:
		n.BaseNode.Description = desc
	case *FunctionNode:
		n.BaseNode.Description = desc
	case *LLMNode:
		n.BaseNode.Description = desc
	case *ConditionalNode:
		n.BaseNode.Description = desc
	case *ParallelNode:
		n.BaseNode.Description = desc
	case *SubgraphNode:
		n.BaseNode.Description = desc
	case *CodeNode:
		n.BaseNode.Description = desc
	}
	return b
}

// WithFunction sets the function for a FunctionNode
func (b *NodeBuilder) WithFunction(fn func(context.Context, *State) error) *NodeBuilder {
	if n, ok := b.node.(*FunctionNode); ok {
		n.Function = fn
	}
	return b
}

// WithLLMConfig configures an LLMNode
func (b *NodeBuilder) WithLLMConfig(provider, model string, temperature float32) *NodeBuilder {
	if n, ok := b.node.(*LLMNode); ok {
		n.Provider = provider
		n.Model = model
		n.Temperature = temperature
	}
	return b
}

// WithCondition sets the condition for a ConditionalNode
func (b *NodeBuilder) WithCondition(condition func(*State) (string, error)) *NodeBuilder {
	if n, ok := b.node.(*ConditionalNode); ok {
		n.Condition = condition
	}
	return b
}

// Build returns the constructed node
func (b *NodeBuilder) Build() (Node, error) {
	if err := b.node.Validate(); err != nil {
		return nil, err
	}
	return b.node, nil
}
