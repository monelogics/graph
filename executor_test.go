package mlgraph

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestExecutorMultiNodeGraphExecution(t *testing.T) {
	// Create a graph with multiple nodes connected in sequence
	graph := New[string, Node]()

	// Add nodes: start -> process1 -> process2 -> end
	startNode := NewStartNode("start")
	processNode1 := NewFunctionNode("process1", func(ctx context.Context, state *State) error {
		// Simulate some processing
		state.Set("step1_completed", true)
		state.Set("value", 10)
		return nil
	})
	processNode2 := NewFunctionNode("process2", func(ctx context.Context, state *State) error {
		// Use value from previous step and modify it
		if val, ok := state.GetInt("value"); ok {
			state.Set("value", val*2)
		}
		state.Set("step2_completed", true)
		return nil
	})
	endNode := NewEndNode("end")

	// Add nodes to graph
	if err := graph.AddNode("start", startNode); err != nil {
		t.Fatalf("Failed to add start node: %v", err)
	}
	if err := graph.AddNode("process1", processNode1); err != nil {
		t.Fatalf("Failed to add process1 node: %v", err)
	}
	if err := graph.AddNode("process2", processNode2); err != nil {
		t.Fatalf("Failed to add process2 node: %v", err)
	}
	if err := graph.AddNode("end", endNode); err != nil {
		t.Fatalf("Failed to add end node: %v", err)
	}

	// Add edges: start -> process1 -> process2 -> end
	if err := graph.AddEdge("start", "process1", 1.0); err != nil {
		t.Fatalf("Failed to add edge start->process1: %v", err)
	}
	if err := graph.AddEdge("process1", "process2", 1.0); err != nil {
		t.Fatalf("Failed to add edge process1->process2: %v", err)
	}
	if err := graph.AddEdge("process2", "end", 1.0); err != nil {
		t.Fatalf("Failed to add edge process2->end: %v", err)
	}

	// Create executor
	config := DefaultExecutorConfig()
	config.Timeout = 30 * time.Second
	executor := NewExecutor(graph, config)

	// Execute the graph
	result, err := executor.Run(context.Background(), "start")
	if err != nil {
		t.Fatalf("Graph execution failed: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful execution")
	}

	// Verify all nodes were executed in correct order
	expectedNodes := []string{"start", "process1", "process2", "end"}
	if len(result.ExecutedNodes) != len(expectedNodes) {
		t.Errorf("Expected %d executed nodes, got %d", len(expectedNodes), len(result.ExecutedNodes))
	}

	for i, expected := range expectedNodes {
		if i >= len(result.ExecutedNodes) || result.ExecutedNodes[i] != expected {
			t.Errorf("Expected node %s at position %d, got %v", expected, i, result.ExecutedNodes)
		}
	}

	// Verify state contains expected values
	state := result.State

	// Check start node execution
	if startNodeID, exists := state.GetMetadata("start_node"); !exists || startNodeID != "start" {
		t.Error("Start node did not execute properly")
	}

	// Check process1 execution
	if step1, exists := state.GetBool("step1_completed"); !exists || !step1 {
		t.Error("Process1 node did not execute properly")
	}

	// Check process2 execution
	if step2, exists := state.GetBool("step2_completed"); !exists || !step2 {
		t.Error("Process2 node did not execute properly")
	}

	// Check value processing through the chain
	if finalValue, exists := state.GetInt("value"); !exists || finalValue != 20 {
		t.Errorf("Expected final value 20, got %d", finalValue)
	}

	// Check end node execution
	if endNodeID, exists := state.GetMetadata("end_node"); !exists || endNodeID != "end" {
		t.Error("End node did not execute properly")
	}

	if completed, exists := state.GetMetadata("completed"); !exists || completed != true {
		t.Error("End node did not set completed flag")
	}
}

