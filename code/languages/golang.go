package languages

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/monelogics/graph/code"
)

// GoExecutor implements code execution for Go
type GoExecutor struct {
	*code.BaseExecutor
}

// NewGoExecutor creates a new Go code executor
func NewGoExecutor() *GoExecutor {
	return &GoExecutor{
		BaseExecutor: code.NewBaseExecutor("go"),
	}
}

// Language returns the language this executor supports
func (e *GoExecutor) Language() code.Language {
	return code.LanguageGo
}

// Execute runs Go code in a sandboxed environment
func (e *GoExecutor) Execute(ctx context.Context, req *code.ExecutionRequest) (*code.ExecutionResult, error) {
	startTime := time.Now()
	result := &code.ExecutionResult{
		ExitCode: 0,
	}

	// Create working directory
	workDir := req.WorkDir
	if workDir == "" {
		dir, err := e.BaseExecutor.CreateWorkDir(req.PreserveWorkDir)
		if err != nil {
			return nil, fmt.Errorf("failed to create work directory: %w", err)
		}
		workDir = dir

		if !req.PreserveWorkDir {
			defer e.BaseExecutor.CleanupWorkDir()
		}
	}

	// Prepare the Go code
	goCode, err := e.prepareGoCode(req.Code, req.Input != nil)
	if err != nil {
		result.Error = fmt.Errorf("failed to prepare Go code: %w", err).Error()
		result.ExitCode = 1
		return result, nil
	}

	// Write the Go code to a file
	codeFile := filepath.Join(workDir, "main.go")
	if err := os.WriteFile(codeFile, []byte(goCode), 0644); err != nil {
		return nil, fmt.Errorf("failed to write code file: %w", err)
	}

	// Create go.mod file for the module
	goModContent := `module mlgraph-code

go 1.19
`
	goModFile := filepath.Join(workDir, "go.mod")
	if err := os.WriteFile(goModFile, []byte(goModContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write go.mod file: %w", err)
	}

	// Compile the Go code
	compileCmd := exec.CommandContext(ctx, "go", "build", "-o", "program", "main.go")
	compileCmd.Dir = workDir

	var compileStderr bytes.Buffer
	compileCmd.Stderr = &compileStderr

	if err := compileCmd.Run(); err != nil {
		// Compilation failed
		result.Error = fmt.Sprintf("compilation failed: %s", compileStderr.String())
		result.ExitCode = 1
		result.Duration = time.Since(startTime)
		return result, nil
	}

	// Prepare input
	var stdinBuffer bytes.Buffer
	if req.Input != nil {
		inputJSON, err := json.Marshal(req.Input)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal input: %w", err)
		}
		stdinBuffer.Write(inputJSON)
	}

	// Create sandbox configuration
	sandboxConfig := &code.SandboxConfig{
		MemoryLimit:  req.MemoryLimit,
		CPULimit:     req.CPULimit,
		MaxProcesses: req.MaxProcesses,
		NoNetwork:    !req.EnableNetwork,
		NoFileWrite:  !req.EnableFileWrite,
	}

	// Create sandbox
	sandbox, err := code.CreateSandbox(workDir, sandboxConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create sandbox: %w", err)
	}

	// Run the compiled program
	runCmd := exec.CommandContext(ctx, filepath.Join(workDir, "program"))
	runCmd.Dir = workDir
	runCmd.Stdin = &stdinBuffer

	// Apply sandbox restrictions
	if err := sandbox.Execute(runCmd); err != nil {
		return nil, fmt.Errorf("failed to apply sandbox: %w", err)
	}

	// Set environment variables
	if len(req.Environment) > 0 {
		env := os.Environ()
		for k, v := range req.Environment {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		runCmd.Env = env
	}

	// Capture output with size limits
	var stdout, stderr bytes.Buffer
	if req.MaxOutputSize > 0 {
		runCmd.Stdout = &code.LimitedWriter{
			Writer: &stdout,
			Limit:  req.MaxOutputSize,
		}
		runCmd.Stderr = &code.LimitedWriter{
			Writer: &stderr,
			Limit:  req.MaxOutputSize,
		}
	} else {
		runCmd.Stdout = &stdout
		runCmd.Stderr = &stderr
	}

	// Run the program with timeout
	runErr := runCmd.Run()
	result.Duration = time.Since(startTime)

	// Check for errors
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			result.ExitCode = exitErr.ExitCode()
		} else {
			result.ExitCode = 1
		}
		result.Error = fmt.Sprintf("execution failed: %v\nstderr: %s", runErr, stderr.String())
	}

	// Handle output
	output := stdout.Bytes()
	if len(output) > 0 {
		// Try to parse as JSON
		var jsonOutput interface{}
		if err := json.Unmarshal(output, &jsonOutput); err == nil {
			result.Output = jsonOutput
		} else {
			// Not JSON, store as string
			result.Output = string(output)
		}

		// If output is too large, write to file
		if req.MaxOutputSize > 0 && int64(len(output)) > req.MaxOutputSize {
			outputFile := filepath.Join(workDir, fmt.Sprintf("output_%d.txt", time.Now().Unix()))
			if err := os.WriteFile(outputFile, output, 0644); err == nil {
				result.OutputFile = outputFile
				result.Output = fmt.Sprintf("Output too large (%d bytes), written to %s", len(output), outputFile)
			}
		}
	}

	// Add stderr to error if present
	if stderr.Len() > 0 && result.Error == "" {
		result.Error = stderr.String()
	}

	return result, nil
}

