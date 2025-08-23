# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

ML-Graph is a Go library for building stateful, multi-agent workflows with Large Language Models (LLMs). It provides a graph-based approach to orchestrating complex AI agent interactions, inspired by LangGraph.

## Development Commands

### Building and Testing
```bash
# Run all tests
go test ./...

# Run tests with race detection
go test -race ./...

# Run tests for a specific package
go test ./llm/...

# Run a single test
go test -run TestNodeExecution ./...

# Check test coverage
go test -cover ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Code Quality
```bash
# Format code
go fmt ./...

# Vet code for common issues
go vet ./...

# Run linter (comprehensive checks)
golangci-lint run

# Run linter with auto-fix
golangci-lint run --fix
```

### Module Management
```bash
# Download dependencies
go mod download

# Tidy dependencies
go mod tidy

# Verify dependencies
go mod verify

# Update dependencies
go get -u ./...
```

### Running Examples
```bash
# Run basic demo
cd examples/demo && go run main.go

# Run Gemini examples (requires GEMINI_API_KEY)
cd examples/gemini-simple && go run main.go
cd examples/gemini-advanced && go run main.go

# Run config example
cd examples/config && go run main.go

# Run code execution example
cd examples/code-execution && go run main.go
```

## Architecture

### Core Components

**Graph (`graph.go`)**: Generic directed graph implementation supporting any comparable key type and any value type for nodes. Manages nodes, edges, and graph traversal.

**Node (`node.go`)**: Interface and implementations for different node types:
- StartNode/EndNode: Entry and exit points
- FunctionNode: Execute custom Go functions
- LLMNode: Interface with language models
- ConditionalNode: Branch based on state conditions
- ParallelNode: Concurrent execution of multiple nodes
- SubgraphNode: Nested graph execution
- CodeNode: Execute code in sandboxed environments (Go, Python, JS)

**State (`state.go`)**: Thread-safe shared state management with:
- Key-value store for workflow data
- Channel system for message passing between nodes
- Snapshot/restore capability for checkpointing
- Schema validation support

**Executor (`executor.go`)**: Orchestrates graph execution with:
- Configurable concurrency limits
- Retry policies with exponential backoff
- Timeout management
- Error handling and recovery
- Execution history tracking

**LLM Package (`llm/`)**: Abstraction layer for LLM providers:
- Provider interface for multiple LLM backends
- Gemini integration with Google AI
- Template system for prompt management
- Mock provider for testing

**Tools Package (`tools/`)**: Function calling and tool integration:
- Registry for available tools
- Built-in tools (file, http, math, text operations)
- Bridge for connecting external tools

**Code Package (`code/`)**: Sandboxed code execution:
- Language-specific executors (Go, Python, JS)
- Process isolation and resource limits
- Security sandboxing with configurable restrictions
- Input/output handling via JSON

**Config Package (`config/`)**: Configuration management:
- Environment-based configuration loading
- Provider-specific settings
- Validation and defaults

## Key Design Patterns

1. **Generic Graph Structure**: Uses Go generics for type-safe graph operations with any comparable key type.

2. **Interface-Based Nodes**: All nodes implement the Node interface, allowing polymorphic behavior and easy extension.

3. **Thread-Safe State**: State uses sync.RWMutex for concurrent access, enabling parallel node execution.

4. **Builder Pattern**: NodeBuilder provides fluent API for complex node construction.

5. **Strategy Pattern**: ExecutorConfig allows pluggable retry policies and error handlers.

## Configuration

The project uses environment variables for configuration. Key settings:

- **GEMINI_API_KEY**: Required for Gemini LLM integration
- **LOG_LEVEL**: Controls logging verbosity (debug, info, warn, error)
- **GRAPH_MAX_CONCURRENT_NODES**: Limits parallel execution (default: 10)
- **GRAPH_DEFAULT_TIMEOUT**: Maximum execution time (default: 300s)

Copy `.env.example` to `.env` and configure for your environment.

## Testing Strategy

- Unit tests for individual components (state, nodes, graph operations)
- Integration tests for executor and workflow scenarios
- Mock LLM provider for testing without API calls
- Race condition testing with `-race` flag
- Benchmark tests for performance-critical paths

## Common Development Tasks

When adding new node types:
1. Implement the Node interface in `node.go` or separate file (e.g., `code_node.go`)
2. Add NodeType constant (e.g., `NodeTypeCode`)
3. Update NodeBuilder's NewNodeBuilder switch statement
4. Add to NodeBuilder's WithName and WithDescription methods
5. Add corresponding tests (e.g., `code_node_test.go`)
6. Create example in `examples/` directory
7. Update documentation

When adding LLM providers:
1. Implement Provider interface in `llm/` directory
2. Add provider-specific configuration in `config/`
3. Create integration tests with mock responses
4. Update documentation with setup instructions

When modifying state management:
1. Maintain thread-safety with proper locking
2. Update StateSchema validation if adding new types
3. Consider impact on snapshots and restoration
4. Test concurrent access patterns