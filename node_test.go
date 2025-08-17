package mlgraph

import (
	"context"
	"errors"
	"fmt"
	"testing"
)

func TestStartNode(t *testing.T) {
	node := NewStartNode("start")

	if node.GetID() != "start" {
		t.Errorf("Expected ID 'start', got %s", node.GetID())
	}

	if node.GetType() != NodeTypeStart {
		t.Errorf("Expected type %s, got %s", NodeTypeStart, node.GetType())
	}

	// Test execution
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute start node: %v", err)
	}

	startID, exists := state.GetMetadata("start_node")
	if !exists || startID != "start" {
		t.Error("Start node did not set metadata correctly")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid start node failed validation: %v", err)
	}

	// Test invalid node
	invalidNode := &StartNode{BaseNode: BaseNode{ID: ""}}
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without ID")
	}
}

func TestEndNode(t *testing.T) {
	node := NewEndNode("end")

	if node.GetID() != "end" {
		t.Errorf("Expected ID 'end', got %s", node.GetID())
	}

	if node.GetType() != NodeTypeEnd {
		t.Errorf("Expected type %s, got %s", NodeTypeEnd, node.GetType())
	}

	// Test execution
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute end node: %v", err)
	}

	endID, exists := state.GetMetadata("end_node")
	if !exists || endID != "end" {
		t.Error("End node did not set end_node metadata")
	}

	completed, exists := state.GetMetadata("completed")
	if !exists || completed != true {
		t.Error("End node did not set completed flag")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid end node failed validation: %v", err)
	}

	// Test invalid node
	invalidNode := &EndNode{BaseNode: BaseNode{ID: ""}}
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without ID")
	}
}

func TestFunctionNode(t *testing.T) {
	called := false
	fn := func(ctx context.Context, state *State) error {
		called = true
		state.Set("result", "executed")
		return nil
	}

	node := NewFunctionNode("func", fn)

	if node.GetType() != NodeTypeFunction {
		t.Errorf("Expected type %s, got %s", NodeTypeFunction, node.GetType())
	}

	// Test execution
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute function node: %v", err)
	}

	if !called {
		t.Error("Function was not called")
	}

	result, exists := state.Get("result")
	if !exists || result != "executed" {
		t.Error("Function did not set state correctly")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid function node failed validation: %v", err)
	}

	// Test node without function
	emptyNode := NewFunctionNode("empty", nil)
	if err := emptyNode.Validate(); err == nil {
		t.Error("Expected validation error for node without function")
	}

	if err := emptyNode.Execute(context.Background(), state); err == nil {
		t.Error("Expected execution error for node without function")
	}
}

func TestFunctionNodeWithInputOutput(t *testing.T) {
	fn := func(ctx context.Context, state *State) error {
		a, _ := state.GetInt("input_a")
		b, _ := state.GetInt("input_b")
		state.Set("sum", a+b)
		return nil
	}

	node := NewFunctionNode("adder", fn)
	node.InputKeys = []string{"input_a", "input_b"}
	node.OutputKeys = []string{"sum"}

	// Test with missing inputs
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err == nil {
		t.Error("Expected error for missing input keys")
	}

	// Test with all inputs
	state.Set("input_a", 5)
	state.Set("input_b", 3)
	err = node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute with valid inputs: %v", err)
	}

	sum, _ := state.GetInt("sum")
	if sum != 8 {
		t.Errorf("Expected sum=8, got %d", sum)
	}

	// Test with function that doesn't produce expected output
	badFn := func(ctx context.Context, state *State) error {
		// Don't produce the expected output
		return nil
	}

	badNode := NewFunctionNode("bad", badFn)
	badNode.OutputKeys = []string{"missing_output"}

	err = badNode.Execute(context.Background(), state)
	if err == nil {
		t.Error("Expected error for missing output keys")
	}
}

func TestFunctionNodeError(t *testing.T) {
	expectedErr := errors.New("function error")
	fn := func(ctx context.Context, state *State) error {
		return expectedErr
	}

	node := NewFunctionNode("error", fn)
	state := NewState()

	err := node.Execute(context.Background(), state)
	if err == nil {
		t.Error("Expected error from function")
	}

	if !errors.Is(err, expectedErr) {
		t.Errorf("Expected wrapped error, got %v", err)
	}
}

func TestLLMNode(t *testing.T) {
	// Use mock provider for testing
	node := NewLLMNode("llm", "mock", "mock-model-1")
	node.OutputKey = "response"
	node.SystemPrompt = "You are a helpful assistant"
	node.PromptTemplate = "Answer: {question}"
	node.Temperature = 0.8
	node.MaxTokens = 500

	if node.GetType() != NodeTypeLLM {
		t.Errorf("Expected type %s, got %s", NodeTypeLLM, node.GetType())
	}

	// Test execution
	state := NewState()
	state.Set("question", "What is 2+2?")

	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute LLM node: %v", err)
	}

	response, exists := state.Get("response")
	if !exists {
		t.Error("LLM node did not set response")
	}

	if response == "" {
		t.Error("LLM response is empty")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid LLM node failed validation: %v", err)
	}

	// Test invalid configurations
	invalidNode := NewLLMNode("invalid", "", "")
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without provider")
	}

	invalidNode.Provider = "mock"
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without model")
	}

	invalidNode.Model = "mock-model-1"
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without output key")
	}

	invalidNode.OutputKey = "output"
	invalidNode.Temperature = -1
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for invalid temperature")
	}
}

