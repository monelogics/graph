package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// DuckDuckGoTool provides web search functionality using DuckDuckGo Instant Answer API
type DuckDuckGoTool struct {
	httpClient *http.Client
	maxResults int
}

// DuckDuckGoResult represents a search result from DuckDuckGo
type DuckDuckGoResult struct {
	Abstract       string `json:"Abstract"`
	AbstractText   string `json:"AbstractText"`
	AbstractSource string `json:"AbstractSource"`
	AbstractURL    string `json:"AbstractURL"`
	Answer         string `json:"Answer"`
	AnswerType     string `json:"AnswerType"`
	Definition     string `json:"Definition"`
	DefinitionURL  string `json:"DefinitionURL"`
	Heading        string `json:"Heading"`
	Image          string `json:"Image"`
	RelatedTopics  []struct {
		Result   string `json:"Result"`
		Text     string `json:"Text"`
		FirstURL string `json:"FirstURL"`
	} `json:"RelatedTopics"`
}

// NewDuckDuckGoTool creates a new DuckDuckGo search tool
func NewDuckDuckGoTool() *DuckDuckGoTool {
	return &DuckDuckGoTool{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		maxResults: 5,
	}
}

// WithHTTPClient sets a custom HTTP client
func (d *DuckDuckGoTool) WithHTTPClient(client *http.Client) *DuckDuckGoTool {
	d.httpClient = client
	return d
}

// WithMaxResults sets the maximum number of related topics to return
func (d *DuckDuckGoTool) WithMaxResults(max int) *DuckDuckGoTool {
	d.maxResults = max
	return d
}

// Search performs a search using DuckDuckGo Instant Answer API
func (d *DuckDuckGoTool) Search(ctx context.Context, query string) (map[string]interface{}, error) {
	// Build the API URL
	apiURL := fmt.Sprintf("https://api.duckduckgo.com/?q=%s&format=json&no_html=1",
		url.QueryEscape(query))

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	// Set user agent (required by DuckDuckGo API)
	req.Header.Set("User-Agent", "ML-Graph/1.0")

	// Execute request
	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// Parse JSON response
	var result DuckDuckGoResult
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	// Format the response
	response := make(map[string]interface{})
	response["query"] = query

	// Add instant answer if available
	if result.Abstract != "" {
		response["abstract"] = result.Abstract
		response["abstract_source"] = result.AbstractSource
		response["abstract_url"] = result.AbstractURL
	}

	// Add direct answer if available
	if result.Answer != "" {
		response["answer"] = result.Answer
		response["answer_type"] = result.AnswerType
	}

	// Add definition if available
	if result.Definition != "" {
		response["definition"] = result.Definition
		response["definition_url"] = result.DefinitionURL
	}

	// Add related topics (limited by maxResults)
	if len(result.RelatedTopics) > 0 {
		topics := []map[string]string{}
		limit := len(result.RelatedTopics)
		if limit > d.maxResults {
			limit = d.maxResults
		}

		for i := 0; i < limit; i++ {
			topic := result.RelatedTopics[i]
			if topic.Text != "" && topic.FirstURL != "" {
				topics = append(topics, map[string]string{
					"text": topic.Text,
					"url":  topic.FirstURL,
				})
			}
		}

		if len(topics) > 0 {
			response["related_topics"] = topics
		}
	}

	// Add heading if available
	if result.Heading != "" {
		response["heading"] = result.Heading
	}

	return response, nil
}

// QuickAnswer performs a search and returns a simple string answer
func (d *DuckDuckGoTool) QuickAnswer(ctx context.Context, query string) (string, error) {
	result, err := d.Search(ctx, query)
	if err != nil {
		return "", err
	}

	// Build a text response from the results
	var parts []string

	// Priority order: answer, abstract, definition, related topics
	if answer, ok := result["answer"].(string); ok && answer != "" {
		return answer, nil
	}

	if abstract, ok := result["abstract"].(string); ok && abstract != "" {
		parts = append(parts, abstract)
		if source, ok := result["abstract_source"].(string); ok && source != "" {
			parts = append(parts, fmt.Sprintf("Source: %s", source))
		}
	}

	if definition, ok := result["definition"].(string); ok && definition != "" {
		if len(parts) == 0 {
			parts = append(parts, definition)
		}
	}

	if topics, ok := result["related_topics"].([]map[string]string); ok && len(topics) > 0 {
		if len(parts) == 0 {
			topicTexts := []string{"Related information:"}
			for _, topic := range topics {
				if text, ok := topic["text"]; ok {
					topicTexts = append(topicTexts, fmt.Sprintf("• %s", text))
				}
			}
			parts = append(parts, strings.Join(topicTexts, "\n"))
		}
	}

	if len(parts) == 0 {
		return fmt.Sprintf("No direct answer found for: %s", query), nil
	}

	return strings.Join(parts, "\n"), nil
}

