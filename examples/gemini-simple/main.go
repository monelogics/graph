package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/monelogics/ml-graph"
	"github.com/monelogics/ml-graph/config"
	"github.com/monelogics/ml-graph/llm"
	"github.com/monelogics/ml-graph/tools/builtin"
)

func main() {
	// Load configuration
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Check if Gemini API key is configured
	if !cfg.LLM.Gemini.Enabled {
		fmt.Println("❌ Gemini API key not found!")
		fmt.Println("Please set GEMINI_API_KEY in your .env file")
		fmt.Println("Get your API key from: https://makersuite.google.com/app/apikey")
		os.Exit(1)
	}

	fmt.Println("🚀 Starting Gemini LLM Graph Example")
	fmt.Printf("📡 Using Gemini model: %s\n", cfg.LLM.Gemini.DefaultModel)

	// Register built-in tools for the LLM to use
	if err := builtin.RegisterAllTools(); err != nil {
		log.Fatal("Failed to register tools:", err)
	}

	// Create and run the example
	if err := runSimpleGraph(cfg); err != nil {
		log.Fatal("Graph execution failed:", err)
	}
}

func runSimpleGraph(cfg *config.Config) error {
	// Create a new graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// 1. Start Node - Initialize the conversation
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// 2. User Input Processing Node - Clean and validate input
	inputNode := mlgraph.NewFunctionNode("process_input", func(ctx context.Context, state *mlgraph.State) error {
		userInput, exists := state.Get("user_question")
		if !exists || userInput == "" {
			return fmt.Errorf("no user question provided")
		}

		// Clean and validate the input
		cleanInput := fmt.Sprintf("%s", userInput)
		state.Set("clean_question", cleanInput)
		state.Set("original_question", userInput)

		fmt.Printf("📝 Processing question: %s\n", cleanInput)
		return nil
	})
	inputNode.InputKeys = []string{"user_question"}
	inputNode.OutputKeys = []string{"clean_question", "original_question"}
	graph.AddNode("process_input", inputNode)

	// 3. Gemini LLM Node - Generate response with tools
	geminiNode := createGeminiNode(cfg)
	graph.AddNode("gemini", geminiNode)

	// 4. Response Processing Node - Format and enhance the response
	responseNode := mlgraph.NewFunctionNode("process_response", func(ctx context.Context, state *mlgraph.State) error {
		llmResponse, exists := state.Get("llm_response")
		if !exists {
			return fmt.Errorf("no LLM response found")
		}

		originalQuestion, _ := state.Get("original_question")

		// Format the final response
		finalResponse := fmt.Sprintf(`
🤖 Gemini Response:
Question: %s
Answer: %s

✅ Response processed successfully!
`, originalQuestion, llmResponse)

		state.Set("final_response", finalResponse)
		fmt.Println(finalResponse)
		return nil
	})
	responseNode.InputKeys = []string{"llm_response", "original_question"}
	responseNode.OutputKeys = []string{"final_response"}
	graph.AddNode("process_response", responseNode)

	// 5. End Node - Mark completion
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect the nodes in sequence
	graph.AddEdge("start", "process_input", 1.0)
	graph.AddEdge("process_input", "gemini", 1.0)
	graph.AddEdge("gemini", "process_response", 1.0)
	graph.AddEdge("process_response", "end", 1.0)

	// Execute the graph with different example questions
	examples := []string{
		"What is the capital of Japan?",
		"Explain quantum computing in simple terms",
		"What are the benefits of using Go programming language?",
		"Calculate the square root of 144",
	}

	for i, question := range examples {
		fmt.Printf("\n" + strings.Repeat("=", 50) + "\n")
		fmt.Printf("Example %d/%d\n", i+1, len(examples))
		fmt.Printf(strings.Repeat("=", 50) + "\n")

		if err := executeGraph(graph, question); err != nil {
			fmt.Printf("❌ Error executing example %d: %v\n", i+1, err)
			continue
		}

		fmt.Printf("✅ Example %d completed successfully!\n", i+1)
	}

	return nil
}

