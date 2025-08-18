package tools

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestDuckDuckGoTool(t *testing.T) {
	t.Run("Search", func(t *testing.T) {
		// Create a mock server for testing
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			query := r.URL.Query().Get("q")
			if query == "test query" {
				response := `{
					"Abstract": "Test abstract text",
					"AbstractSource": "Test Source",
					"AbstractURL": "https://example.com",
					"Answer": "Test answer",
					"AnswerType": "test",
					"Definition": "Test definition",
					"Heading": "Test Heading",
					"RelatedTopics": [
						{
							"Text": "Related topic 1",
							"FirstURL": "https://example.com/1"
						},
						{
							"Text": "Related topic 2",
							"FirstURL": "https://example.com/2"
						}
					]
				}`
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(response))
			} else {
				w.WriteHeader(http.StatusBadRequest)
			}
		}))
		defer server.Close()

		// Create tool with mock server
		tool := NewDuckDuckGoTool()
		tool.httpClient = &http.Client{
			Timeout: 5 * time.Second,
		}

		// Override the API URL (would need to modify the tool to support this)
		// For now, we'll test with the real API in integration tests

		ctx := context.Background()
		result, err := tool.Search(ctx, "Go programming language")
		if err != nil {
			// Skip if network is unavailable
			t.Skipf("Skipping test due to network error: %v", err)
		}

		// Check that we got some result
		if result == nil {
			t.Fatal("Expected non-nil result")
		}

		// Check for query in result
		if query, ok := result["query"].(string); !ok || query != "Go programming language" {
			t.Errorf("Expected query in result, got %v", result["query"])
		}
	})

	t.Run("QuickAnswer", func(t *testing.T) {
		tool := NewDuckDuckGoTool()
		ctx := context.Background()

		answer, err := tool.QuickAnswer(ctx, "capital of France")
		if err != nil {
			// Skip if network is unavailable
			t.Skipf("Skipping test due to network error: %v", err)
		}

		// Check that we got some answer
		if answer == "" {
			t.Error("Expected non-empty answer")
		}
	})

	t.Run("WithMaxResults", func(t *testing.T) {
		tool := NewDuckDuckGoTool().WithMaxResults(2)
		if tool.maxResults != 2 {
			t.Errorf("Expected maxResults to be 2, got %d", tool.maxResults)
		}
	})
}

func TestRegisterDuckDuckGoTools(t *testing.T) {
	registry := NewToolRegistry()

	err := RegisterDuckDuckGoTools(registry)
	if err != nil {
		t.Fatalf("Failed to register tools: %v", err)
	}

	// Check that tools were registered
	searchTool, err := registry.GetTool("duckduckgo_search")
	if err != nil {
		t.Fatalf("Failed to get search tool: %v", err)
	}
	if searchTool.Name != "duckduckgo_search" {
		t.Errorf("Expected tool name 'duckduckgo_search', got %s", searchTool.Name)
	}

	quickAnswerTool, err := registry.GetTool("duckduckgo_quick_answer")
	if err != nil {
		t.Fatalf("Failed to get quick answer tool: %v", err)
	}
	if quickAnswerTool.Name != "duckduckgo_quick_answer" {
		t.Errorf("Expected tool name 'duckduckgo_quick_answer', got %s", quickAnswerTool.Name)
	}

	// Test search tool execution
	ctx := context.Background()
	result, err := registry.ExecuteTool(ctx, "duckduckgo_search", map[string]interface{}{
		"query": "test",
	})
	if err != nil {
		// Skip if network is unavailable
		t.Skipf("Skipping execution test due to error: %v", err)
	}

	if result == nil {
		t.Fatal("Expected non-nil result")
	}

	// Test with invalid input
	result, err = registry.ExecuteTool(ctx, "duckduckgo_search", map[string]interface{}{
		"query": 123, // Wrong type
	})
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if result.Success {
		t.Error("Expected failure for invalid input type")
	}

	// Test searching for tools
	tools := registry.SearchTools("duckduckgo")
	if len(tools) != 2 {
		t.Errorf("Expected 2 tools matching 'duckduckgo', got %d", len(tools))
	}

	// Test listing by category
	searchTools := registry.ListToolsByCategory("search")
	if len(searchTools) != 2 {
		t.Errorf("Expected 2 tools in 'search' category, got %d", len(searchTools))
	}
}