// RegisterDuckDuckGoTools registers DuckDuckGo search tools with the registry
func RegisterDuckDuckGoTools(registry *ToolRegistry) error {
	tool := NewDuckDuckGoTool()

	// Register the main search tool
	searchTool := &EnhancedTool{
		Name:        "duckduckgo_search",
		Description: "Search the web using DuckDuckGo Instant Answer API",
		Version:     "1.0.0",
		Category:    "search",
		Tags:        []string{"web", "search", "information", "duckduckgo"},
		Function: func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
			query, ok := args["query"].(string)
			if !ok {
				return &ToolResult{
					Success: false,
					Error:   "query must be a string",
				}, nil
			}

			// Optional: configure max results
			if maxResults, ok := args["max_results"].(float64); ok {
				tool.WithMaxResults(int(maxResults))
			}

			result, err := tool.Search(ctx, query)
			if err != nil {
				return &ToolResult{
					Success: false,
					Error:   err.Error(),
				}, nil
			}

			return &ToolResult{
				Success: true,
				Data:    result,
			}, nil
		},
		Parameters: ParameterSchema{
			Type: "object",
			Properties: map[string]ParameterDefinition{
				"query": {
					Type:        "string",
					Description: "The search query",
				},
				"max_results": {
					Type:        "number",
					Description: "Maximum number of related topics to return (default: 5)",
					Default:     5,
				},
			},
			Required: []string{"query"},
		},
		ReturnSchema: ReturnSchema{
			Type:        "object",
			Description: "Search results including abstract, answer, definition, and related topics",
		},
		Capabilities: []ToolCapability{
			CapabilityReadOnly,
			CapabilityNetworkAccess,
		},
		Config: ExecutionConfig{
			Timeout:        10 * time.Second,
			MaxRetries:     2,
			ValidateInputs: true,
		},
		Examples: []ToolExample{
			{
				Name:        "Basic search",
				Description: "Search for information about Go programming",
				Input: map[string]interface{}{
					"query": "Go programming language",
				},
				Output: map[string]interface{}{
					"abstract": "Go is a statically typed, compiled programming language designed at Google...",
					"heading":  "Go (programming language)",
				},
			},
		},
	}

	// Register the quick answer tool
	quickAnswerTool := &EnhancedTool{
		Name:        "duckduckgo_quick_answer",
		Description: "Get a quick text answer from DuckDuckGo",
		Version:     "1.0.0",
		Category:    "search",
		Tags:        []string{"web", "search", "answer", "duckduckgo"},
		Function: func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
			query, ok := args["query"].(string)
			if !ok {
				return &ToolResult{
					Success: false,
					Error:   "query must be a string",
				}, nil
			}

			answer, err := tool.QuickAnswer(ctx, query)
			if err != nil {
				return &ToolResult{
					Success: false,
					Error:   err.Error(),
				}, nil
			}

			return &ToolResult{
				Success: true,
				Data:    answer,
			}, nil
		},
		Parameters: ParameterSchema{
			Type: "object",
			Properties: map[string]ParameterDefinition{
				"query": {
					Type:        "string",
					Description: "The search query",
				},
			},
			Required: []string{"query"},
		},
		ReturnSchema: ReturnSchema{
			Type:        "string",
			Description: "A text answer to the query",
		},
		Capabilities: []ToolCapability{
			CapabilityReadOnly,
			CapabilityNetworkAccess,
		},
		Config: ExecutionConfig{
			Timeout:        10 * time.Second,
			MaxRetries:     2,
			ValidateInputs: true,
		},
		Examples: []ToolExample{
			{
				Name:        "Quick fact",
				Description: "Get a quick answer about the capital of France",
				Input: map[string]interface{}{
					"query": "capital of France",
				},
				Output: "Paris",
			},
		},
	}

	// Register both tools
	if err := registry.RegisterTool(searchTool); err != nil {
		return fmt.Errorf("registering search tool: %w", err)
	}

	if err := registry.RegisterTool(quickAnswerTool); err != nil {
		return fmt.Errorf("registering quick answer tool: %w", err)
	}

	return nil
}
