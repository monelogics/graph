package code

import (
	"context"
	"time"
)

// Language represents supported programming languages
type Language string

const (
	LanguageGo         Language = "go"
	LanguagePython     Language = "python"
	LanguageJavaScript Language = "javascript"
)

// ExecutionResult represents the result of code execution
type ExecutionResult struct {
	Output     interface{}   `json:"output"`
	Error      string        `json:"error,omitempty"`
	ExitCode   int           `json:"exit_code"`
	Duration   time.Duration `json:"duration"`
	OutputFile string        `json:"output_file,omitempty"`
}

// ExecutionRequest contains parameters for code execution
type ExecutionRequest struct {
	Language        Language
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

// Executor interface for language-specific code execution
type Executor interface {
	Execute(ctx context.Context, req *ExecutionRequest) (*ExecutionResult, error)
	Language() Language
}