func TestLLMNodeTools(t *testing.T) {
	node := NewLLMNode("llm", "mock", "mock-model-1")
	node.OutputKey = "response"

	// Add a tool
	tool := Tool{
		Name:        "calculator",
		Description: "Performs basic arithmetic",
		Parameters: map[string]ToolParameter{
			"operation": {
				Type:        "string",
				Description: "The operation to perform",
				Required:    true,
			},
			"a": {
				Type:        "number",
				Description: "First operand",
				Required:    true,
			},
			"b": {
				Type:        "number",
				Description: "Second operand",
				Required:    true,
			},
		},
		Function: func(params map[string]any) (any, error) {
			op := params["operation"].(string)
			a := params["a"].(float64)
			b := params["b"].(float64)

			switch op {
			case "add":
				return a + b, nil
			case "subtract":
				return a - b, nil
			case "multiply":
				return a * b, nil
			case "divide":
				if b == 0 {
					return nil, errors.New("division by zero")
				}
				return a / b, nil
			default:
				return nil, fmt.Errorf("unknown operation: %s", op)
			}
		},
	}

	node.Tools = append(node.Tools, tool)

	if len(node.Tools) != 1 {
		t.Error("Tool was not added")
	}

	// Test tool function
	result, err := tool.Function(map[string]any{
		"operation": "add",
		"a":         5.0,
		"b":         3.0,
	})
	if err != nil {
		t.Fatalf("Tool function failed: %v", err)
	}

	if result != 8.0 {
		t.Errorf("Expected 8.0, got %v", result)
	}
}

func TestConditionalNode(t *testing.T) {
	condition := func(state *State) (string, error) {
		score, exists := state.GetInt("score")
		if !exists {
			return "", errors.New("score not found")
		}

		if score >= 80 {
			return "high", nil
		} else if score >= 50 {
			return "medium", nil
		}
		return "low", nil
	}

	node := NewConditionalNode("conditional", condition)
	node.AddBranch("high", "node_a")
	node.AddBranch("medium", "node_b")
	node.AddBranch("low", "node_c")

	if node.GetType() != NodeTypeConditional {
		t.Errorf("Expected type %s, got %s", NodeTypeConditional, node.GetType())
	}

	// Test high score
	state := NewState()
	state.Set("score", 90)

	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute conditional node: %v", err)
	}

	result, _ := state.GetMetadata("conditional_conditional_result")
	if result != "high" {
		t.Errorf("Expected 'high', got %v", result)
	}

	next, _ := state.GetMetadata("conditional_conditional_next")
	if next != "node_a" {
		t.Errorf("Expected next node 'node_a', got %v", next)
	}

	// Test medium score
	state.Set("score", 60)
	err = node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute: %v", err)
	}

	result, _ = state.GetMetadata("conditional_conditional_result")
	if result != "medium" {
		t.Errorf("Expected 'medium', got %v", result)
	}

	// Test missing score
	state.Delete("score")
	err = node.Execute(context.Background(), state)
	if err == nil {
		t.Error("Expected error for missing score")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid conditional node failed validation: %v", err)
	}

	// Test invalid node
	invalidNode := NewConditionalNode("invalid", nil)
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without condition")
	}
}

func TestConditionalNodeDefault(t *testing.T) {
	condition := func(state *State) (string, error) {
		return "unknown", nil
	}

	node := NewConditionalNode("conditional", condition)
	node.AddBranch("known", "node_a")
	node.SetDefault("default_node")

	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute: %v", err)
	}

	next, _ := state.GetMetadata("conditional_conditional_next")
	if next != "default_node" {
		t.Errorf("Expected default node, got %v", next)
	}

	// Test without default
	node2 := NewConditionalNode("conditional2", condition)
	node2.AddBranch("known", "node_a")
	// No default set

	err = node2.Execute(context.Background(), state)
	if err == nil {
		t.Error("Expected error when no branch matches and no default")
	}
}

func TestParallelNode(t *testing.T) {
	nodeIDs := []string{"node1", "node2", "node3"}
	node := NewParallelNode("parallel", nodeIDs)
	node.MaxConcurrency = 2

	if node.GetType() != NodeTypeParallel {
		t.Errorf("Expected type %s, got %s", NodeTypeParallel, node.GetType())
	}

	// Test execution (placeholder)
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute parallel node: %v", err)
	}

	storedNodes, _ := state.GetMetadata("parallel_parallel_nodes")
	if storedNodes == nil {
		t.Error("Parallel node did not store node IDs")
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid parallel node failed validation: %v", err)
	}

	// Test invalid configurations
	invalidNode := NewParallelNode("invalid", []string{})
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without node IDs")
	}

	invalidNode.NodeIDs = []string{"node1"}
	invalidNode.MaxConcurrency = 0
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for invalid max concurrency")
	}
}