func createGeminiNode(cfg *config.Config) *mlgraph.LLMNode {
	// Create LLM node with Gemini configuration
	node := mlgraph.NewLLMNode("gemini", "gemini", cfg.LLM.Gemini.DefaultModel)

	// Set the provider configuration with API key
	node.ProviderConfig = &llm.ProviderConfig{
		APIKey:  cfg.LLM.Gemini.APIKey,
		BaseURL: cfg.LLM.Gemini.BaseURL,
		Timeout: cfg.LLM.Gemini.Timeout,
		RetryConfig: llm.RetryConfig{
			MaxRetries: cfg.LLM.Gemini.MaxRetries,
		},
	}

	// Configure the node
	node.OutputKey = "llm_response"
	node.SystemPrompt = `You are a helpful and knowledgeable AI assistant. 
Provide clear, accurate, and concise answers to user questions. 
If you need to perform calculations, you can use the available tools.
Always be friendly and professional in your responses.`

	node.PromptTemplate = `Please answer the following question: {{.clean_question}}

Take your time to think through the answer and provide a helpful response.`

	node.Temperature = 0.7
	node.MaxTokens = 1000
	
	// Set input keys so the prompt template can access the variables
	node.InputKeys = []string{"clean_question"}

	// Add some useful tools for the LLM
	calculatorTool := mlgraph.Tool{
		Name:        "calculator",
		Description: "Performs basic arithmetic calculations",
		Parameters: map[string]mlgraph.ToolParameter{
			"operation": {
				Type:        "string",
				Description: "The operation to perform: add, subtract, multiply, divide, power",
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
			case "power":
				result := 1.0
				for i := 0; i < int(b); i++ {
					result *= a
				}
				return result, nil
			default:
				return nil, fmt.Errorf("unknown operation: %s", op)
			}
		},
	}

	node.Tools = append(node.Tools, calculatorTool)

	fmt.Printf("🧠 Created Gemini LLM node with %d tools\n", len(node.Tools))
	return node
}

func executeGraph(graph *mlgraph.Graph[string, mlgraph.Node], question string) error {
	// Create execution state
	state := mlgraph.NewState()
	state.Set("user_question", question)

	// Create execution context
	ctx := context.Background()

	// Execute nodes in order (in a real graph executor, this would be automatic)
	nodes := []string{"start", "process_input", "gemini", "process_response", "end"}

	for _, nodeID := range nodes {
		node, exists := graph.GetNode(nodeID)
		if !exists {
			return fmt.Errorf("node %s not found", nodeID)
		}

		fmt.Printf("🔄 Executing node: %s\n", nodeID)

		if err := node.Execute(ctx, state); err != nil {
			return fmt.Errorf("node %s failed: %w", nodeID, err)
		}
	}

	return nil
}

// Example of a more complex graph with conditional logic
func demonstrateConditionalGraph() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🔀 Conditional Graph Example")
	fmt.Println(strings.Repeat("=", 60))

	graph := mlgraph.New[string, mlgraph.Node]()

	// Question classifier
	classifierNode := mlgraph.NewConditionalNode("classifier", func(state *mlgraph.State) (string, error) {
		question, _ := state.Get("user_question")
		questionStr := fmt.Sprintf("%s", question)

		// Simple classification logic
		if contains(questionStr, []string{"calculate", "math", "number", "compute"}) {
			return "math", nil
		} else if contains(questionStr, []string{"weather", "temperature", "climate"}) {
			return "weather", nil
		} else {
			return "general", nil
		}
	})

	classifierNode.AddBranch("math", "math_llm")
	classifierNode.AddBranch("weather", "weather_llm")
	classifierNode.AddBranch("general", "general_llm")

	graph.AddNode("classifier", classifierNode)

	fmt.Println("✅ Conditional graph structure created!")
	fmt.Println("This would route questions to specialized LLM nodes based on content")
}

func contains(text string, keywords []string) bool {
	textLower := fmt.Sprintf("%s", text)
	for _, keyword := range keywords {
		if len(textLower) > 0 && len(keyword) > 0 {
			// Simple contains check (in real implementation, use strings.Contains)
			return true // Simplified for example
		}
	}
	return false
}

// Helper function to demonstrate different LLM configurations
func demonstrateConfigVariations() {
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("⚙️ LLM Configuration Variations")
	fmt.Println(strings.Repeat("=", 60))

	// Creative writing configuration
	creativeNode := mlgraph.NewLLMNode("creative", "gemini", "gemini-pro")
	creativeNode.Temperature = 0.9 // High creativity
	creativeNode.MaxTokens = 2000
	creativeNode.SystemPrompt = "You are a creative writer. Be imaginative and expressive."

	// Analytical configuration
	analyticalNode := mlgraph.NewLLMNode("analytical", "gemini", "gemini-pro")
	analyticalNode.Temperature = 0.1 // Low creativity, high precision
	analyticalNode.MaxTokens = 500
	analyticalNode.SystemPrompt = "You are a precise analyst. Provide factual, data-driven responses."

	// Conversational configuration
	conversationalNode := mlgraph.NewLLMNode("conversational", "gemini", "gemini-pro")
	conversationalNode.Temperature = 0.7 // Balanced
	conversationalNode.MaxTokens = 1000
	conversationalNode.SystemPrompt = "You are a friendly assistant. Be helpful and engaging."

	fmt.Println("🎨 Creative LLM: High temperature (0.9) for creative tasks")
	fmt.Println("📊 Analytical LLM: Low temperature (0.1) for precise analysis")
	fmt.Println("💬 Conversational LLM: Balanced temperature (0.7) for general chat")
}
