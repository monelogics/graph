package mlgraph

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestCodeNode_Basic(t *testing.T) {
	// Test basic Go code execution
	node := NewCodeNode("calc", "go")
	node.SetCode(`
		a := input["a"].(float64)
		b := input["b"].(float64)
		return map[string]interface{}{
			"sum": a + b,
			"product": a * b,
		}, nil
	`)
	node.InputKey = "calc_input"
	node.OutputKey = "calc_result"

	// Validate node
	if err := node.Validate(); err != nil {
		t.Fatalf("Failed to validate node: %v", err)
	}

	// Execute node
	state := NewState()
	state.Set("calc_input", map[string]interface{}{
		"a": 5.0,
		"b": 3.0,
	})

	ctx := context.Background()
	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Failed to execute code node: %v", err)
	}

	// Check result
	result, exists := state.Get("calc_result")
	if !exists {
		t.Fatal("Result not found in state")
	}

	execResult, ok := result.(*CodeExecutionResult)
	if !ok {
		t.Fatalf("Result is not CodeExecutionResult, got %T", result)
	}

	if execResult.Error != "" {
		t.Fatalf("Execution had error: %s", execResult.Error)
	}

	if execResult.ExitCode != 0 {
		t.Fatalf("Exit code was %d, expected 0", execResult.ExitCode)
	}

	// Check output values
	output, ok := execResult.Output.(map[string]interface{})
	if !ok {
		t.Fatalf("Output is not map[string]interface{}, got %T", execResult.Output)
	}

	if sum, ok := output["sum"].(float64); !ok || sum != 8.0 {
		t.Errorf("Sum is %v, expected 8.0", output["sum"])
	}

	if product, ok := output["product"].(float64); !ok || product != 15.0 {
		t.Errorf("Product is %v, expected 15.0", output["product"])
	}
}

func TestCodeNode_HelloWorld(t *testing.T) {
	// Test simple Hello World without input
	node := NewCodeNode("hello", "go")
	node.SetCode(`
		return "Hello, World!", nil
	`)
	node.OutputKey = "greeting"

	state := NewState()
	ctx := context.Background()

	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Failed to execute code node: %v", err)
	}

	result, _ := state.Get("greeting")
	execResult := result.(*CodeExecutionResult)

	if execResult.Output != "Hello, World!" {
		t.Errorf("Output is %v, expected 'Hello, World!'", execResult.Output)
	}
}

func TestCodeNode_CompilationError(t *testing.T) {
	// Test code with compilation error
	node := NewCodeNode("bad_code", "go")
	node.SetCode(`
		// This will cause a compilation error - invalid syntax
		if {
			return nil, nil
		}
	`)
	node.OutputKey = "result"
	node.ErrorKey = "error"

	state := NewState()
	ctx := context.Background()

	// Should not return error, but result should contain error
	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error == "" {
		t.Error("Expected compilation error in result")
	}

	if !strings.Contains(execResult.Error, "compilation failed") {
		t.Errorf("Error message doesn't mention compilation: %s", execResult.Error)
	}

	if execResult.ExitCode == 0 {
		t.Error("Exit code should be non-zero for compilation error")
	}
}

func TestCodeNode_RuntimeError(t *testing.T) {
	// Test code with runtime panic
	node := NewCodeNode("panic_code", "go")
	node.SetCode(`
		// This will cause a runtime panic
		var slice []int
		_ = slice[10] // Index out of bounds
		return "should not reach here", nil
	`)
	node.OutputKey = "result"

	state := NewState()
	ctx := context.Background()

	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error == "" {
		t.Error("Expected runtime error in result")
	}

	if execResult.ExitCode == 0 {
		t.Error("Exit code should be non-zero for runtime error")
	}
}

