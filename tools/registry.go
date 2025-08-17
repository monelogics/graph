package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"
)

// ToolRegistry manages a collection of tools with categorization and discovery
type ToolRegistry struct {
	mu         sync.RWMutex
	tools      map[string]*EnhancedTool
	categories map[string][]string // category -> tool names
	tags       map[string][]string // tag -> tool names
	metadata   map[string]interface{}
}

// EnhancedTool represents an enhanced tool with additional metadata and capabilities
type EnhancedTool struct {
	// Basic tool information
	Name        string `json:"name"`
	Description string `json:"description"`
	Version     string `json:"version"`
	Author      string `json:"author,omitempty"`

	// Function definition
	Function ToolFunction `json:"-"` // Not serialized

	// Schema and validation
	Parameters   ParameterSchema `json:"parameters"`
	ReturnSchema ReturnSchema    `json:"return_schema,omitempty"`

	// Categorization
	Category string   `json:"category"`
	Tags     []string `json:"tags"`

	// Capabilities
	Capabilities []ToolCapability `json:"capabilities"`

	// Access control
	RequiredPermissions []Permission `json:"required_permissions,omitempty"`

	// Execution configuration
	Config ExecutionConfig `json:"config"`

	// Documentation
	Examples []ToolExample `json:"examples,omitempty"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`

	// Runtime information
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Usage     UsageStats `json:"usage"`
}

// ToolFunction represents the actual function implementation
type ToolFunction func(ctx context.Context, args map[string]interface{}) (*ToolResult, error)

// ParameterSchema defines the schema for tool parameters
type ParameterSchema struct {
	Type       string                         `json:"type"` // "object"
	Properties map[string]ParameterDefinition `json:"properties"`
	Required   []string                       `json:"required,omitempty"`
	Additional bool                           `json:"additionalProperties,omitempty"`
}

// ParameterDefinition defines a single parameter
type ParameterDefinition struct {
	Type        string               `json:"type"`
	Description string               `json:"description"`
	Default     interface{}          `json:"default,omitempty"`
	Enum        []interface{}        `json:"enum,omitempty"`
	Minimum     *float64             `json:"minimum,omitempty"`
	Maximum     *float64             `json:"maximum,omitempty"`
	MinLength   *int                 `json:"minLength,omitempty"`
	MaxLength   *int                 `json:"maxLength,omitempty"`
	Pattern     string               `json:"pattern,omitempty"`
	Format      string               `json:"format,omitempty"`
	Items       *ParameterDefinition `json:"items,omitempty"` // For arrays
}

// ReturnSchema defines the expected return type
type ReturnSchema struct {
	Type        string                         `json:"type"`
	Description string                         `json:"description"`
	Properties  map[string]ParameterDefinition `json:"properties,omitempty"`
}

// ToolCapability represents what a tool can do
type ToolCapability string

const (
	CapabilityReadOnly      ToolCapability = "read_only"
	CapabilityWriteFiles    ToolCapability = "write_files"
	CapabilityNetworkAccess ToolCapability = "network_access"
	CapabilitySystemAccess  ToolCapability = "system_access"
	CapabilityAsync         ToolCapability = "async"
	CapabilityStreaming     ToolCapability = "streaming"
	CapabilityCaching       ToolCapability = "caching"
	CapabilityValidation    ToolCapability = "validation"
)

// Permission represents a required permission
type Permission string

const (
	PermissionReadFiles     Permission = "read_files"
	PermissionWriteFiles    Permission = "write_files"
	PermissionNetworkAccess Permission = "network_access"
	PermissionSystemAccess  Permission = "system_access"
	PermissionExecute       Permission = "execute"
)

// ExecutionConfig defines execution parameters
type ExecutionConfig struct {
	Timeout         time.Duration `json:"timeout"`
	MaxRetries      int           `json:"max_retries"`
	CacheResults    bool          `json:"cache_results"`
	ValidateInputs  bool          `json:"validate_inputs"`
	ValidateOutputs bool          `json:"validate_outputs"`
	Async           bool          `json:"async"`
	RateLimited     bool          `json:"rate_limited"`
	MaxConcurrency  int           `json:"max_concurrency"`
}

