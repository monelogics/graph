package mlgraph

import (
	"context"
	"fmt"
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

// Execute runs the LLM call (placeholder - actual implementation in llm package)
func (n *LLMNode) Execute(ctx context.Context, state *State) error {
	// This will be implemented when we add Gemini integration
	// For now, just validate and set a placeholder response
	
	if n.OutputKey == "" {
		return fmt.Errorf("LLM node %s must have an output key", n.ID)
	}

	// Placeholder: In real implementation, this would call the LLM
	state.Set(n.OutputKey, fmt.Sprintf("LLM response from %s/%s", n.Provider, n.Model))
	
	return nil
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