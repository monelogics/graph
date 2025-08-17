package tools

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// ToolBuilder provides a fluent interface for building EnhancedTool instances
type ToolBuilder struct {
	tool *EnhancedTool
	err  error
}

// NewToolBuilder creates a new tool builder
func NewToolBuilder(name string) *ToolBuilder {
	return &ToolBuilder{
		tool: &EnhancedTool{
			Name:                name,
			Parameters:          ParameterSchema{Type: "object", Properties: make(map[string]ParameterDefinition)},
			Tags:                []string{},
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
			Metadata: make(map[string]interface{}),
		},
	}
}

// Description sets the tool description
func (b *ToolBuilder) Description(desc string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Description = desc
	return b
}

// Version sets the tool version
func (b *ToolBuilder) Version(version string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Version = version
	return b
}

// Author sets the tool author
func (b *ToolBuilder) Author(author string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Author = author
	return b
}

// Category sets the tool category
func (b *ToolBuilder) Category(category string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Category = category
	return b
}

// Tags sets the tool tags
func (b *ToolBuilder) Tags(tags ...string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Tags = append(b.tool.Tags, tags...)
	return b
}

// Function sets the tool function
func (b *ToolBuilder) Function(fn ToolFunction) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Function = fn
	return b
}

// SimpleFunction sets a simple function that doesn't use context
func (b *ToolBuilder) SimpleFunction(fn func(args map[string]interface{}) (interface{}, error)) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Function = func(ctx context.Context, args map[string]interface{}) (*ToolResult, error) {
		result, err := fn(args)
		if err != nil {
			return nil, err
		}
		return &ToolResult{
			Success: true,
			Data:    result,
		}, nil
	}
	return b
}

// Parameter adds a parameter to the tool
func (b *ToolBuilder) Parameter(name string, param ParameterDefinition) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Parameters.Properties[name] = param
	return b
}

// StringParameter adds a string parameter
func (b *ToolBuilder) StringParameter(name, description string) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "string",
			Description: description,
		},
	}
}

// NumberParameter adds a number parameter
func (b *ToolBuilder) NumberParameter(name, description string) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "number",
			Description: description,
		},
	}
}

// IntegerParameter adds an integer parameter
func (b *ToolBuilder) IntegerParameter(name, description string) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "integer",
			Description: description,
		},
	}
}

// BooleanParameter adds a boolean parameter
func (b *ToolBuilder) BooleanParameter(name, description string) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "boolean",
			Description: description,
		},
	}
}

// ArrayParameter adds an array parameter
func (b *ToolBuilder) ArrayParameter(name, description string, itemType ParameterDefinition) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "array",
			Description: description,
			Items:       &itemType,
		},
	}
}

// ObjectParameter adds an object parameter
func (b *ToolBuilder) ObjectParameter(name, description string) *ParameterBuilder {
	return &ParameterBuilder{
		builder:   b,
		paramName: name,
		param: ParameterDefinition{
			Type:        "object",
			Description: description,
		},
	}
}

// RequiredParameter marks a parameter as required
func (b *ToolBuilder) RequiredParameter(name string) *ToolBuilder {
	if b.err != nil {
		return b
	}

	// Check if parameter exists
	if _, exists := b.tool.Parameters.Properties[name]; !exists {
		b.err = fmt.Errorf("parameter %s does not exist", name)
		return b
	}

	// Add to required list if not already present
	for _, req := range b.tool.Parameters.Required {
		if req == name {
			return b // Already required
		}
	}

	b.tool.Parameters.Required = append(b.tool.Parameters.Required, name)
	return b
}

// RequiredParameters marks multiple parameters as required
func (b *ToolBuilder) RequiredParameters(names ...string) *ToolBuilder {
	for _, name := range names {
		b.RequiredParameter(name)
		if b.err != nil {
			return b
		}
	}
	return b
}

// ReturnSchema sets the return schema
func (b *ToolBuilder) ReturnSchema(returnType, description string) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.ReturnSchema = ReturnSchema{
		Type:        returnType,
		Description: description,
	}
	return b
}

// Capability adds a capability
func (b *ToolBuilder) Capability(cap ToolCapability) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Capabilities = append(b.tool.Capabilities, cap)
	return b
}

// Permission adds a required permission
func (b *ToolBuilder) Permission(perm Permission) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.RequiredPermissions = append(b.tool.RequiredPermissions, perm)
	return b
}

// Timeout sets the execution timeout
func (b *ToolBuilder) Timeout(timeout time.Duration) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.Timeout = timeout
	return b
}

// MaxRetries sets the maximum number of retries
func (b *ToolBuilder) MaxRetries(retries int) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.MaxRetries = retries
	return b
}

// CacheResults enables result caching
func (b *ToolBuilder) CacheResults(cache bool) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.CacheResults = cache
	return b
}

// ValidateInputs enables input validation
func (b *ToolBuilder) ValidateInputs(validate bool) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.ValidateInputs = validate
	return b
}

// ValidateOutputs enables output validation
func (b *ToolBuilder) ValidateOutputs(validate bool) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.ValidateOutputs = validate
	return b
}

// Async enables asynchronous execution
func (b *ToolBuilder) Async(async bool) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.Async = async
	return b
}