// ToolExample provides usage examples
type ToolExample struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Input       map[string]interface{} `json:"input"`
	Output      interface{}            `json:"output"`
}

// UsageStats tracks tool usage
type UsageStats struct {
	CallCount     int64         `json:"call_count"`
	ErrorCount    int64         `json:"error_count"`
	LastUsed      time.Time     `json:"last_used"`
	AvgDuration   time.Duration `json:"avg_duration"`
	TotalDuration time.Duration `json:"total_duration"`
}

// ToolResult represents the result of a tool execution
type ToolResult struct {
	Success   bool                   `json:"success"`
	Data      interface{}            `json:"data,omitempty"`
	Error     string                 `json:"error,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	Duration  time.Duration          `json:"duration"`
	Timestamp time.Time              `json:"timestamp"`
	CacheHit  bool                   `json:"cache_hit,omitempty"`
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry() *ToolRegistry {
	return &ToolRegistry{
		tools:      make(map[string]*EnhancedTool),
		categories: make(map[string][]string),
		tags:       make(map[string][]string),
		metadata:   make(map[string]interface{}),
	}
}

// RegisterTool registers a tool in the registry
func (r *ToolRegistry) RegisterTool(tool *EnhancedTool) error {
	if tool == nil {
		return fmt.Errorf("tool cannot be nil")
	}

	if tool.Name == "" {
		return fmt.Errorf("tool name cannot be empty")
	}

	// Validate the tool
	if err := r.validateTool(tool); err != nil {
		return fmt.Errorf("tool validation failed: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if tool already exists
	if existing, exists := r.tools[tool.Name]; exists {
		return fmt.Errorf("tool %s already exists (version %s)", tool.Name, existing.Version)
	}

	// Set timestamps
	now := time.Now()
	tool.CreatedAt = now
	tool.UpdatedAt = now

	// Initialize usage stats
	tool.Usage = UsageStats{}

	// Register the tool
	r.tools[tool.Name] = tool

	// Update category index
	if tool.Category != "" {
		r.categories[tool.Category] = append(r.categories[tool.Category], tool.Name)
	}

	// Update tag index
	for _, tag := range tool.Tags {
		r.tags[tag] = append(r.tags[tag], tool.Name)
	}

	return nil
}

// GetTool retrieves a tool by name
func (r *ToolRegistry) GetTool(name string) (*EnhancedTool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tool, exists := r.tools[name]
	if !exists {
		return nil, fmt.Errorf("tool %s not found", name)
	}

	return tool, nil
}

// ExecuteTool executes a tool with the given parameters
func (r *ToolRegistry) ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (*ToolResult, error) {
	tool, err := r.GetTool(name)
	if err != nil {
		return nil, err
	}

	startTime := time.Now()

	// Update usage stats (pre-execution)
	r.updateUsageStats(name, false, 0)

	// Validate inputs if configured
	if tool.Config.ValidateInputs {
		if err := r.validateParameters(tool, args); err != nil {
			r.updateUsageStats(name, true, time.Since(startTime))
			return &ToolResult{
				Success:   false,
				Error:     fmt.Sprintf("input validation failed: %v", err),
				Duration:  time.Since(startTime),
				Timestamp: time.Now(),
			}, nil
		}
	}

	// Execute with timeout if configured
	if tool.Config.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, tool.Config.Timeout)
		defer cancel()
	}

	// Execute the tool
	result, err := tool.Function(ctx, args)
	duration := time.Since(startTime)

	if err != nil {
		r.updateUsageStats(name, true, duration)
		return &ToolResult{
			Success:   false,
			Error:     err.Error(),
			Duration:  duration,
			Timestamp: time.Now(),
		}, nil
	}

	if result == nil {
		result = &ToolResult{
			Success:   true,
			Duration:  duration,
			Timestamp: time.Now(),
		}
	} else {
		result.Duration = duration
		result.Timestamp = time.Now()
	}

	// Validate outputs if configured
	if tool.Config.ValidateOutputs && result.Success {
		if err := r.validateOutput(tool, result.Data); err != nil {
			result.Success = false
			result.Error = fmt.Sprintf("output validation failed: %v", err)
		}
	}

	// Update usage stats (post-execution)
	r.updateUsageStats(name, !result.Success, duration)

	return result, nil
}

// ListTools returns all registered tools
func (r *ToolRegistry) ListTools() []*EnhancedTool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]*EnhancedTool, 0, len(r.tools))
	for _, tool := range r.tools {
		tools = append(tools, tool)
	}

	return tools
}

// ListToolsByCategory returns tools in a specific category
func (r *ToolRegistry) ListToolsByCategory(category string) []*EnhancedTool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	toolNames, exists := r.categories[category]
	if !exists {
		return []*EnhancedTool{}
	}

	tools := make([]*EnhancedTool, 0, len(toolNames))
	for _, name := range toolNames {
		if tool, exists := r.tools[name]; exists {
			tools = append(tools, tool)
		}
	}

	return tools
}

// ListToolsByTag returns tools with a specific tag
func (r *ToolRegistry) ListToolsByTag(tag string) []*EnhancedTool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	toolNames, exists := r.tags[tag]
	if !exists {
		return []*EnhancedTool{}
	}

	tools := make([]*EnhancedTool, 0, len(toolNames))
	for _, name := range toolNames {
		if tool, exists := r.tools[name]; exists {
			tools = append(tools, tool)
		}
	}

	return tools
}

// SearchTools searches for tools by name, description, or tags
func (r *ToolRegistry) SearchTools(query string) []*EnhancedTool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	query = strings.ToLower(query)
	var matches []*EnhancedTool

	for _, tool := range r.tools {
		// Check name
		if strings.Contains(strings.ToLower(tool.Name), query) {
			matches = append(matches, tool)
			continue
		}

		// Check description
		if strings.Contains(strings.ToLower(tool.Description), query) {
			matches = append(matches, tool)
			continue
		}

		// Check tags
		for _, tag := range tool.Tags {
			if strings.Contains(strings.ToLower(tag), query) {
				matches = append(matches, tool)
				break
			}
		}
	}

	return matches
}

// GetCategories returns all available categories
func (r *ToolRegistry) GetCategories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	categories := make([]string, 0, len(r.categories))
	for category := range r.categories {
		categories = append(categories, category)
	}

	return categories
}

// GetTags returns all available tags
func (r *ToolRegistry) GetTags() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tags := make([]string, 0, len(r.tags))
	for tag := range r.tags {
		tags = append(tags, tag)
	}

	return tags
}

// ExportSchema exports tool schemas in JSON format
func (r *ToolRegistry) ExportSchema() ([]byte, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	schema := make(map[string]interface{})
	schema["version"] = "1.0"
	schema["tools"] = r.tools
	schema["categories"] = r.categories
	schema["tags"] = r.tags
	schema["metadata"] = r.metadata

	return json.MarshalIndent(schema, "", "  ")
}

// Helper methods

func (r *ToolRegistry) validateTool(tool *EnhancedTool) error {
	if tool.Function == nil {
		return fmt.Errorf("tool function cannot be nil")
	}

	if tool.Parameters.Type != "object" && tool.Parameters.Type != "" {
		return fmt.Errorf("parameter type must be 'object' or empty")
	}

	// Validate parameter definitions
	for paramName, param := range tool.Parameters.Properties {
		if param.Type == "" {
			return fmt.Errorf("parameter %s must have a type", paramName)
		}
	}

	return nil
}

func (r *ToolRegistry) validateParameters(tool *EnhancedTool, args map[string]interface{}) error {
	// Check required parameters
	for _, required := range tool.Parameters.Required {
		if _, exists := args[required]; !exists {
			return fmt.Errorf("required parameter %s is missing", required)
		}
	}

	// Validate parameter types and constraints
	for paramName, param := range tool.Parameters.Properties {
		value, exists := args[paramName]
		if !exists {
			if param.Default != nil {
				args[paramName] = param.Default
			}
			continue
		}

		if err := r.validateParameterValue(param, value); err != nil {
			return fmt.Errorf("parameter %s: %w", paramName, err)
		}
	}

	return nil
}

func (r *ToolRegistry) validateParameterValue(param ParameterDefinition, value interface{}) error {
	// Type validation
	switch param.Type {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
		str := value.(string)

		// Length validation
		if param.MinLength != nil && len(str) < *param.MinLength {
			return fmt.Errorf("string too short: %d < %d", len(str), *param.MinLength)
		}
		if param.MaxLength != nil && len(str) > *param.MaxLength {
			return fmt.Errorf("string too long: %d > %d", len(str), *param.MaxLength)
		}

	case "number", "integer":
		var num float64
		switch v := value.(type) {
		case int:
			num = float64(v)
		case int64:
			num = float64(v)
		case float64:
			num = v
		case float32:
			num = float64(v)
		default:
			return fmt.Errorf("expected number, got %T", value)
		}

		// Range validation
		if param.Minimum != nil && num < *param.Minimum {
			return fmt.Errorf("number too small: %f < %f", num, *param.Minimum)
		}
		if param.Maximum != nil && num > *param.Maximum {
			return fmt.Errorf("number too large: %f > %f", num, *param.Maximum)
		}

	case "boolean":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("expected boolean, got %T", value)
		}

	case "array":
		if !isSlice(value) {
			return fmt.Errorf("expected array, got %T", value)
		}

	case "object":
		if !isMap(value) {
			return fmt.Errorf("expected object, got %T", value)
		}
	}

	// Enum validation
	if len(param.Enum) > 0 {
		found := false
		for _, enumValue := range param.Enum {
			if reflect.DeepEqual(value, enumValue) {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("value not in allowed enum values")
		}
	}

	return nil
}

func (r *ToolRegistry) validateOutput(tool *EnhancedTool, output interface{}) error {
	if tool.ReturnSchema.Type == "" {
		return nil // No validation required
	}

	// Basic type validation for return schema
	param := ParameterDefinition{
		Type: tool.ReturnSchema.Type,
	}

	return r.validateParameterValue(param, output)
}

func (r *ToolRegistry) updateUsageStats(name string, isError bool, duration time.Duration) {
	r.mu.Lock()
	defer r.mu.Unlock()

	tool, exists := r.tools[name]
	if !exists {
		return
	}

	tool.Usage.CallCount++
	tool.Usage.LastUsed = time.Now()
	tool.Usage.TotalDuration += duration

	if isError {
		tool.Usage.ErrorCount++
	}

	// Calculate average duration
	if tool.Usage.CallCount > 0 {
		tool.Usage.AvgDuration = tool.Usage.TotalDuration / time.Duration(tool.Usage.CallCount)
	}

	tool.UpdatedAt = time.Now()
}

// Utility functions

func isSlice(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.Slice
}

func isMap(v interface{}) bool {
	return reflect.TypeOf(v).Kind() == reflect.Map
}

// Global registry instance
var defaultRegistry = NewToolRegistry()

// Package-level convenience functions

// RegisterTool registers a tool in the default registry
func RegisterTool(tool *EnhancedTool) error {
	return defaultRegistry.RegisterTool(tool)
}

// GetTool retrieves a tool from the default registry
func GetTool(name string) (*EnhancedTool, error) {
	return defaultRegistry.GetTool(name)
}

// ExecuteTool executes a tool using the default registry
func ExecuteTool(ctx context.Context, name string, args map[string]interface{}) (*ToolResult, error) {
	return defaultRegistry.ExecuteTool(ctx, name, args)
}

// ListTools returns all tools from the default registry
func ListTools() []*EnhancedTool {
	return defaultRegistry.ListTools()
}

// SearchTools searches tools in the default registry
func SearchTools(query string) []*EnhancedTool {
	return defaultRegistry.SearchTools(query)
}
