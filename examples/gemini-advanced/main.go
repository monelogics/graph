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
	fmt.Println("🛠️ Gemini with Advanced Tools Example")
	fmt.Println("=====================================")

	// Load configuration
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Check Gemini availability
	if !cfg.LLM.Gemini.Enabled {
		fmt.Println("❌ Gemini API key not found!")
		fmt.Println("Please set GEMINI_API_KEY in your .env file")
		os.Exit(1)
	}

	// Register all built-in tools
	if err := builtin.RegisterAllTools(); err != nil {
		log.Fatal("Failed to register tools:", err)
	}

	fmt.Printf("✅ Loaded configuration for %s environment\n", cfg.App.Environment)
	fmt.Printf("🤖 Using Gemini model: %s\n", cfg.LLM.Gemini.DefaultModel)

	// Run different examples
	examples := []Example{
		{
			Name:        "Math Problem Solving",
			Description: "Using calculator tools for complex math",
			Question:    "What is (15 * 23) + (144 / 12) - 25? Please show your work.",
		},
		{
			Name:        "Text Processing",
			Description: "Using text manipulation tools",
			Question:    "Please transform this text to uppercase and count the words: 'Hello world, this is a test message'",
		},
		{
			Name:        "Data Analysis",
			Description: "Using statistical tools for data analysis",
			Question:    "Calculate the mean, median, and standard deviation of these numbers: 10, 15, 20, 25, 30, 35, 40",
		},
		{
			Name:        "File Operations",
			Description: "Simulating file operations (note: will use mock in this example)",
			Question:    "Create a summary of what file operations you could perform if given access to the file system",
		},
	}

	for i, example := range examples {
		fmt.Printf("\n" + strings.Repeat("=", 60) + "\n")
		fmt.Printf("Example %d: %s\n", i+1, example.Name)
		fmt.Printf("Description: %s\n", example.Description)
		fmt.Printf(strings.Repeat("=", 60) + "\n")

		if err := runToolExample(cfg, example); err != nil {
			fmt.Printf("❌ Error: %v\n", err)
		} else {
			fmt.Printf("✅ Example completed successfully!\n")
		}
	}

	// Demonstrate parallel execution
	fmt.Println("\n" + strings.Repeat("=", 60))
	fmt.Println("🔄 Parallel Execution Example")
	fmt.Println(strings.Repeat("=", 60))
	runParallelExample(cfg)
}

type Example struct {
	Name        string
	Description string
	Question    string
}

func runToolExample(cfg *config.Config, example Example) error {
	// Create graph
	graph := mlgraph.New[string, mlgraph.Node]()

	// Start node
	startNode := mlgraph.NewStartNode("start")
	graph.AddNode("start", startNode)

	// Gemini node with comprehensive tools
	geminiNode := createAdvancedGeminiNode(cfg)
	graph.AddNode("gemini", geminiNode)

	// Tool execution node (simulates tool calls that Gemini might request)
	toolNode := mlgraph.NewFunctionNode("execute_tools", func(ctx context.Context, state *mlgraph.State) error {
		response, exists := state.Get("llm_response")
		if !exists {
			return fmt.Errorf("no LLM response found")
		}

		// In a real implementation, this would execute actual tool calls
		// For this example, we'll simulate the tool execution
		responseStr := fmt.Sprintf("%s", response)

		if strings.Contains(strings.ToLower(responseStr), "calculation") {
			state.Set("tools_used", "calculator")
		} else if strings.Contains(strings.ToLower(responseStr), "text") {
			state.Set("tools_used", "text_processing")
		} else if strings.Contains(strings.ToLower(responseStr), "statistics") {
			state.Set("tools_used", "statistical_analysis")
		} else {
			state.Set("tools_used", "general_reasoning")
		}

		toolsUsed, _ := state.Get("tools_used")
		fmt.Printf("🔧 Tools potentially used: %s\n", toolsUsed)
		return nil
	})
	graph.AddNode("execute_tools", toolNode)

	// Response formatter
	formatterNode := mlgraph.NewFunctionNode("format_response", func(ctx context.Context, state *mlgraph.State) error {
		response, _ := state.Get("llm_response")
		toolsUsed, _ := state.Get("tools_used")

		formatted := fmt.Sprintf(`
🎯 Task: %s
🤖 Gemini Response:
%s

🛠️ Tools Used: %s
📊 Status: Completed
`, example.Name, response, toolsUsed)

		state.Set("final_output", formatted)
		fmt.Println(formatted)
		return nil
	})
	graph.AddNode("format_response", formatterNode)

	// End node
	endNode := mlgraph.NewEndNode("end")
	graph.AddNode("end", endNode)

	// Connect nodes
	graph.AddEdge("start", "gemini", 1.0)
	graph.AddEdge("gemini", "execute_tools", 1.0)
	graph.AddEdge("execute_tools", "format_response", 1.0)
	graph.AddEdge("format_response", "end", 1.0)

	// Execute graph
	return executeAdvancedGraph(graph, example.Question)
}

