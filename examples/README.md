# Examples

This directory contains example applications demonstrating various features of ML-Graph. Each example is in its own directory with independent dependencies.

## Running Examples

1. **Set up configuration**: Copy `.env.example` to `.env` and add your API keys:
   ```bash
   cp .env.example .env
   # Edit .env with your API keys
   ```

2. **Run an example**:
   ```bash
   # Navigate to the example directory
   cd examples/demo
   go run main.go
   
   # Or run from project root
   cd demo && go run main.go
   ```

## Available Examples

### `demo/` - Simple Demo
**🎯 Start here!** A beginner-friendly demonstration that works without API keys:
- Shows both mock and real provider usage
- Simple graph with LLM node, tools, and processing
- Multiple example questions
- Clear step-by-step execution flow

**Key features shown:**
- Mock provider for testing without API keys
- Basic tool integration (calculator)
- Sequential graph execution
- State management between nodes

**Run:** `cd demo && go run main.go`

### `config/` - Configuration Example
Demonstrates how to:
- Load configuration from environment variables
- Create LLM nodes with proper configuration
- Handle different environments (development, production, test)
- Use fallback mock providers when no real API keys are configured

**Key features shown:**
- Environment-based configuration
- Provider configuration and validation
- Mock provider fallback
- Graph execution with configured nodes

**Run:** `cd config && go run main.go`

### `gemini-simple/` - Simple Gemini Integration
A comprehensive example using Google's Gemini LLM in a simple graph workflow:
- Real Gemini API integration with proper error handling
- Multi-node graph execution with state management
- Tool integration (calculator for math problems)
- Response processing and formatting
- Multiple example questions demonstrating different capabilities

**Key features shown:**
- Gemini LLM node configuration
- Tool/function calling setup
- Sequential graph execution
- State management between nodes
- Error handling and validation

**Run:** `cd gemini-simple && go run main.go`

### `gemini-advanced/` - Advanced Gemini with Tools
Advanced example showcasing Gemini with comprehensive tool integration:
- Multiple specialized tools (calculator, text processing, statistics, file operations)
- Complex graph workflows with conditional logic
- Parallel execution patterns
- Advanced prompt engineering and system messages
- Tool result processing and aggregation

**Key features shown:**
- Advanced tool creation and registration
- Complex multi-step workflows
- Parallel node execution
- Tool result processing
- Statistics and data analysis capabilities

**Run:** `cd gemini-advanced && go run main.go`

### Basic Usage

#### Quick Start Demo
```bash
# Start with the simple demo (works without API keys)
cd demo && go run main.go

# Or with your API key for real Gemini integration
cd demo && GEMINI_API_KEY=your_key_here go run main.go
```

#### Configuration Example
```bash
# Run with mock provider (no API keys needed)
cd config && ENVIRONMENT=test go run main.go

# Run with real provider (requires API key)
cd config && GEMINI_API_KEY=your_key_here go run main.go
```

#### Gemini Examples
```bash
# Simple Gemini graph example
cd gemini-simple && GEMINI_API_KEY=your_key_here go run main.go

# Advanced Gemini with tools
cd gemini-advanced && GEMINI_API_KEY=your_key_here go run main.go

# Run in development mode with debug logging
cd gemini-simple && GEMINI_API_KEY=your_key_here ENVIRONMENT=development LOG_LEVEL=debug go run main.go
```

#### Getting Your Gemini API Key
1. Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Sign in with your Google account
3. Click "Create API Key" 
4. Copy the generated key to your `.env` file:
   ```bash
   GEMINI_API_KEY=your_actual_key_here
   ```

## Configuration Requirements

### Minimal (Mock Mode)
```bash
ENVIRONMENT=test
```

### With Real LLM Provider
```bash
GEMINI_API_KEY=your_gemini_api_key
DEFAULT_LLM_PROVIDER=gemini
```

### Full Configuration
See the main `.env.example` file for all available configuration options.

## Common Issues

1. **Missing API Key**: The example will fall back to mock mode if no valid API key is found
2. **Invalid Model**: Check that your model name matches what's available for your provider
3. **Network Issues**: Ensure you have internet connectivity for real provider calls

## Next Steps

After running these examples, check out:
- [Configuration Guide](../docs/CONFIGURATION.md) for detailed setup
- [Main README](../README.md) for comprehensive documentation
- The `tests/` directory for more complex usage patterns