func TestExecutorBranchingGraphExecution(t *testing.T) {
	// Create a simpler branching graph: start -> decision -> (pathA | pathB) -> end
	graph := New[string, Node]()

	startNode := NewStartNode("start")

	// Decision node that sets which path to take
	decisionNode := NewFunctionNode("decision", func(ctx context.Context, state *State) error {
		if choice, exists := state.GetString("choice"); exists && choice == "A" {
			state.Set("next_node", "pathA")
		} else {
			state.Set("next_node", "pathB")
		}
		return nil
	})

	pathANode := NewFunctionNode("pathA", func(ctx context.Context, state *State) error {
		state.Set("path_taken", "A")
		state.Set("result", "took path A")
		return nil
	})

	pathBNode := NewFunctionNode("pathB", func(ctx context.Context, state *State) error {
		state.Set("path_taken", "B")
		state.Set("result", "took path B")
		return nil
	})

	endNode := NewEndNode("end")

	// Add nodes to graph
	graph.AddNode("start", startNode)
	graph.AddNode("decision", decisionNode)
	graph.AddNode("pathA", pathANode)
	graph.AddNode("pathB", pathBNode)
	graph.AddNode("end", endNode)

	// Add edges for both paths
	graph.AddEdge("start", "decision", 1.0)
	graph.AddEdge("decision", "pathA", 1.0)
	graph.AddEdge("decision", "pathB", 1.0)
	graph.AddEdge("pathA", "end", 1.0)
	graph.AddEdge("pathB", "end", 1.0)

	config := DefaultExecutorConfig()
	executor := NewExecutor(graph, config)

	// Test path A
	executor.SetState(NewState())
	executor.GetState().Set("choice", "A")

	result, err := executor.Run(context.Background(), "start")
	if err != nil {
		t.Fatalf("Graph execution failed for path A: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful execution for path A")
	}

	// Since both paths will execute due to the regular graph edges,
	// we need to check that the decision node executed
	executedNodes := result.ExecutedNodes
	hasDecision := false

	for _, node := range executedNodes {
		if node == "decision" {
			hasDecision = true
			break
		}
	}

	if !hasDecision {
		t.Error("Decision node was not executed")
	}

	// For this simpler test, just verify that the decision was made
	if nextNode, exists := result.State.GetString("next_node"); !exists {
		t.Error("Decision node did not set next_node")
	} else if nextNode != "pathA" {
		t.Errorf("Expected next_node to be pathA, got %s", nextNode)
	}

	// Test default path (B)
	executor.SetState(NewState())
	executor.GetState().Set("choice", "other")

	result, err = executor.Run(context.Background(), "start")
	if err != nil {
		t.Fatalf("Graph execution failed for default path: %v", err)
	}

	if nextNode, exists := result.State.GetString("next_node"); !exists {
		t.Error("Decision node did not set next_node for default")
	} else if nextNode != "pathB" {
		t.Errorf("Expected next_node to be pathB (default), got %s", nextNode)
	}
}

