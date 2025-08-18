package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/monelogics/ml-graph"
	"github.com/monelogics/ml-graph/config"
	"github.com/monelogics/ml-graph/llm"
	"github.com/monelogics/ml-graph/tools"
)

func main() {
	// Initialize configuration
	cfg, err := config.LoadFromEnv()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create a tool registry
	toolRegistry := tools.NewToolRegistry()

	// Register the DuckDuckGo tools
	if err := tools.RegisterDuckDuckGoTools(toolRegistry); err != nil {
		log.Fatalf("Failed to register DuckDuckGo tools: %v", err)
	}

	// Also register a custom inline tool as an example
	customTool := &tools.EnhancedTool{
		Name:        "format_search_result",
		Description: "Format search results into a readable summary",
		Version:     "1.0.0",
		Category:    "text",
		Tags:        []string{"formatting", "text"},
		Function: func(ctx context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
			data, ok := args["data"].(map[string]interface{})
			if !ok {
				return &tools.ToolResult{
					Success: false,
					Error:   "data must be a map",
				}, nil
			}

			var summary string
			if abstract, ok := data["abstract"].(string); ok && abstract != "" {
				summary = fmt.Sprintf("Summary: %s\n", abstract)
			}
			if answer, ok := data["answer"].(string); ok && answer != "" {
				summary += fmt.Sprintf("Answer: %s\n", answer)
			}
			if topics, ok := data["related_topics"].([]map[string]string); ok {
				summary += "\nRelated Topics:\n"
				for _, topic := range topics {
					if text, ok := topic["text"]; ok {
						summary += fmt.Sprintf("- %s\n", text)
					}
				}
			}

			return &tools.ToolResult{
				Success: true,
				Data:    summary,
			}, nil
		},
		Parameters: tools.ParameterSchema{
			Type: "object",
			Properties: map[string]tools.ParameterDefinition{
				"data": {
					Type:        "object",
					Description: "Search result data to format",
				},
			},
			Required: []string{"data"},
		},
		Config: tools.ExecutionConfig{
			Timeout:        5 * time.Second,
			ValidateInputs: true,
		},
	}

	if err := toolRegistry.RegisterTool(customTool); err != nil {
		log.Fatalf("Failed to register custom tool: %v", err)
	}

	// Create a graph
	g := mlgraph.New[string, mlgraph.Node]()

	// Add start node
	startNode := mlgraph.NewStartNode("start")
	g.AddNode("start", startNode)

	// Add search node that uses the tool
	searchNode := mlgraph.NewFunctionNode(
		"search",
		func(ctx context.Context, s *mlgraph.State) error {
			query, exists := s.Get("query")
			if !exists {
				return fmt.Errorf("query not found in state")
			}
			queryStr := query.(string)
			fmt.Printf("\n🔍 Searching for: %s\n", queryStr)

			// Execute the DuckDuckGo search tool
			result, err := toolRegistry.ExecuteTool(ctx, "duckduckgo_search", map[string]interface{}{
				"query":       queryStr,
				"max_results": 3,
			})

			if err != nil {
				return fmt.Errorf("search failed: %w", err)
			}

			if !result.Success {
				return fmt.Errorf("search failed: %s", result.Error)
			}

			s.Set("search_result", result.Data)
			fmt.Println("✅ Search completed")
			return nil
		},
	)
	g.AddNode("search", searchNode)

	// Add formatting node
	formatNode := mlgraph.NewFunctionNode(
		"format",
		func(ctx context.Context, s *mlgraph.State) error {
			searchResult, exists := s.Get("search_result")
			if !exists {
				return fmt.Errorf("search_result not found in state")
			}

			// Execute the formatting tool
			result, err := toolRegistry.ExecuteTool(ctx, "format_search_result", map[string]interface{}{
				"data": searchResult,
			})

			if err != nil {
				return fmt.Errorf("formatting failed: %w", err)
			}

			if !result.Success {
				return fmt.Errorf("formatting failed: %s", result.Error)
			}

			s.Set("formatted_result", result.Data)
			return nil
		},
	)
	g.AddNode("format", formatNode)

	// Add LLM node for analysis using mock provider
	llmNode := mlgraph.NewLLMNode("analyze", "mock", "mock-model")
	llmNode.SystemPrompt = "You are a helpful AI assistant that analyzes search results."
	llmNode.PromptTemplate = "Based on the following search results about {{.query}}, provide a brief analysis:\n\n{{.formatted_result}}"
	llmNode.OutputKey = "analysis"
	
	// If Gemini is available, use it instead
	if cfg.LLM.Gemini.Enabled && cfg.LLM.Gemini.APIKey != "" {
		fmt.Println("🤖 Using Gemini provider for analysis")
		llmNode = mlgraph.NewLLMNode("analyze", "gemini", cfg.LLM.Gemini.DefaultModel)
		llmNode.ProviderConfig = &llm.ProviderConfig{
			APIKey:  cfg.LLM.Gemini.APIKey,
			BaseURL: cfg.LLM.Gemini.BaseURL,
			Timeout: cfg.LLM.Gemini.Timeout,
			RetryConfig: llm.RetryConfig{
				MaxRetries: cfg.LLM.Gemini.MaxRetries,
			},
		}
		llmNode.SystemPrompt = "You are a helpful AI assistant that analyzes search results."
		llmNode.PromptTemplate = "Based on the following search results about {{.query}}, provide a brief analysis:\n\n{{.formatted_result}}"
		llmNode.OutputKey = "analysis"
	} else {
		fmt.Println("🤖 Using mock provider for analysis (set GEMINI_API_KEY for real analysis)")
	}
	
	g.AddNode("analyze", llmNode)

	// Add quick answer node
	quickAnswerNode := mlgraph.NewFunctionNode(
		"quick_answer",
		func(ctx context.Context, s *mlgraph.State) error {
			query, exists := s.Get("query")
			if !exists {
				return fmt.Errorf("query not found in state")
			}
			queryStr := query.(string)

			// Execute the quick answer tool
			result, err := toolRegistry.ExecuteTool(ctx, "duckduckgo_quick_answer", map[string]interface{}{
				"query": queryStr,
			})

			if err != nil {
				return fmt.Errorf("quick answer failed: %w", err)
			}

			if !result.Success {
				return fmt.Errorf("quick answer failed: %s", result.Error)
			}

			s.Set("quick_answer", result.Data)
			fmt.Printf("\n💡 Quick Answer: %s\n", result.Data)
			return nil
		},
	)
	g.AddNode("quick_answer", quickAnswerNode)

	// Add end node
	endNode := mlgraph.NewEndNode("end")
	g.AddNode("end", endNode)

	// Connect nodes
	g.AddEdge("start", "search", 1.0)
	g.AddEdge("search", "format", 1.0)
	g.AddEdge("format", "analyze", 1.0)
	g.AddEdge("analyze", "quick_answer", 1.0)
	g.AddEdge("quick_answer", "end", 1.0)

	// Example queries to search
	queries := []string{
		"Go programming language",
		"machine learning basics",
		"quantum computing",
	}

	for _, query := range queries {
		fmt.Printf("\n%s\n", "============================================================")
		fmt.Printf("Processing query: %s\n", query)
		fmt.Printf("%s\n", "============================================================")

		// Create state for this execution
		state := mlgraph.NewState()
		state.Set("query", query)

		// Execute the graph
		ctx := context.Background()
		
		// Execute nodes in sequence
		nodes := []string{"start", "search", "format", "analyze", "quick_answer", "end"}
		startTime := time.Now()
		
		for _, nodeID := range nodes {
			node, exists := g.GetNode(nodeID)
			if !exists {
				log.Printf("Node %s not found", nodeID)
				continue
			}

			if err := node.Execute(ctx, state); err != nil {
				log.Printf("Node %s failed: %v", nodeID, err)
				break
			}
		}

		// Display results
		if analysis, exists := state.Get("analysis"); exists {
			fmt.Printf("\n📊 Analysis:\n%s\n", analysis)
		}

		// Display execution statistics
		duration := time.Since(startTime)
		fmt.Printf("\n📈 Execution Statistics:\n")
		fmt.Printf("   Total Duration: %v\n", duration)
		fmt.Printf("   Nodes Executed: %d\n", len(nodes))

		// List available tools (only for first query)
		if query == queries[0] {
			fmt.Printf("\n🔧 Available Tools in Registry:\n")
			tools := toolRegistry.ListTools()
			for _, tool := range tools {
				fmt.Printf("   - %s (v%s): %s\n", tool.Name, tool.Version, tool.Description)
				fmt.Printf("     Category: %s, Tags: %v\n", tool.Category, tool.Tags)
			}

			// Search for tools
			fmt.Printf("\n🔍 Tools matching 'search':\n")
			searchTools := toolRegistry.SearchTools("search")
			for _, tool := range searchTools {
				fmt.Printf("   - %s: %s\n", tool.Name, tool.Description)
			}
		}

		// Small delay between queries
		time.Sleep(1 * time.Second)
	}

	fmt.Println("\n✨ Custom tool example completed!")
}