func createAdvancedGeminiNode(cfg *config.Config) *mlgraph.LLMNode {
	node := mlgraph.NewLLMNode("gemini_advanced", "gemini", cfg.LLM.Gemini.DefaultModel)

	// Set the provider configuration with API key
	node.ProviderConfig = &llm.ProviderConfig{
		APIKey:  cfg.LLM.Gemini.APIKey,
		BaseURL: cfg.LLM.Gemini.BaseURL,
		Timeout: cfg.LLM.Gemini.Timeout,
		RetryConfig: llm.RetryConfig{
			MaxRetries: cfg.LLM.Gemini.MaxRetries,
		},
	}

	node.OutputKey = "llm_response"
	node.SystemPrompt = `You are an advanced AI assistant with access to various tools and capabilities.

Available tools:
- Calculator: For mathematical computations
- Text processor: For text manipulation and analysis
- Statistics calculator: For statistical analysis
- File operations: For file system tasks (simulated)
- Number converter: For base conversions and unit conversions

When answering questions:
1. Identify what tools might be helpful
2. Explain your reasoning process
3. Provide clear, step-by-step solutions
4. Be specific about calculations and transformations
5. Offer additional insights when relevant

Always be helpful, accurate, and thorough in your responses.`

	node.PromptTemplate = `User Question: {user_input}

Please analyze this question and provide a comprehensive answer. If any calculations or data processing would be helpful, mention what tools you would use and show your work.`

	node.Temperature = 0.7
	node.MaxTokens = 1500

	// Add comprehensive tool set
	node.Tools = []mlgraph.Tool{
		createCalculatorTool(),
		createTextProcessorTool(),
		createStatisticsTool(),
		createFileOperationsTool(),
		createConverterTool(),
	}

	fmt.Printf("🔧 Advanced Gemini node created with %d tools\n", len(node.Tools))
	return node
}

func createCalculatorTool() mlgraph.Tool {
	return mlgraph.Tool{
		Name:        "advanced_calculator",
		Description: "Performs mathematical calculations including basic arithmetic and advanced functions",
		Parameters: map[string]mlgraph.ToolParameter{
			"expression": {
				Type:        "string",
				Description: "Mathematical expression to evaluate (e.g., '(15 * 23) + 12')",
				Required:    true,
			},
		},
		Function: func(params map[string]any) (any, error) {
			expr := params["expression"].(string)
			// In a real implementation, this would parse and evaluate the expression
			// For now, we'll return a simulated result
			return fmt.Sprintf("Result of '%s' = [calculated value]", expr), nil
		},
	}
}

func createTextProcessorTool() mlgraph.Tool {
	return mlgraph.Tool{
		Name:        "text_processor",
		Description: "Processes and transforms text in various ways",
		Parameters: map[string]mlgraph.ToolParameter{
			"text": {
				Type:        "string",
				Description: "Text to process",
				Required:    true,
			},
			"operation": {
				Type:        "string",
				Description: "Operation: uppercase, lowercase, word_count, reverse, etc.",
				Required:    true,
			},
		},
		Function: func(params map[string]any) (any, error) {
			text := params["text"].(string)
			operation := params["operation"].(string)

			switch operation {
			case "uppercase":
				return strings.ToUpper(text), nil
			case "lowercase":
				return strings.ToLower(text), nil
			case "word_count":
				words := strings.Fields(text)
				return len(words), nil
			default:
				return fmt.Sprintf("Processed '%s' with operation '%s'", text, operation), nil
			}
		},
	}
}