func TestCodeNode_Timeout(t *testing.T) {
	// Test code execution timeout
	node := NewCodeNode("slow_code", "go")
	node.SetCode(`
		// Simulate long-running code
		time.Sleep(5 * time.Second)
		return "done", nil
	`)
	node.OutputKey = "result"
	node.SetTimeout(100 * time.Millisecond)

	state := NewState()
	ctx := context.Background()

	start := time.Now()
	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	duration := time.Since(start)

	// Should timeout within reasonable time
	if duration > 1*time.Second {
		t.Errorf("Execution took %v, should have timed out quickly", duration)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error == "" {
		t.Error("Expected timeout error in result")
	}
}

func TestCodeNode_LargeOutput(t *testing.T) {
	// Test handling of large output
	node := NewCodeNode("large_output", "go")
	node.SetCode(`
		import "strings"
		
		// Generate large output (approx 6KB)
		var output strings.Builder
		for i := 0; i < 100; i++ {
			output.WriteString("This is a line of output that will be repeated many times.\n")
		}
		return output.String(), nil
	`)
	node.OutputKey = "result"
	node.SetMaxOutputSize(10 * 1024) // Limit to 10KB

	state := NewState()
	ctx := context.Background()

	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error != "" {
		t.Fatalf("Execution had error: %s", execResult.Error)
	}

	// Check if output was truncated or written to file
	if execResult.OutputFile != "" {
		// Large output was written to file
		if outputStr, ok := execResult.Output.(string); ok {
			if !strings.Contains(outputStr, "Output too large") {
				t.Error("Expected message about output being too large")
			}
		}
	} else {
		// Output should be present
		if output, ok := execResult.Output.(string); ok {
			if len(output) == 0 {
				t.Error("Output is empty")
			}
			// The output should contain our repeated text
			if !strings.Contains(output, "repeated many times") {
				t.Error("Output doesn't contain expected text")
			}
		} else {
			t.Errorf("Output is not a string: %T", execResult.Output)
		}
	}
}

func TestCodeNode_WithFullProgram(t *testing.T) {
	// Test with complete Go program
	node := NewCodeNode("full_program", "go")
	node.SetCode(`
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	var input map[string]interface{}
	if err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to decode input: %v\n", err)
		os.Exit(1)
	}
	
	name := input["name"].(string)
	age := int(input["age"].(float64))
	
	output := map[string]interface{}{
		"greeting": fmt.Sprintf("Hello %s, you are %d years old", name, age),
		"adult": age >= 18,
	}
	
	json.NewEncoder(os.Stdout).Encode(output)
}
	`)
	node.InputKey = "person"
	node.OutputKey = "result"

	state := NewState()
	state.Set("person", map[string]interface{}{
		"name": "Alice",
		"age":  25.0,
	})

	ctx := context.Background()
	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error != "" {
		t.Fatalf("Execution had error: %s", execResult.Error)
	}

	output := execResult.Output.(map[string]interface{})
	if greeting := output["greeting"].(string); greeting != "Hello Alice, you are 25 years old" {
		t.Errorf("Unexpected greeting: %s", greeting)
	}

	if adult := output["adult"].(bool); !adult {
		t.Error("Expected adult to be true")
	}
}

func TestCodeNode_Environment(t *testing.T) {
	// Test environment variable passing
	node := NewCodeNode("env_test", "go")
	node.SetCode(`
		secret := os.Getenv("SECRET_VALUE")
		if secret == "" {
			return nil, fmt.Errorf("SECRET_VALUE not set")
		}
		return map[string]interface{}{
			"secret": secret,
		}, nil
	`)
	node.OutputKey = "result"
	node.AddEnvironmentVariable("SECRET_VALUE", "test123")

	state := NewState()
	ctx := context.Background()

	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Error != "" {
		t.Fatalf("Execution had error: %s", execResult.Error)
	}

	output := execResult.Output.(map[string]interface{})
	if secret := output["secret"].(string); secret != "test123" {
		t.Errorf("Secret value is %s, expected test123", secret)
	}
}

func TestCodeNode_CodeFromState(t *testing.T) {
	// Test reading code from state
	node := NewCodeNode("dynamic_code", "go")
	node.SetCodeFromKey("code_source")
	node.OutputKey = "result"

	state := NewState()
	state.Set("code_source", `
		return "Code from state!", nil
	`)

	ctx := context.Background()
	if err := node.Execute(ctx, state); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}

	result, _ := state.Get("result")
	execResult := result.(*CodeExecutionResult)

	if execResult.Output != "Code from state!" {
		t.Errorf("Output is %v, expected 'Code from state!'", execResult.Output)
	}
}

func TestCodeNode_Validation(t *testing.T) {
	tests := []struct {
		name      string
		setup     func(*CodeNode)
		wantError bool
		errorMsg  string
	}{
		{
			name: "missing ID",
			setup: func(n *CodeNode) {
				n.ID = ""
			},
			wantError: true,
			errorMsg:  "must have an ID",
		},
		{
			name: "missing language",
			setup: func(n *CodeNode) {
				n.Language = ""
			},
			wantError: true,
			errorMsg:  "must specify a language",
		},
		{
			name: "unsupported language",
			setup: func(n *CodeNode) {
				n.Language = "rust"
			},
			wantError: true,
			errorMsg:  "unsupported language",
		},
		{
			name: "missing code and code key",
			setup: func(n *CodeNode) {
				n.Code = ""
				n.CodeFromKey = ""
			},
			wantError: true,
			errorMsg:  "must have either Code or CodeFromKey",
		},
		{
			name: "missing output key",
			setup: func(n *CodeNode) {
				n.OutputKey = ""
			},
			wantError: true,
			errorMsg:  "must have an output key",
		},
		{
			name: "negative timeout",
			setup: func(n *CodeNode) {
				n.Timeout = -1 * time.Second
			},
			wantError: true,
			errorMsg:  "timeout must be positive",
		},
		{
			name: "negative max output size",
			setup: func(n *CodeNode) {
				n.MaxOutputSize = -1
			},
			wantError: true,
			errorMsg:  "max output size must be positive",
		},
		{
			name: "valid node",
			setup: func(n *CodeNode) {
				// Node is already valid
			},
			wantError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := NewCodeNode("test", "go")
			node.SetCode("return nil, nil")
			node.OutputKey = "result"

			tt.setup(node)

			err := node.Validate()
			if tt.wantError {
				if err == nil {
					t.Error("Expected validation error, got nil")
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("Error message '%s' doesn't contain '%s'", err.Error(), tt.errorMsg)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected validation error: %v", err)
				}
			}
		})
	}
}

func TestCodeNode_UnsupportedLanguages(t *testing.T) {
	// Test that Python and JavaScript return appropriate errors
	languages := []struct {
		name string
		lang CodeLanguage
	}{
		{"Python", LanguagePython},
		{"JavaScript", LanguageJavaScript},
	}

	for _, lang := range languages {
		t.Run(lang.name, func(t *testing.T) {
			node := NewCodeNode("test", string(lang.lang))
			node.SetCode("print('Hello')")
			node.OutputKey = "result"

			state := NewState()
			ctx := context.Background()

			err := node.Execute(ctx, state)
			if err == nil {
				t.Error("Expected error for unsupported language")
			}

			if !strings.Contains(err.Error(), "not yet implemented") {
				t.Errorf("Error should mention not implemented: %v", err)
			}
		})
	}
}
