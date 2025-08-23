package code

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// ExecutorOptions contains common options for code execution
type ExecutorOptions struct {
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

// BaseExecutor provides common functionality for all language executors
type BaseExecutor struct {
	language string
	tempDir  string
}

// NewBaseExecutor creates a new base executor
func NewBaseExecutor(language string) *BaseExecutor {
	return &BaseExecutor{
		language: language,
	}
}

// CreateWorkDir creates a temporary working directory
func (e *BaseExecutor) CreateWorkDir(preserveWorkDir bool) (string, error) {
	if e.tempDir != "" {
		return e.tempDir, nil
	}

	dir, err := os.MkdirTemp("", fmt.Sprintf("mlgraph-code-%s-*", e.language))
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	if !preserveWorkDir {
		e.tempDir = dir
	}

	return dir, nil
}

// CleanupWorkDir removes the temporary working directory
func (e *BaseExecutor) CleanupWorkDir() error {
	if e.tempDir == "" {
		return nil
	}

	err := os.RemoveAll(e.tempDir)
	e.tempDir = ""
	return err
}

// RunCommand executes a command with the given options
func (e *BaseExecutor) RunCommand(ctx context.Context, name string, args []string, options *ExecutorOptions, stdin io.Reader) ([]byte, []byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)

	// Set working directory
	if options.WorkDir != "" {
		cmd.Dir = options.WorkDir
	}

	// Set environment variables
	if len(options.Environment) > 0 {
		env := os.Environ()
		for k, v := range options.Environment {
			env = append(env, fmt.Sprintf("%s=%s", k, v))
		}
		cmd.Env = env
	}

	// Set up stdin
	if stdin != nil {
		cmd.Stdin = stdin
	}

	// Set up stdout and stderr buffers with size limits
	var stdout, stderr bytes.Buffer

	// Create limited writers if max output size is set
	if options.MaxOutputSize > 0 {
		cmd.Stdout = &LimitedWriter{
			Writer: &stdout,
			Limit:  options.MaxOutputSize,
		}
		cmd.Stderr = &LimitedWriter{
			Writer: &stderr,
			Limit:  options.MaxOutputSize,
		}
	} else {
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
	}

	// Start the command
	if err := cmd.Start(); err != nil {
		return nil, nil, fmt.Errorf("failed to start command: %w", err)
	}

	// Wait for command to complete
	err := cmd.Wait()

	return stdout.Bytes(), stderr.Bytes(), err
}

// LimitedWriter limits the amount of data written
type LimitedWriter struct {
	Writer  io.Writer
	Limit   int64
	written int64
}

// Write implements io.Writer with size limit
func (w *LimitedWriter) Write(p []byte) (n int, err error) {
	remaining := w.Limit - w.written
	if remaining <= 0 {
		return 0, fmt.Errorf("output size limit exceeded")
	}

	if int64(len(p)) > remaining {
		p = p[:remaining]
	}

	n, err = w.Writer.Write(p)
	w.written += int64(n)
	return n, err
}

// ApplySandboxing applies sandboxing restrictions to a command
func ApplySandboxing(cmd *exec.Cmd, options *ExecutorOptions) error {
	// This is a placeholder for OS-specific sandboxing
	// In a real implementation, this would use OS-specific features like:
	// - Linux: seccomp, namespaces, cgroups
	// - macOS: sandbox-exec
	// - Windows: job objects, restricted tokens

	// For now, we'll just apply basic restrictions through environment
	if !options.EnableNetwork {
		// Set environment variables that some programs respect
		cmd.Env = append(cmd.Env, "NO_NETWORK=1")
	}

	return nil
}

// CreateSandboxedCommand creates a command with sandboxing applied
func CreateSandboxedCommand(ctx context.Context, name string, args []string, options *ExecutorOptions) (*exec.Cmd, error) {
	cmd := exec.CommandContext(ctx, name, args...)

	// Apply sandboxing
	if err := ApplySandboxing(cmd, options); err != nil {
		return nil, fmt.Errorf("failed to apply sandboxing: %w", err)
	}

	return cmd, nil
}

// CopyFile copies a file from src to dst
func CopyFile(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	destFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destFile.Close()

	_, err = io.Copy(destFile, sourceFile)
	return err
}

// WriteCodeToFile writes code to a file in the working directory
func WriteCodeToFile(workDir, filename, code string) (string, error) {
	filepath := filepath.Join(workDir, filename)
	if err := os.WriteFile(filepath, []byte(code), 0644); err != nil {
		return "", fmt.Errorf("failed to write code to file: %w", err)
	}
	return filepath, nil
}

// ReadOutputFile reads the output from a file
func ReadOutputFile(filepath string, maxSize int64) ([]byte, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Check file size
	stat, err := file.Stat()
	if err != nil {
		return nil, err
	}

	if stat.Size() > maxSize {
		// Read only up to maxSize
		data := make([]byte, maxSize)
		n, err := file.Read(data)
		if err != nil && err != io.EOF {
			return nil, err
		}
		return data[:n], nil
	}

	return io.ReadAll(file)
}