// prepareGoCode prepares the Go code for execution
func (e *GoExecutor) prepareGoCode(code string, hasInput bool) (string, error) {
	// Check if the code already has a package declaration
	if strings.Contains(code, "package ") {
		// Code already has package declaration, use as-is
		return code, nil
	}

	// Wrap the code in a main function if it doesn't have one
	if !strings.Contains(code, "func main()") {
		// Parse any import statements from the user code
		lines := strings.Split(code, "\n")
		var imports []string
		var codeWithoutImports []string

		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "import ") {
				// Extract the import
				importSpec := strings.TrimPrefix(trimmed, "import ")
				imports = append(imports, strings.Trim(importSpec, "\""))
			} else {
				codeWithoutImports = append(codeWithoutImports, line)
			}
		}

		// Create a wrapper program
		var wrapper strings.Builder
		wrapper.WriteString("package main\n\n")
		wrapper.WriteString("import (\n")
		wrapper.WriteString("\t\"encoding/json\"\n")
		wrapper.WriteString("\t\"fmt\"\n")
		wrapper.WriteString("\t\"os\"\n")

		// Add user-specified imports
		for _, imp := range imports {
			wrapper.WriteString(fmt.Sprintf("\t\"%s\"\n", imp))
		}

		// Add common imports that might be needed (if not already included)
		// Be more specific to avoid unused imports
		commonImports := map[string]bool{
			"math":    strings.Contains(code, "math."),
			"strings": strings.Contains(code, "strings."),
			"time":    strings.Contains(code, "time."),
			"io":      strings.Contains(code, "io."),
			"regexp":  strings.Contains(code, "regexp."),
		}

		for imp, needed := range commonImports {
			if needed {
				alreadyImported := false
				for _, userImp := range imports {
					if userImp == imp {
						alreadyImported = true
						break
					}
				}
				if !alreadyImported {
					wrapper.WriteString(fmt.Sprintf("\t\"%s\"\n", imp))
				}
			}
		}

		wrapper.WriteString(")\n\n")

		// Use code without import statements
		code = strings.Join(codeWithoutImports, "\n")

		// Add the user's code as a function
		wrapper.WriteString("func userCode(input map[string]interface{}) (interface{}, error) {\n")
		wrapper.WriteString(code)
		wrapper.WriteString("\n}\n\n")

		// Add main function
		wrapper.WriteString("func main() {\n")

		if hasInput {
			wrapper.WriteString("\tvar input map[string]interface{}\n")
			wrapper.WriteString("\tif err := json.NewDecoder(os.Stdin).Decode(&input); err != nil {\n")
			wrapper.WriteString("\t\tfmt.Fprintf(os.Stderr, \"Failed to decode input: %v\\n\", err)\n")
			wrapper.WriteString("\t\tos.Exit(1)\n")
			wrapper.WriteString("\t}\n\n")
			wrapper.WriteString("\tresult, err := userCode(input)\n")
		} else {
			wrapper.WriteString("\tresult, err := userCode(nil)\n")
		}

		wrapper.WriteString("\tif err != nil {\n")
		wrapper.WriteString("\t\tfmt.Fprintf(os.Stderr, \"Error: %v\\n\", err)\n")
		wrapper.WriteString("\t\tos.Exit(1)\n")
		wrapper.WriteString("\t}\n\n")
		wrapper.WriteString("\tif result != nil {\n")
		wrapper.WriteString("\t\tif output, err := json.Marshal(result); err == nil {\n")
		wrapper.WriteString("\t\t\tfmt.Print(string(output))\n")
		wrapper.WriteString("\t\t} else {\n")
		wrapper.WriteString("\t\t\tfmt.Print(result)\n")
		wrapper.WriteString("\t\t}\n")
		wrapper.WriteString("\t}\n")
		wrapper.WriteString("}\n")

		return wrapper.String(), nil
	}

	return code, nil
}
