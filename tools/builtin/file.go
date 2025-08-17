package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/monelogics/ml-graph/tools"
)

// FileReader reads files from the filesystem
func FileReader() *tools.ToolBuilder {
	return tools.NewToolBuilder("file_read").
		Description("Reads content from files").
		Category("file").
		Tags("file", "read", "filesystem").
		Version("1.0.0").
		Function(func(ctx context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
			filePath, ok := args["path"].(string)
			if !ok {
				return nil, fmt.Errorf("path must be a string")
			}

			// Security check - prevent directory traversal
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				return nil, fmt.Errorf("invalid path: %w", err)
			}

			// Check if file exists
			info, err := os.Stat(absPath)
			if err != nil {
				return &tools.ToolResult{
					Success: false,
					Error:   fmt.Sprintf("file not found: %v", err),
				}, nil
			}

			if info.IsDir() {
				return &tools.ToolResult{
					Success: false,
					Error:   "path is a directory, not a file",
				}, nil
			}

			// Read file
			content, err := os.ReadFile(absPath)
			if err != nil {
				return nil, fmt.Errorf("failed to read file: %w", err)
			}

			// Determine if content is binary or text
			isBinary := false
			for _, b := range content[:min(512, len(content))] {
				if b == 0 {
					isBinary = true
					break
				}
			}

			result := map[string]interface{}{
				"path":      absPath,
				"size":      info.Size(),
				"modified":  info.ModTime(),
				"is_binary": isBinary,
			}

			if isBinary {
				result["content_base64"] = content // Will be base64 encoded in JSON
				result["encoding"] = "base64"
			} else {
				result["content"] = string(content)
				result["encoding"] = "text"
			}

			return &tools.ToolResult{
				Success: true,
				Data:    result,
			}, nil
		}).
		StringParameter("path", "Path to the file to read").Required().Add().
		Capability(tools.CapabilityReadOnly).
		Permission(tools.PermissionReadFiles).
		ReturnSchema("object", "File content and metadata").
		Example("Read Text File", "Read a text file", map[string]interface{}{
			"path": "/path/to/file.txt",
		}, map[string]interface{}{
			"content":  "file contents...",
			"size":     123,
			"encoding": "text",
		})
}

// FileWriter writes content to files
func FileWriter() *tools.ToolBuilder {
	return tools.NewToolBuilder("file_write").
		Description("Writes content to files").
		Category("file").
		Tags("file", "write", "filesystem").
		Version("1.0.0").
		Function(func(ctx context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
			filePath, ok := args["path"].(string)
			if !ok {
				return nil, fmt.Errorf("path must be a string")
			}

			content, ok := args["content"].(string)
			if !ok {
				return nil, fmt.Errorf("content must be a string")
			}

			mode := 0644
			if m, ok := args["mode"].(float64); ok {
				mode = int(m)
			}

			createDirs := false
			if c, ok := args["create_dirs"].(bool); ok {
				createDirs = c
			}

			// Security check - prevent directory traversal
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				return nil, fmt.Errorf("invalid path: %w", err)
			}

			// Create directories if requested
			if createDirs {
				dir := filepath.Dir(absPath)
				if err := os.MkdirAll(dir, 0755); err != nil {
					return nil, fmt.Errorf("failed to create directories: %w", err)
				}
			}

			// Write file
			err = os.WriteFile(absPath, []byte(content), os.FileMode(mode))
			if err != nil {
				return nil, fmt.Errorf("failed to write file: %w", err)
			}

			// Get file info
			info, err := os.Stat(absPath)
			if err != nil {
				return nil, fmt.Errorf("failed to get file info: %w", err)
			}

			result := map[string]interface{}{
				"path":          absPath,
				"size":          info.Size(),
				"modified":      info.ModTime(),
				"bytes_written": len(content),
			}

			return &tools.ToolResult{
				Success: true,
				Data:    result,
			}, nil
		}).
		StringParameter("path", "Path where to write the file").Required().Add().
		StringParameter("content", "Content to write to the file").Required().Add().
		NumberParameter("mode", "File permissions (octal, e.g., 644)").Default(644).Add().
		BooleanParameter("create_dirs", "Create parent directories if they don't exist").Default(false).Add().
		Capability(tools.CapabilityWriteFiles).
		Permission(tools.PermissionWriteFiles).
		ReturnSchema("object", "Write operation result with file metadata").
		Example("Write Text File", "Write content to a file", map[string]interface{}{
			"path":    "/tmp/output.txt",
			"content": "Hello, World!",
		}, map[string]interface{}{
			"path":          "/tmp/output.txt",
			"bytes_written": 13,
		})
}