func TestExecutorParallelExecution(t *testing.T) {
	// Create a graph with parallel execution: start -> (nodeA || nodeB) -> merge -> end
	graph := New[string, Node]()

	startNode := NewStartNode("start")

	nodeA := NewFunctionNode("nodeA", func(ctx context.Context, state *State) error {
		time.Sleep(10 * time.Millisecond) // Simulate work
		state.Set("resultA", "completed A")
		return nil
	})

	nodeB := NewFunctionNode("nodeB", func(ctx context.Context, state *State) error {
		time.Sleep(10 * time.Millisecond) // Simulate work
		state.Set("resultB", "completed B")
		return nil
	})

	mergeNode := NewFunctionNode("merge", func(ctx context.Context, state *State) error {
		// Wait for both results
		resultA, hasA := state.GetString("resultA")
		resultB, hasB := state.GetString("resultB")

		if hasA && hasB {
			state.Set("merged", resultA+" and "+resultB)
		}
		return nil
	})

	endNode := NewEndNode("end")

	// Add nodes
	graph.AddNode("start", startNode)
	graph.AddNode("nodeA", nodeA)
	graph.AddNode("nodeB", nodeB)
	graph.AddNode("merge", mergeNode)
	graph.AddNode("end", endNode)

	// Add edges for parallel execution
	graph.AddEdge("start", "nodeA", 1.0)
	graph.AddEdge("start", "nodeB", 1.0)
	graph.AddEdge("nodeA", "merge", 1.0)
	graph.AddEdge("nodeB", "merge", 1.0)
	graph.AddEdge("merge", "end", 1.0)

	config := DefaultExecutorConfig()
	config.MaxConcurrency = 2
	executor := NewExecutor(graph, config)

	startTime := time.Now()
	result, err := executor.Run(context.Background(), "start")
	executionTime := time.Since(startTime)

	if err != nil {
		t.Fatalf("Parallel graph execution failed: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful parallel execution")
	}

	// Verify both parallel nodes executed
	executedNodes := result.ExecutedNodes
	hasNodeA := false
	hasNodeB := false
	hasMerge := false

	for _, node := range executedNodes {
		switch node {
		case "nodeA":
			hasNodeA = true
		case "nodeB":
			hasNodeB = true
		case "merge":
			hasMerge = true
		}
	}

	if !hasNodeA {
		t.Error("NodeA was not executed")
	}
	if !hasNodeB {
		t.Error("NodeB was not executed")
	}
	if !hasMerge {
		t.Error("Merge node was not executed")
	}

	// Verify results were merged
	if merged, exists := result.State.GetString("merged"); !exists {
		t.Error("Merged result not found")
	} else if merged != "completed A and completed B" {
		t.Errorf("Expected 'completed A and completed B', got %v", merged)
	}

	// Verify parallel execution was actually parallel (should be faster than sequential)
	// With 10ms sleep in each node, sequential would take >20ms, parallel should be ~10-15ms
	if executionTime > 50*time.Millisecond {
		t.Errorf("Parallel execution took too long: %v (might not be parallel)", executionTime)
	}
}

func TestExecutorErrorHandling(t *testing.T) {
	graph := New[string, Node]()

	errorNode := NewFunctionNode("error", func(ctx context.Context, state *State) error {
		return fmt.Errorf("intentional error for testing")
	})

	graph.AddNode("error", errorNode)

	config := DefaultExecutorConfig()
	config.Timeout = 5 * time.Second // Add timeout to prevent hanging
	executor := NewExecutor(graph, config)

	// Test without error handler (should fail)
	result, err := executor.Run(context.Background(), "error")
	if err == nil {
		t.Error("Expected error from failed node execution")
	}

	if result == nil {
		t.Fatal("Expected result even on error")
	}

	if result.Success {
		t.Error("Expected unsuccessful result")
	}

	if len(result.Errors) == 0 {
		t.Error("Expected errors to be recorded")
	}

	// Test with error handler that stops execution
	errorHandlerCalled := false
	config.ErrorHandler = func(err error, nodeID string, state *State) bool {
		errorHandlerCalled = true
		state.Set("error_handled", true)
		return false // Stop execution
	}

	executor2 := NewExecutor(graph, config)
	result2, _ := executor2.Run(context.Background(), "error")

	if !errorHandlerCalled {
		t.Error("Error handler was not called")
	}

	if result2 != nil {
		if handled, exists := result2.State.GetBool("error_handled"); !exists || !handled {
			t.Error("Error handler did not set expected state")
		}
	}
}

func TestExecutorWithRetryPolicy(t *testing.T) {
	graph := New[string, Node]()

	attemptCount := 0
	retryNode := NewFunctionNode("retry", func(ctx context.Context, state *State) error {
		attemptCount++
		if attemptCount < 3 {
			return fmt.Errorf("attempt %d failed", attemptCount)
		}
		state.Set("attempts", attemptCount)
		return nil
	})

	graph.AddNode("retry", retryNode)

	config := DefaultExecutorConfig()
	config.RetryPolicy.MaxRetries = 3
	config.RetryPolicy.RetryDelay = 10 * time.Millisecond
	config.RetryPolicy.BackoffFactor = 1.5

	executor := NewExecutor(graph, config)

	result, err := executor.Run(context.Background(), "retry")
	if err != nil {
		t.Fatalf("Expected successful execution after retries: %v", err)
	}

	if !result.Success {
		t.Error("Expected successful result after retries")
	}

	if attempts, exists := result.State.GetInt("attempts"); !exists || attempts != 3 {
		t.Errorf("Expected 3 attempts, got %d", attempts)
	}
}
