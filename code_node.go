package mlgraph

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/monelogics/ml-graph/code"
	"github.com/monelogics/ml-graph/code/languages"
)

// CodeLanguage represents supported programming languages
type CodeLanguage string

const (
	LanguageGo         CodeLanguage = "go"
	LanguagePython     CodeLanguage = "python"
	LanguageJavaScript CodeLanguage = "javascript"
)

// CodeExecutionResult represents the result of code execution
type CodeExecutionResult struct {
	Output     interface{}   `json:"output"`
	Error      string        `json:"error,omitempty"`
	ExitCode   int           `json:"exit_code"`
	Duration   time.Duration `json:"duration"`
	OutputFile string        `json:"output_file,omitempty"`
}

// CodeNode represents a node that executes code in a sandboxed environment
type CodeNode struct {
	BaseNode
	// Language specifies the programming language
	Language CodeLanguage
	// Code is the source code to execute
	Code string
	// CodeFromKey reads code from state key instead of Code field
	CodeFromKey string
	// InputKey is the state key containing input data (passed as JSON to stdin)
	InputKey string
	// OutputKey is where to store the execution result
	OutputKey string
	// ErrorKey is where to store error details (optional)
	ErrorKey string
	// Timeout for code execution
	Timeout time.Duration
	// MaxOutputSize limits the output size in bytes
	MaxOutputSize int64
	// EnableNetwork allows network access (default: false)
	EnableNetwork bool
	// WorkDir is the working directory for code execution
	WorkDir string
	// MemoryLimit in bytes (0 = no limit)
	MemoryLimit int64
	// CPULimit in seconds (0 = no limit)
	CPULimit int
	// MaxProcesses limits the number of processes
	MaxProcesses int
	// EnableFileWrite allows writing to files in work directory
	EnableFileWrite bool
	// PreserveWorkDir keeps the work directory after execution
	PreserveWorkDir bool
	// Environment variables to pass to the code
	Environment map[string]string
	// executor handles the actual code execution
	executor CodeExecutor
}

// NewCodeNode creates a new code execution node
func NewCodeNode(id string, language string) *CodeNode {
	lang := CodeLanguage(language)
	if lang == "" {
		lang = LanguageGo
	}

	return &CodeNode{
		BaseNode: BaseNode{
			ID:       id,
			Type:     NodeTypeCode,
			Name:     "Code",
			Metadata: make(map[string]any),
		},
		Language:      lang,
		Timeout:       30 * time.Second,
		MaxOutputSize: 10 * 1024 * 1024,  // 10MB default
		MemoryLimit:   256 * 1024 * 1024, // 256MB default
		CPULimit:      30,                // 30 seconds default
		MaxProcesses:  10,
		Environment:   make(map[string]string),
	}
}

// Execute runs the code node
func (n *CodeNode) Execute(ctx context.Context, state *State) error {
	// Get code from state if CodeFromKey is set
	code := n.Code
	if n.CodeFromKey != "" {
		if codeFromState, exists := state.Get(n.CodeFromKey); exists {
			if codeStr, ok := codeFromState.(string); ok {
				code = codeStr
			} else {
				return fmt.Errorf("code from key %s is not a string", n.CodeFromKey)
			}
		} else {
			return fmt.Errorf("code key %s not found in state", n.CodeFromKey)
		}
	}

	if code == "" {
		return fmt.Errorf("no code provided for execution")
	}

	// Get input from state
	var input interface{}
	if n.InputKey != "" {
		if inputData, exists := state.Get(n.InputKey); exists {
			input = inputData
		}
	}

	// Initialize executor if not set
	if n.executor == nil {
		executor, err := NewCodeExecutor(n.Language)
		if err != nil {
			return fmt.Errorf("failed to create executor: %w", err)
		}
		n.executor = executor
	}

	// Create execution request
	req := &CodeExecutionRequest{
		Language:        n.Language,
		Code:            code,
		Input:           input,
		Timeout:         n.Timeout,
		MaxOutputSize:   n.MaxOutputSize,
		EnableNetwork:   n.EnableNetwork,
		WorkDir:         n.WorkDir,
		MemoryLimit:     n.MemoryLimit,
		CPULimit:        n.CPULimit,
		MaxProcesses:    n.MaxProcesses,
		EnableFileWrite: n.EnableFileWrite,
		PreserveWorkDir: n.PreserveWorkDir,
		Environment:     n.Environment,
	}

	// Execute code with timeout context
	execCtx := ctx
	if n.Timeout > 0 {
		var cancel context.CancelFunc
		execCtx, cancel = context.WithTimeout(ctx, n.Timeout)
		defer cancel()
	}

	// Execute the code
	result, err := n.executor.Execute(execCtx, req)
	if err != nil {
		if n.ErrorKey != "" {
			state.Set(n.ErrorKey, err.Error())
		}
		return fmt.Errorf("code execution failed: %w", err)
	}

	// Store result in state
	if n.OutputKey != "" {
		state.Set(n.OutputKey, result)
	}

	// Store error details if there was an error
	if result.Error != "" && n.ErrorKey != "" {
		state.Set(n.ErrorKey, result.Error)
	}

	// Store output file path if large output was written to file
	if result.OutputFile != "" {
		state.Set(n.OutputKey+"_file", result.OutputFile)
	}

	return nil
}

