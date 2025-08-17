package tools

import (
	"context"
	"fmt"
	"time"
)

// LegacyTool represents the original Tool struct from node.go
// This is imported to maintain compatibility
type LegacyTool struct {
	Name        string
	Description string
	Parameters  map[string]LegacyToolParameter
	Function    func(map[string]interface{}) (interface{}, error)
}

// LegacyToolParameter represents the original ToolParameter struct
type LegacyToolParameter struct {
	Type        string
	Description string
	Required    bool
	Default     interface{}
}

// ConvertLegacyTool converts a legacy Tool to an EnhancedTool
func ConvertLegacyTool(legacy LegacyTool) (*EnhancedTool, error) {
	enhanced := &EnhancedTool{
		Name:                legacy.Name,
		Description:         legacy.Description,
		Version:             "1.0.0",
		Category:            "legacy",
		Tags:                []string{"legacy"},
		Capabilities:        []ToolCapability{},
		RequiredPermissions: []Permission{},
		Config: ExecutionConfig{
			Timeout:         30 * time.Second,
			MaxRetries:      3,
			CacheResults:    false,
			ValidateInputs:  true,
			ValidateOutputs: false,
			Async:           false,
			RateLimited:     false,
			MaxConcurrency:  1,
		},
		Parameters: ParameterSchema{
			Type:       "object",
			Properties: make(map[string]ParameterDefinition),
			Required:   []string{},
		},
		Examples: []ToolExample{},
		Metadata: make(map[string]interface{}),
	}

	// Convert parameters
	for paramName, legacyParam := range legacy.Parameters {
		param := ParameterDefinition{
			Type:        legacyParam.Type,
			Description: legacyParam.Description,
			Default:     legacyParam.Default,
		}

		enhanced.Parameters.Properties[paramName] = param

		if legacyParam.Required {
			enhanced.Parameters.Required = append(enhanced.Parameters.Required, paramName)
		}
	}

	// Convert function
	if legacy.Function != nil {
		enhanced.Function = func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
			result, err := legacy.Function(args)
			if err != nil {
				return nil, err
			}

			return &ToolResult{
				Success:   true,
				Data:      result,
				Timestamp: time.Now(),
			}, nil
		}
	}

	return enhanced, nil
}

// ConvertToLegacyTool converts an EnhancedTool back to a legacy Tool
func ConvertToLegacyTool(enhanced *EnhancedTool) (LegacyTool, error) {
	legacy := LegacyTool{
		Name:        enhanced.Name,
		Description: enhanced.Description,
		Parameters:  make(map[string]LegacyToolParameter),
	}

	// Convert parameters
	for paramName, param := range enhanced.Parameters.Properties {
		legacyParam := LegacyToolParameter{
			Type:        param.Type,
			Description: param.Description,
			Default:     param.Default,
			Required:    false,
		}

		// Check if parameter is required
		for _, required := range enhanced.Parameters.Required {
			if required == paramName {
				legacyParam.Required = true
				break
			}
		}

		legacy.Parameters[paramName] = legacyParam
	}

	// Convert function
	if enhanced.Function != nil {
		legacy.Function = func(args map[string]interface{}) (interface{}, error) {
			result, err := enhanced.Function(context.Background(), args)
			if err != nil {
				return nil, err
			}

			if !result.Success {
				return nil, fmt.Errorf("%s", result.Error)
			}

			return result.Data, nil
		}
	}

	return legacy, nil
}

// ToolRegistryBridge provides a bridge between the tool registry and legacy tools
type ToolRegistryBridge struct {
	registry *ToolRegistry
}

// NewToolRegistryBridge creates a new bridge
func NewToolRegistryBridge(registry *ToolRegistry) *ToolRegistryBridge {
	return &ToolRegistryBridge{
		registry: registry,
	}
}

// RegisterLegacyTool registers a legacy tool
func (b *ToolRegistryBridge) RegisterLegacyTool(legacy LegacyTool) error {
	enhanced, err := ConvertLegacyTool(legacy)
	if err != nil {
		return err
	}

	return b.registry.RegisterTool(enhanced)
}

// GetLegacyTool retrieves a tool as a legacy tool
func (b *ToolRegistryBridge) GetLegacyTool(name string) (LegacyTool, error) {
	enhanced, err := b.registry.GetTool(name)
	if err != nil {
		return LegacyTool{}, err
	}

	return ConvertToLegacyTool(enhanced)
}

// ExecuteLegacyTool executes a tool and returns legacy-style results
func (b *ToolRegistryBridge) ExecuteLegacyTool(name string, args map[string]interface{}) (interface{}, error) {
	result, err := b.registry.ExecuteTool(context.Background(), name, args)
	if err != nil {
		return nil, err
	}

	if !result.Success {
		return nil, fmt.Errorf("%s", result.Error)
	}

	return result.Data, nil
}

// ListLegacyTools returns all tools as legacy tools
func (b *ToolRegistryBridge) ListLegacyTools() ([]LegacyTool, error) {
	enhanced := b.registry.ListTools()
	legacy := make([]LegacyTool, len(enhanced))

	for i, tool := range enhanced {
		converted, err := ConvertToLegacyTool(tool)
		if err != nil {
			return nil, fmt.Errorf("failed to convert tool %s: %w", tool.Name, err)
		}
		legacy[i] = converted
	}

	return legacy, nil
}

// Global bridge instance using the default registry
var defaultBridge = NewToolRegistryBridge(defaultRegistry)

// Package-level convenience functions for legacy compatibility

// RegisterLegacyTool registers a legacy tool in the default registry
func RegisterLegacyTool(tool LegacyTool) error {
	return defaultBridge.RegisterLegacyTool(tool)
}

// GetLegacyTool retrieves a tool as a legacy tool from the default registry
func GetLegacyTool(name string) (LegacyTool, error) {
	return defaultBridge.GetLegacyTool(name)
}

// ExecuteLegacyTool executes a tool with legacy-style results using the default registry
func ExecuteLegacyTool(name string, args map[string]interface{}) (interface{}, error) {
	return defaultBridge.ExecuteLegacyTool(name, args)
}

// ListLegacyTools returns all tools as legacy tools from the default registry
func ListLegacyTools() ([]LegacyTool, error) {
	return defaultBridge.ListLegacyTools()
}