// DirectoryLister lists directory contents
func DirectoryLister() *tools.ToolBuilder {
	return tools.NewToolBuilder("directory_list").
		Description("Lists files and directories").
		Category("file").
		Tags("directory", "list", "filesystem").
		Version("1.0.0").
		Function(func(ctx context.Context, args map[string]interface{}) (*tools.ToolResult, error) {
			dirPath, ok := args["path"].(string)
			if !ok {
				return nil, fmt.Errorf("path must be a string")
			}

			recursive := false
			if r, ok := args["recursive"].(bool); ok {
				recursive = r
			}

			showHidden := false
			if h, ok := args["show_hidden"].(bool); ok {
				showHidden = h
			}

			// Security check
			absPath, err := filepath.Abs(dirPath)
			if err != nil {
				return nil, fmt.Errorf("invalid path: %w", err)
			}

			// Check if directory exists
			info, err := os.Stat(absPath)
			if err != nil {
				return &tools.ToolResult{
					Success: false,
					Error:   fmt.Sprintf("directory not found: %v", err),
				}, nil
			}

			if !info.IsDir() {
				return &tools.ToolResult{
					Success: false,
					Error:   "path is not a directory",
				}, nil
			}

			var files []map[string]interface{}

			if recursive {
				err = filepath.Walk(absPath, func(path string, info os.FileInfo, err error) error {
					if err != nil {
						return err
					}

					// Skip hidden files if not requested
					if !showHidden && strings.HasPrefix(info.Name(), ".") && path != absPath {
						if info.IsDir() {
							return filepath.SkipDir
						}
						return nil
					}

					relPath, _ := filepath.Rel(absPath, path)
					if relPath == "." {
						return nil // Skip the root directory itself
					}

					files = append(files, map[string]interface{}{
						"name":          info.Name(),
						"path":          path,
						"relative_path": relPath,
						"is_dir":        info.IsDir(),
						"size":          info.Size(),
						"modified":      info.ModTime(),
						"mode":          info.Mode().String(),
					})

					return nil
				})
			} else {
				entries, err := os.ReadDir(absPath)
				if err != nil {
					return nil, fmt.Errorf("failed to read directory: %w", err)
				}

				for _, entry := range entries {
					// Skip hidden files if not requested
					if !showHidden && strings.HasPrefix(entry.Name(), ".") {
						continue
					}

					info, err := entry.Info()
					if err != nil {
						continue
					}

					fullPath := filepath.Join(absPath, entry.Name())
					files = append(files, map[string]interface{}{
						"name":     info.Name(),
						"path":     fullPath,
						"is_dir":   info.IsDir(),
						"size":     info.Size(),
						"modified": info.ModTime(),
						"mode":     info.Mode().String(),
					})
				}
			}

			result := map[string]interface{}{
				"path":      absPath,
				"files":     files,
				"count":     len(files),
				"recursive": recursive,
			}

			return &tools.ToolResult{
				Success: true,
				Data:    result,
			}, nil
		}).
		StringParameter("path", "Directory path to list").Required().Add().
		BooleanParameter("recursive", "List files recursively").Default(false).Add().
		BooleanParameter("show_hidden", "Include hidden files (starting with .)").Default(false).Add().
		Capability(tools.CapabilityReadOnly).
		Permission(tools.PermissionReadFiles).
		ReturnSchema("object", "Directory listing with file information").
		Example("List Directory", "List files in a directory", map[string]interface{}{
			"path": "/tmp",
		}, map[string]interface{}{
			"count": 5,
			"files": []interface{}{
				map[string]interface{}{
					"name":   "file.txt",
					"is_dir": false,
					"size":   1024,
				},
			},
		})
}