// Validate checks if the code node is properly configured
func (n *CodeNode) Validate() error {
	if n.ID == "" {
		return fmt.Errorf("code node must have an ID")
	}

	if n.Language == "" {
		return fmt.Errorf("code node %s must specify a language", n.ID)
	}

	// Validate language is supported
	switch n.Language {
	case LanguageGo, LanguagePython, LanguageJavaScript:
		// Supported
	default:
		return fmt.Errorf("unsupported language: %s", n.Language)
	}

	if n.Code == "" && n.CodeFromKey == "" {
		return fmt.Errorf("code node %s must have either Code or CodeFromKey", n.ID)
	}

	if n.OutputKey == "" {
		return fmt.Errorf("code node %s must have an output key", n.ID)
	}

	if n.Timeout < 0 {
		return fmt.Errorf("code node %s timeout must be positive", n.ID)
	}

	if n.MaxOutputSize < 0 {
		return fmt.Errorf("code node %s max output size must be positive", n.ID)
	}

	if n.MemoryLimit < 0 {
		return fmt.Errorf("code node %s memory limit must be positive", n.ID)
	}

	if n.CPULimit < 0 {
		return fmt.Errorf("code node %s CPU limit must be positive", n.ID)
	}

	if n.MaxProcesses < 0 {
		return fmt.Errorf("code node %s max processes must be positive", n.ID)
	}

	return nil
}

// SetCode sets the code to execute
func (n *CodeNode) SetCode(code string) *CodeNode {
	n.Code = code
	return n
}

// SetCodeFromKey sets the state key to read code from
func (n *CodeNode) SetCodeFromKey(key string) *CodeNode {
	n.CodeFromKey = key
	return n
}

// SetLanguage sets the programming language
func (n *CodeNode) SetLanguage(lang CodeLanguage) *CodeNode {
	n.Language = lang
	return n
}

// SetTimeout sets the execution timeout
func (n *CodeNode) SetTimeout(timeout time.Duration) *CodeNode {
	n.Timeout = timeout
	return n
}

// SetMaxOutputSize sets the maximum output size
func (n *CodeNode) SetMaxOutputSize(size int64) *CodeNode {
	n.MaxOutputSize = size
	return n
}

// SetMemoryLimit sets the memory limit in bytes
func (n *CodeNode) SetMemoryLimit(limit int64) *CodeNode {
	n.MemoryLimit = limit
	return n
}

// SetCPULimit sets the CPU time limit in seconds
func (n *CodeNode) SetCPULimit(limit int) *CodeNode {
	n.CPULimit = limit
	return n
}

// EnableNetworkAccess allows network access during code execution
func (n *CodeNode) EnableNetworkAccess() *CodeNode {
	n.EnableNetwork = true
	return n
}

// EnableFileAccess allows writing files in the work directory
func (n *CodeNode) EnableFileAccess() *CodeNode {
	n.EnableFileWrite = true
	return n
}

// SetEnvironment sets environment variables for code execution
func (n *CodeNode) SetEnvironment(env map[string]string) *CodeNode {
	n.Environment = env
	return n
}

