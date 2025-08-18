package main

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/monelogics/ml-graph"
	"github.com/monelogics/ml-graph/config"
	"github.com/monelogics/ml-graph/tools/builtin"
)

func main() {
	fmt.Println("🚀 ML-Graph Simple Demo")
	fmt.Println("=====================")
	fmt.Println("This demo works without API keys using mock providers")
	fmt.Println()

	// Load configuration
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Register built-in tools
	if err := builtin.RegisterAllTools(); err != nil {
		log.Fatal("Failed to register tools:", err)
	}

	// Run different scenarios
	scenarios := []struct {
		name        string
		description string
		hasAPIKey   bool
	}{
		{
			name:        "Mock Provider Demo",
			description: "Demonstrates graph execution with mock LLM provider",
			hasAPIKey:   false,
		},
		{
			name:        "Gemini Provider Demo",
			description: "Demonstrates graph execution with real Gemini API",
			hasAPIKey:   cfg.LLM.Gemini.Enabled,
		},
	}

	for _, scenario := range scenarios {
		fmt.Printf(strings.Repeat("=", 50) + "\n")
		fmt.Printf("📋 %s\n", scenario.name)
		fmt.Printf("📝 %s\n", scenario.description)
		fmt.Printf(strings.Repeat("=", 50) + "\n")

		if scenario.hasAPIKey || !scenario.hasAPIKey {
			if err := runScenario(cfg, scenario); err != nil {
				fmt.Printf("❌ Error: %v\n", err)
			} else {
				fmt.Printf("✅ Scenario completed successfully!\n")
			}
		} else {
			fmt.Printf("⏭️ Skipped (requires API key)\n")
		}
		fmt.Println()
	}

	fmt.Println("🎉 Demo completed!")
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Println("1. Add your Gemini API key to .env file to try real LLM integration")
	fmt.Println("2. Run: GEMINI_API_KEY=your_key go run gemini_simple_graph.go")
	fmt.Println("3. Explore the advanced examples with tools and parallel execution")
}

type Scenario struct {
	name        string
	description string
	hasAPIKey   bool
}

func runScenario(cfg *config.Config, scenario Scenario) error {
	// Create a simple graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Choose provider based on scenario
	var llmNode *mlgraph.LLMNode
	if scenario.hasAPIKey && cfg.LLM.Gemini.Enabled {
		fmt.Println("🤖 Using Gemini provider")
		llmNode = mlgraph.NewLLMNode("llm", "gemini", cfg.LLM.Gemini.DefaultModel)
		// Set the provider configuration with API key
		llmNode.ProviderConfig = &llm.ProviderConfig{
			APIKey:  cfg.LLM.Gemini.APIKey,
			BaseURL: cfg.LLM.Gemini.BaseURL,
			Timeout: cfg.LLM.Gemini.Timeout,
			RetryConfig: llm.RetryConfig{
				MaxRetries: cfg.LLM.Gemini.MaxRetries,
			},
		}
	} else {
		fmt.Println("🤖 Using mock provider")
		llmNode = mlgraph.NewLLMNode("llm", "mock", "mock-model-1")
	}

	// Configure LLM node
	llmNode.OutputKey = "response"
	llmNode.SystemPrompt = "You are a helpful AI assistant."
	llmNode.PromptTemplate = "Please answer: {{.question}}"
	llmNode.Temperature = 0.7
	llmNode.MaxTokens = 500

	// Add a simple calculator tool
	calculatorTool := mlgraph.Tool{
		Name:        "calculator",
		Description: "Performs basic arithmetic",
		Parameters: map[string]mlgraph.ToolParameter{
			"operation": {
				Type:        "string",
				Description: "Operation: add, subtract, multiply, divide",
				Required:    true,
			},
			"a": {
				Type:        "number",
				Description: "First number",
				Required:    true,
			},
			"b": {
				Type:        "number",
				Description: "Second number",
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
					return nil, fmt.Errorf("division by zero")
				}
				return a / b, nil
			default:
				return nil, fmt.Errorf("unknown operation: %s", op)
			}
		},
	}
	llmNode.Tools = append(llmNode.Tools, calculatorTool)

	graph.AddNode("llm", llmNode)

	// Result processor
	processorNode := mlgraph.NewFunctionNode("processor", func(ctx context.Context, state *mlgraph.State) error {
		response, exists := state.Get("response")
		if !exists {
			return fmt.Errorf("no response found")
		}

		question, _ := state.Get("question")

		fmt.Printf("📤 Question: %s\n", question)
		fmt.Printf("📥 Response: %s\n", response)

		state.Set("processed", true)
		return nil
	})
	processorNode.InputKeys = []string{"response", "question"}
	processorNode.OutputKeys = []string{"processed"}
	graph.AddNode("processor", processorNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "llm", 1.0)
	graph.AddEdge("llm", "processor", 1.0)
	graph.AddEdge("processor", "end", 1.0)

	// Test questions
	questions := []string{
		"What is 2 + 2?",
		"Explain what a graph is in computer science",
		"What are the benefits of using Go for backend development?",
	}

	// Execute graph for each question
	for i, question := range questions {
		fmt.Printf("\n💭 Question %d: %s\n", i+1, question)

		if err := executeSimpleGraph(graph, question); err != nil {
			fmt.Printf("❌ Error processing question %d: %v\n", i+1, err)
			continue
		}

		fmt.Printf("✅ Question %d processed successfully\n", i+1)
	}

	return nil
}

func executeSimpleGraph(graph *mlgraph.Graph[string, mlgraph.Node], question string) error {
	// Create state
	state := mlgraph.NewState()
	state.Set("question", question)

	// Execute nodes in sequence
	ctx := context.Background()
	nodes := []string{"start", "llm", "processor", "end"}

	for _, nodeID := range nodes {
		node, exists := graph.GetNode(nodeID)
		if !exists {
			return fmt.Errorf("node %s not found", nodeID)
		}

		if err := node.Execute(ctx, state); err != nil {
			return fmt.Errorf("node %s failed: %w", nodeID, err)
		}
	}

	return nil
}