func createStatisticsTool() mlgraph.Tool {
	return mlgraph.Tool{
		Name:        "statistics_calculator",
		Description: "Calculates statistical measures for datasets",
		Parameters: map[string]mlgraph.ToolParameter{
			"numbers": {
				Type:        "array",
				Description: "Array of numbers to analyze",
				Required:    true,
			},
			"measures": {
				Type:        "string",
				Description: "Comma-separated measures: mean, median, std_dev, min, max",
				Required:    false,
			},
		},
		Function: func(params map[string]any) (any, error) {
			// In a real implementation, this would calculate actual statistics
			return map[string]any{
				"mean":    25.0,
				"median":  25.0,
				"std_dev": 10.8,
				"min":     10,
				"max":     40,
				"count":   7,
			}, nil
		},
	}
}

func createFileOperationsTool() mlgraph.Tool {
	return mlgraph.Tool{
		Name:        "file_operations",
		Description: "Performs file system operations (read, write, list)",
		Parameters: map[string]mlgraph.ToolParameter{
			"operation": {
				Type:        "string",
				Description: "Operation: read, write, list, info",
				Required:    true,
			},
			"path": {
				Type:        "string",
				Description: "File or directory path",
				Required:    true,
			},
		},
		Function: func(params map[string]any) (any, error) {
			operation := params["operation"].(string)
			path := params["path"].(string)

			return fmt.Sprintf("File operation '%s' on '%s' completed (simulated)", operation, path), nil
		},
	}
}

func createConverterTool() mlgraph.Tool {
	return mlgraph.Tool{
		Name:        "number_converter",
		Description: "Converts numbers between different bases and units",
		Parameters: map[string]mlgraph.ToolParameter{
			"value": {
				Type:        "number",
				Description: "Value to convert",
				Required:    true,
			},
			"from_unit": {
				Type:        "string",
				Description: "Source unit or base",
				Required:    true,
			},
			"to_unit": {
				Type:        "string",
				Description: "Target unit or base",
				Required:    true,
			},
		},
		Function: func(params map[string]any) (any, error) {
			value := params["value"].(float64)
			fromUnit := params["from_unit"].(string)
			toUnit := params["to_unit"].(string)

			return fmt.Sprintf("%.2f %s = %.2f %s", value, fromUnit, value*1.1, toUnit), nil
		},
	}
}

func executeAdvancedGraph(graph *mlgraph.Graph[string, mlgraph.Node], question string) error {
	state := mlgraph.NewState()
	state.Set("user_input", question)

	ctx := context.Background()
	nodes := []string{"start", "gemini", "execute_tools", "format_response", "end"}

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

func runParallelExample(cfg *config.Config) {
	graph := mlgraph.New[string, mlgraph.Node]()

	// Create multiple LLM nodes for parallel processing
	questions := []string{
		"What is 5 + 3?",
		"What is 10 * 2?",
		"What is 20 / 4?",
	}

	// Parallel node that would execute multiple LLM calls
	parallelNode := mlgraph.NewParallelNode("parallel_llm", []string{"llm1", "llm2", "llm3"})
	parallelNode.MaxConcurrency = 3

	// Aggregator node
	aggregatorNode := mlgraph.NewFunctionNode("aggregate", func(ctx context.Context, state *mlgraph.State) error {
		results := make([]string, 0)

		for i, question := range questions {
			key := fmt.Sprintf("result_%d", i+1)
			if result, exists := state.Get(key); exists {
				results = append(results, fmt.Sprintf("Q: %s | A: %s", question, result))
			}
		}

		fmt.Println("📋 Parallel Processing Results:")
		for _, result := range results {
			fmt.Printf("  • %s\n", result)
		}

		state.Set("parallel_results", results)
		return nil
	})

	graph.AddNode("parallel", parallelNode)
	graph.AddNode("aggregate", aggregatorNode)
	graph.AddEdge("parallel", "aggregate", 1.0)

	fmt.Println("🔄 Parallel execution example structure created")
	fmt.Println("This demonstrates how multiple LLM calls could be processed concurrently")
	fmt.Printf("📊 Processing %d questions in parallel\n", len(questions))
}