// AddEnvironmentVariable adds a single environment variable
func (n *CodeNode) AddEnvironmentVariable(key, value string) *CodeNode {
	if n.Environment == nil {
		n.Environment = make(map[string]string)
	}
	n.Environment[key] = value
	return n
}

// CodeExecutor interface for language-specific code execution
type CodeExecutor interface {
	Execute(ctx context.Context, req *CodeExecutionRequest) (*CodeExecutionResult, error)
	Language() CodeLanguage
}

// codeExecutorAdapter adapts code.Executor to CodeExecutor
type codeExecutorAdapter struct {
	executor code.Executor
}

func (a *codeExecutorAdapter) Execute(ctx context.Context, req *CodeExecutionRequest) (*CodeExecutionResult, error) {
	// Convert to code.ExecutionRequest
	codeReq := &code.ExecutionRequest{
		Language:        code.Language(req.Language),
		Code:            req.Code,
		Input:           req.Input,
		Timeout:         req.Timeout,
		MaxOutputSize:   req.MaxOutputSize,
		EnableNetwork:   req.EnableNetwork,
		WorkDir:         req.WorkDir,
		MemoryLimit:     req.MemoryLimit,
		CPULimit:        req.CPULimit,
		MaxProcesses:    req.MaxProcesses,
		EnableFileWrite: req.EnableFileWrite,
		PreserveWorkDir: req.PreserveWorkDir,
		Environment:     req.Environment,
	}

	// Execute
	codeRes, err := a.executor.Execute(ctx, codeReq)
	if err != nil {
		return nil, err
	}

	// Convert back to CodeExecutionResult
	return &CodeExecutionResult{
		Output:     codeRes.Output,
		Error:      codeRes.Error,
		ExitCode:   codeRes.ExitCode,
		Duration:   codeRes.Duration,
		OutputFile: codeRes.OutputFile,
	}, nil
}

func (a *codeExecutorAdapter) Language() CodeLanguage {
	return CodeLanguage(a.executor.Language())
}

// CodeExecutionRequest contains parameters for code execution
type CodeExecutionRequest struct {
	Language        CodeLanguage
	Code            string
	Input           interface{}
	Timeout         time.Duration
	MaxOutputSize   int64
	EnableNetwork   bool
	WorkDir         string
	MemoryLimit     int64
	CPULimit        int
	MaxProcesses    int
	EnableFileWrite bool
	PreserveWorkDir bool
	Environment     map[string]string
}

// NewCodeExecutor creates an executor for the specified language
func NewCodeExecutor(language CodeLanguage) (CodeExecutor, error) {
	switch language {
	case LanguageGo:
		return &codeExecutorAdapter{executor: languages.NewGoExecutor()}, nil
	case LanguagePython:
		return nil, fmt.Errorf("Python executor not yet implemented")
	case LanguageJavaScript:
		return nil, fmt.Errorf("JavaScript executor not yet implemented")
	default:
		return nil, fmt.Errorf("unsupported language: %s", language)
	}
}

// Helper function to write input to a file or stdin
func writeInput(input interface{}, writer io.Writer) error {
	if input == nil {
		return nil
	}

	// Marshal input to JSON
	data, err := json.Marshal(input)
	if err != nil {
		return fmt.Errorf("failed to marshal input: %w", err)
	}

	_, err = writer.Write(data)
	return err
}

// Helper function to handle large outputs
func handleLargeOutput(output []byte, maxSize int64, workDir string) (*CodeExecutionResult, error) {
	result := &CodeExecutionResult{}

	if int64(len(output)) <= maxSize {
		// Output is within size limit, parse as JSON if possible
		var jsonOutput interface{}
		if err := json.Unmarshal(output, &jsonOutput); err == nil {
			result.Output = jsonOutput
		} else {
			// Not JSON, store as string
			result.Output = string(output)
		}
	} else {
		// Output exceeds size limit, write to file
		outputFile := filepath.Join(workDir, fmt.Sprintf("output_%d.txt", time.Now().Unix()))
		if err := os.WriteFile(outputFile, output, 0644); err != nil {
			return nil, fmt.Errorf("failed to write large output to file: %w", err)
		}

		result.OutputFile = outputFile
		result.Output = fmt.Sprintf("Output too large (%d bytes), written to %s", len(output), outputFile)
	}

	return result, nil
}