func TestSubgraphNode(t *testing.T) {
	node := NewSubgraphNode("subgraph", "graph2")
	node.InputMapping["parent_key"] = "subgraph_key"
	node.OutputMapping["subgraph_result"] = "parent_result"

	if node.GetType() != NodeTypeSubgraph {
		t.Errorf("Expected type %s, got %s", NodeTypeSubgraph, node.GetType())
	}

	// Test execution (placeholder)
	state := NewState()
	err := node.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute subgraph node: %v", err)
	}

	graphID, _ := state.GetMetadata("subgraph_subgraph_id")
	if graphID != "graph2" {
		t.Errorf("Expected graph ID 'graph2', got %v", graphID)
	}

	// Test validation
	if err := node.Validate(); err != nil {
		t.Errorf("Valid subgraph node failed validation: %v", err)
	}

	// Test invalid node
	invalidNode := NewSubgraphNode("invalid", "")
	if err := invalidNode.Validate(); err == nil {
		t.Error("Expected validation error for node without graph ID")
	}
}

func TestNodeBuilder(t *testing.T) {
	// Test building a function node
	builder := NewNodeBuilder(NodeTypeFunction, "func")
	node, err := builder.
		WithName("My Function").
		WithDescription("A test function").
		WithFunction(func(ctx context.Context, state *State) error {
			state.Set("built", true)
			return nil
		}).
		Build()

	if err != nil {
		t.Fatalf("Failed to build node: %v", err)
	}

	funcNode, ok := node.(*FunctionNode)
	if !ok {
		t.Fatal("Expected FunctionNode")
	}

	if funcNode.Name != "My Function" {
		t.Errorf("Expected name 'My Function', got %s", funcNode.Name)
	}

	if funcNode.Description != "A test function" {
		t.Errorf("Expected description 'A test function', got %s", funcNode.Description)
	}

	// Test execution
	state := NewState()
	err = funcNode.Execute(context.Background(), state)
	if err != nil {
		t.Fatalf("Failed to execute built node: %v", err)
	}

	built, _ := state.GetBool("built")
	if !built {
		t.Error("Built function did not execute correctly")
	}
}

func TestNodeBuilderLLM(t *testing.T) {
	builder := NewNodeBuilder(NodeTypeLLM, "llm")
	_, err := builder.
		WithName("LLM Node").
		WithLLMConfig("mock", "mock-model-1", 0.9).
		Build()

	if err == nil {
		t.Error("Expected validation error for incomplete LLM node")
	}

	// Build a valid LLM node
	llmNode := NewLLMNode("llm", "mock", "mock-model-1")
	llmNode.OutputKey = "response"
	llmNode.PromptTemplate = "Answer: {question}"

	builder2 := &NodeBuilder{node: llmNode}
	node2, err := builder2.
		WithName("Valid LLM").
		WithLLMConfig("mock", "mock-model-1", 0.5).
		Build()

	if err != nil {
		t.Fatalf("Failed to build valid LLM node: %v", err)
	}

	validLLM, ok := node2.(*LLMNode)
	if !ok {
		t.Fatal("Expected LLMNode")
	}

	if validLLM.Temperature != 0.5 {
		t.Errorf("Expected temperature 0.5, got %f", validLLM.Temperature)
	}
}

func TestNodeBuilderConditional(t *testing.T) {
	condition := func(state *State) (string, error) {
		return "branch1", nil
	}

	builder := NewNodeBuilder(NodeTypeConditional, "cond")
	_, err := builder.
		WithName("Conditional").
		WithCondition(condition).
		Build()

	if err == nil {
		t.Error("Expected validation error for conditional without branches")
	}

	// Build a valid conditional
	condNode := NewConditionalNode("cond", condition)
	condNode.AddBranch("branch1", "target1")

	builder2 := &NodeBuilder{node: condNode}
	node2, err := builder2.
		WithName("Valid Conditional").
		Build()

	if err != nil {
		t.Fatalf("Failed to build valid conditional node: %v", err)
	}

	validCond, ok := node2.(*ConditionalNode)
	if !ok {
		t.Fatal("Expected ConditionalNode")
	}

	if validCond.Name != "Valid Conditional" {
		t.Errorf("Expected name 'Valid Conditional', got %s", validCond.Name)
	}
}

func TestNodeBuilderInvalidType(t *testing.T) {
	builder := NewNodeBuilder("invalid_type", "id")
	if builder != nil {
		t.Error("Expected nil builder for invalid node type")
	}
}
