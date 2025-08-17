package builtin

import (
	"fmt"
)

// RegisterAllTools registers all built-in tools
func RegisterAllTools() error {
	// Register HTTP tools
	if err := RegisterHTTPTools(); err != nil {
		return fmt.Errorf("failed to register HTTP tools: %w", err)
	}

	// Register file tools
	if err := RegisterFileTools(); err != nil {
		return fmt.Errorf("failed to register file tools: %w", err)
	}

	// Register text tools
	if err := RegisterTextTools(); err != nil {
		return fmt.Errorf("failed to register text tools: %w", err)
	}

	// Register math tools
	if err := RegisterMathTools(); err != nil {
		return fmt.Errorf("failed to register math tools: %w", err)
	}

	return nil
}

// GetBuiltinToolCategories returns all available built-in tool categories
func GetBuiltinToolCategories() []string {
	return []string{
		"network",
		"file",
		"text",
		"math",
	}
}

// GetBuiltinToolTags returns all available built-in tool tags
func GetBuiltinToolTags() []string {
	return []string{
		"http", "web", "api", "request", "url", "validation",
		"file", "read", "write", "filesystem", "directory", "json",
		"text", "transform", "string", "manipulation", "search", "replace", "regex", "extract", "format",
		"math", "calculator", "arithmetic", "functions", "statistics", "random", "conversion",
	}
}

// ToolInfo represents basic information about a built-in tool
type ToolInfo struct {
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Category     string   `json:"category"`
	Tags         []string `json:"tags"`
	Capabilities []string `json:"capabilities"`
	Permissions  []string `json:"permissions"`
}

// ListBuiltinTools returns information about all built-in tools
func ListBuiltinTools() []ToolInfo {
	return []ToolInfo{
		// HTTP Tools
		{
			Name:         "http_request",
			Description:  "Makes HTTP requests to web endpoints",
			Category:     "network",
			Tags:         []string{"http", "web", "api", "request"},
			Capabilities: []string{"network_access"},
			Permissions:  []string{"network_access"},
		},
		{
			Name:         "url_validator",
			Description:  "Validates and parses URLs",
			Category:     "network",
			Tags:         []string{"url", "validation", "parsing"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},

		// File Tools
		{
			Name:         "file_read",
			Description:  "Reads content from files",
			Category:     "file",
			Tags:         []string{"file", "read", "filesystem"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{"read_files"},
		},
		{
			Name:         "file_write",
			Description:  "Writes content to files",
			Category:     "file",
			Tags:         []string{"file", "write", "filesystem"},
			Capabilities: []string{"write_files"},
			Permissions:  []string{"write_files"},
		},
		{
			Name:         "directory_list",
			Description:  "Lists files and directories",
			Category:     "file",
			Tags:         []string{"directory", "list", "filesystem"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{"read_files"},
		},
		{
			Name:         "file_info",
			Description:  "Gets detailed information about files or directories",
			Category:     "file",
			Tags:         []string{"file", "info", "stat", "filesystem"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{"read_files"},
		},
		{
			Name:         "json_file_processor",
			Description:  "Reads and processes JSON files with validation",
			Category:     "file",
			Tags:         []string{"json", "file", "validation", "parsing"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{"read_files"},
		},

		// Text Tools
		{
			Name:         "text_transform",
			Description:  "Transforms text using various operations",
			Category:     "text",
			Tags:         []string{"text", "transform", "string", "manipulation"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "text_search_replace",
			Description:  "Searches and replaces text using patterns or literals",
			Category:     "text",
			Tags:         []string{"text", "search", "replace", "regex"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "text_extractor",
			Description:  "Extracts specific information from text",
			Category:     "text",
			Tags:         []string{"text", "extract", "parsing", "regex"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "text_validator",
			Description:  "Validates text against various criteria",
			Category:     "text",
			Tags:         []string{"text", "validation", "regex", "format"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "text_formatter",
			Description:  "Formats text with indentation, wrapping, and alignment",
			Category:     "text",
			Tags:         []string{"text", "format", "alignment", "wrapping"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},

		// Math Tools
		{
			Name:         "calculator",
			Description:  "Performs basic arithmetic calculations",
			Category:     "math",
			Tags:         []string{"calculator", "arithmetic", "math"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "math_functions",
			Description:  "Provides advanced mathematical functions",
			Category:     "math",
			Tags:         []string{"math", "functions", "trigonometry", "logarithm"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "statistics",
			Description:  "Calculates statistical measures for arrays of numbers",
			Category:     "math",
			Tags:         []string{"statistics", "math", "analysis", "data"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "random_number",
			Description:  "Generates random numbers",
			Category:     "math",
			Tags:         []string{"random", "number", "generator"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
		{
			Name:         "number_converter",
			Description:  "Converts numbers between different formats and bases",
			Category:     "math",
			Tags:         []string{"number", "conversion", "base", "format"},
			Capabilities: []string{"read_only"},
			Permissions:  []string{},
		},
	}
}
