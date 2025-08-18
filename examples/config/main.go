package main

import (
	"context"
	"fmt"
	"log"

	"github.com/monelogics/ml-graph"
)

func main() {
	fmt.Println("ML-Graph Simple Example")
	fmt.Println("=======================")

	// Create a new graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Create nodes
	startNode := mlgraph.NewStartNode("start")
	
	// Input processing node
	inputNode := mlgraph.NewFunctionNode("input", func(ctx context.Context, state *mlgraph.State) error {
		input, _ := state.GetString("user_input")
		processed := fmt.Sprintf("Processed: %s", input)
		state.Set("processed_input", processed)
		state.Set("input_length", len(input))
		fmt.Printf("Processing input: %s\n", input)
		return nil
	})

	// Conditional evaluation node
	condition := func(state *mlgraph.State) (string, error) {
		length, _ := state.GetInt("input_length")
		if length > 10 {
			return "long", nil
		} else if length > 5 {
			return "medium", nil
		}
		return "short", nil
	}

	conditionalNode := mlgraph.NewConditionalNode("evaluate", condition)
	conditionalNode.AddBranch("long", "handle_long")
	conditionalNode.AddBranch("medium", "handle_medium")
	conditionalNode.AddBranch("short", "handle_short")

	// Handler nodes
	longNode := mlgraph.NewFunctionNode("handle_long", func(ctx context.Context, state *mlgraph.State) error {
		state.Set("result", "Long input detected - applying advanced processing")
		state.Set("confidence", 0.9)
		fmt.Println("Handling long input with advanced processing")
		return nil
	})

	mediumNode := mlgraph.NewFunctionNode("handle_medium", func(ctx context.Context, state *mlgraph.State) error {
		state.Set("result", "Medium input detected - applying standard processing")
		state.Set("confidence", 0.7)
		fmt.Println("Handling medium input with standard processing")
		return nil
	})

	shortNode := mlgraph.NewFunctionNode("handle_short", func(ctx context.Context, state *mlgraph.State) error {
		state.Set("result", "Short input detected - applying basic processing")
		state.Set("confidence", 0.5)
		fmt.Println("Handling short input with basic processing")
		return nil
	})

	// Output formatting node
	outputNode := mlgraph.NewFunctionNode("output", func(ctx context.Context, state *mlgraph.State) error {
		result, _ := state.GetString("result")
		confidence, _ := state.GetFloat64("confidence")
		
		finalOutput := fmt.Sprintf("Result: %s (Confidence: %.1f)", result, confidence)
		state.Set("final_output", finalOutput)
		fmt.Printf("Final output: %s\n", finalOutput)
		return nil
	})

	endNode := mlgraph.NewEndNode("end")

	// Add all nodes to the graph
	graph.AddNode("start", startNode)
	graph.AddNode("input", inputNode)
	graph.AddNode("evaluate", conditionalNode)
	graph.AddNode("handle_long", longNode)
	graph.AddNode("handle_medium", mediumNode)
	graph.AddNode("handle_short", shortNode)
	graph.AddNode("output", outputNode)
	graph.AddNode("end", endNode)

	// Connect nodes with edges
	graph.AddEdge("start", "input", 1.0)
	graph.AddEdge("input", "evaluate", 1.0)
	graph.AddEdge("handle_long", "output", 1.0)
	graph.AddEdge("handle_medium", "output", 1.0)
	graph.AddEdge("handle_short", "output", 1.0)
	graph.AddEdge("output", "end", 1.0)

	// Configure executor
	config := mlgraph.DefaultExecutorConfig()
	config.ErrorHandler = func(err error, nodeID string, state *mlgraph.State) bool {
		log.Printf("Error in node %s: %v", nodeID, err)
		return false // Stop execution on error
	}

	executor := mlgraph.NewExecutor(graph, config)

	// Test with different inputs
	testInputs := []string{
		"Hi",                                    // Short
		"Hello there",                          // Medium
		"This is a very long input string that should trigger the long handler", // Long
	}

	for i, input := range testInputs {
		fmt.Printf("\n--- Test %d ---\n", i+1)
		
		// Create initial state
		state := mlgraph.NewState()
		state.Set("user_input", input)
		executor.SetState(state)

		// Execute the graph
		result, err := executor.Run(context.Background(), "start")
		if err != nil {
			log.Printf("Execution failed: %v", err)
			continue
		}

		if result.Success {
			finalOutput, _ := result.State.GetString("final_output")
			fmt.Printf("Success! %s\n", finalOutput)
			fmt.Printf("Executed nodes: %v\n", result.ExecutedNodes)
			fmt.Printf("Execution time: %v\n", result.ExecutionTime)
		} else {
			fmt.Printf("Execution failed with errors: %v\n", result.Errors)
		}
	}

	fmt.Println("\nExample completed!")
}