// MaxConcurrency sets the maximum concurrency
func (b *ToolBuilder) MaxConcurrency(max int) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Config.MaxConcurrency = max
	return b
}

// Example adds an example
func (b *ToolBuilder) Example(name, description string, input map[string]interface{}, output interface{}) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Examples = append(b.tool.Examples, ToolExample{
		Name:        name,
		Description: description,
		Input:       input,
		Output:      output,
	})
	return b
}

// Metadata sets metadata
func (b *ToolBuilder) Metadata(key string, value interface{}) *ToolBuilder {
	if b.err != nil {
		return b
	}
	b.tool.Metadata[key] = value
	return b
}

// Build creates the EnhancedTool
func (b *ToolBuilder) Build() (*EnhancedTool, error) {
	if b.err != nil {
		return nil, b.err
	}

	if b.tool.Name == "" {
		return nil, fmt.Errorf("tool name is required")
	}

	if b.tool.Function == nil {
		return nil, fmt.Errorf("tool function is required")
	}

	if b.tool.Description == "" {
		return nil, fmt.Errorf("tool description is required")
	}

	return b.tool, nil
}

// Register builds and registers the tool in the default registry
func (b *ToolBuilder) Register() error {
	tool, err := b.Build()
	if err != nil {
		return err
	}

	return RegisterTool(tool)
}

// ParameterBuilder provides a fluent interface for building parameters
type ParameterBuilder struct {
	builder   *ToolBuilder
	paramName string
	param     ParameterDefinition
}

// Default sets the default value
func (p *ParameterBuilder) Default(value interface{}) *ParameterBuilder {
	p.param.Default = value
	return p
}

// Enum sets allowed enum values
func (p *ParameterBuilder) Enum(values ...interface{}) *ParameterBuilder {
	p.param.Enum = values
	return p
}

// Min sets the minimum value (for numbers)
func (p *ParameterBuilder) Min(min float64) *ParameterBuilder {
	p.param.Minimum = &min
	return p
}

// Max sets the maximum value (for numbers)
func (p *ParameterBuilder) Max(max float64) *ParameterBuilder {
	p.param.Maximum = &max
	return p
}

// MinLength sets the minimum length (for strings)
func (p *ParameterBuilder) MinLength(min int) *ParameterBuilder {
	p.param.MinLength = &min
	return p
}

// MaxLength sets the maximum length (for strings)
func (p *ParameterBuilder) MaxLength(max int) *ParameterBuilder {
	p.param.MaxLength = &max
	return p
}

// Pattern sets a regex pattern (for strings)
func (p *ParameterBuilder) Pattern(pattern string) *ParameterBuilder {
	p.param.Pattern = pattern
	return p
}

// Format sets the format (e.g., "email", "uri")
func (p *ParameterBuilder) Format(format string) *ParameterBuilder {
	p.param.Format = format
	return p
}

// Required marks this parameter as required
func (p *ParameterBuilder) Required() *ParameterBuilder {
	p.builder.tool.Parameters.Required = append(p.builder.tool.Parameters.Required, p.paramName)
	return p
}

// Add completes the parameter and adds it to the tool
func (p *ParameterBuilder) Add() *ToolBuilder {
	p.builder.tool.Parameters.Properties[p.paramName] = p.param
	return p.builder
}

// Convenience functions for common tool patterns

// SimpleCalculatorTool creates a simple calculator tool
func SimpleCalculatorTool() *ToolBuilder {
	return NewToolBuilder("calculator").
		Description("Performs basic arithmetic calculations").
		Category("math").
		Tags("calculator", "arithmetic", "math").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			operation := args["operation"].(string)
			a := args["a"].(float64)
			b := args["b"].(float64)

			switch operation {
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
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("operation", "The arithmetic operation to perform").Enum("add", "subtract", "multiply", "divide").Required().Add().
		NumberParameter("a", "The first number").Required().Add().
		NumberParameter("b", "The second number").Required().Add().
		ReturnSchema("number", "The result of the arithmetic operation").
		Example("Addition", "Add two numbers", map[string]interface{}{
			"operation": "add",
			"a":         5.0,
			"b":         3.0,
		}, 8.0)
}

// TextTransformTool creates a text transformation tool
func TextTransformTool() *ToolBuilder {
	return NewToolBuilder("text_transform").
		Description("Transforms text using various operations").
		Category("text").
		Tags("text", "transform", "string").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			text := args["text"].(string)
			operation := args["operation"].(string)

			switch operation {
			case "uppercase":
				return strings.ToUpper(text), nil
			case "lowercase":
				return strings.ToLower(text), nil
			case "reverse":
				runes := []rune(text)
				for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
					runes[i], runes[j] = runes[j], runes[i]
				}
				return string(runes), nil
			case "length":
				return len(text), nil
			default:
				return nil, fmt.Errorf("unsupported operation: %s", operation)
			}
		}).
		StringParameter("text", "The text to transform").Required().Add().
		StringParameter("operation", "The transformation operation").Enum("uppercase", "lowercase", "reverse", "length").Required().Add().
		ReturnSchema("string", "The transformed text").
		Example("Uppercase", "Convert text to uppercase", map[string]interface{}{
			"text":      "hello world",
			"operation": "uppercase",
		}, "HELLO WORLD")
}