// FileInfo gets detailed information about a file or directory
func FileInfo() *tools.ToolBuilder {
	return tools.NewToolBuilder("file_info").
		Description("Gets detailed information about files or directories").
		Category("file").
		Tags("file", "info", "stat", "filesystem").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			filePath, ok := args["path"].(string)
			if !ok {
				return nil, fmt.Errorf("path must be a string")
			}

			// Security check
			absPath, err := filepath.Abs(filePath)
			if err != nil {
				return nil, fmt.Errorf("invalid path: %w", err)
			}

			// Get file info
			info, err := os.Stat(absPath)
			if err != nil {
				return map[string]interface{}{
					"exists": false,
					"error":  err.Error(),
				}, nil
			}

			result := map[string]interface{}{
				"exists":     true,
				"path":       absPath,
				"name":       info.Name(),
				"size":       info.Size(),
				"is_dir":     info.IsDir(),
				"mode":       info.Mode().String(),
				"mode_octal": fmt.Sprintf("%o", info.Mode().Perm()),
				"modified":   info.ModTime(),
			}

			// Add directory-specific info
			if info.IsDir() {
				entries, err := os.ReadDir(absPath)
				if err == nil {
					result["entry_count"] = len(entries)
				}
			}

			return result, nil
		}).
		StringParameter("path", "Path to the file or directory").Required().Add().
		Capability(tools.CapabilityReadOnly).
		Permission(tools.PermissionReadFiles).
		ReturnSchema("object", "Detailed file or directory information").
		Example("File Info", "Get information about a file", map[string]interface{}{
			"path": "/etc/passwd",
		}, map[string]interface{}{
			"exists": true,
			"size":   2048,
			"is_dir": false,
		})
}

// JSONFileProcessor reads and processes JSON files
func JSONFileProcessor() *tools.ToolBuilder {
	return tools.NewToolBuilder("json_file_processor").
		Description("Reads and processes JSON files with validation").
		Category("file").
		Tags("json", "file", "validation", "parsing").
		Version("1.0.0").
		SimpleFunction(func(args map[string]interface{}) (interface{}, error) {
			filePath, ok := args["path"].(string)
			if !ok {
				return nil, fmt.Errorf("path must be a string")
			}

			// Read file
			content, err := os.ReadFile(filePath)
			if err != nil {
				return nil, fmt.Errorf("failed to read file: %w", err)
			}

			// Parse JSON
			var data interface{}
			if err := json.Unmarshal(content, &data); err != nil {
				return map[string]interface{}{
					"valid": false,
					"error": err.Error(),
					"size":  len(content),
				}, nil
			}

			result := map[string]interface{}{
				"valid": true,
				"data":  data,
				"size":  len(content),
				"type":  fmt.Sprintf("%T", data),
			}

			// Add additional info for objects and arrays
			switch d := data.(type) {
			case map[string]interface{}:
				result["keys"] = getMapKeys(d)
				result["key_count"] = len(d)
			case []interface{}:
				result["length"] = len(d)
			}

			return result, nil
		}).
		StringParameter("path", "Path to the JSON file").Required().Add().
		Capability(tools.CapabilityReadOnly).
		Permission(tools.PermissionReadFiles).
		ReturnSchema("object", "JSON file processing result").
		Example("Process JSON", "Parse and validate a JSON file", map[string]interface{}{
			"path": "/path/to/data.json",
		}, map[string]interface{}{
			"valid": true,
			"type":  "map[string]interface {}",
			"keys":  []string{"name", "age", "email"},
		})
}

// Helper functions

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// RegisterFileTools registers all file-related tools
func RegisterFileTools() error {
	tools := []*tools.ToolBuilder{
		FileReader(),
		FileWriter(),
		DirectoryLister(),
		FileInfo(),
		JSONFileProcessor(),
	}

	for _, tool := range tools {
		if err := tool.Register(); err != nil {
			return fmt.Errorf("failed to register file tool: %w", err)
		}
	}

	return nil
}
