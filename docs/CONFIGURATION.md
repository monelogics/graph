# Configuration Guide

This guide explains how to configure ML-Graph for your environment and use case.

## Environment Variables

ML-Graph uses environment variables for configuration. Copy `.env.example` to `.env` and customize the values for your environment:

```bash
cp .env.example .env
```

## Configuration Categories

### 1. LLM Provider Configuration

Configure one or more LLM providers to use with ML-Graph.

#### Gemini (Google AI)

```bash
GEMINI_API_KEY=your_gemini_api_key_here
GEMINI_BASE_URL=https://generativelanguage.googleapis.com
GEMINI_DEFAULT_MODEL=gemini-pro
GEMINI_TIMEOUT=30s
GEMINI_MAX_RETRIES=3
```

To get a Gemini API key:
1. Visit [Google AI Studio](https://makersuite.google.com/app/apikey)
2. Create a new API key
3. Copy the key to your `.env` file

#### OpenAI (Future Support)

```bash
OPENAI_API_KEY=your_openai_api_key_here
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_DEFAULT_MODEL=gpt-3.5-turbo
OPENAI_TIMEOUT=30s
OPENAI_MAX_RETRIES=3
```

#### Anthropic (Future Support)

```bash
ANTHROPIC_API_KEY=your_anthropic_api_key_here
ANTHROPIC_BASE_URL=https://api.anthropic.com
ANTHROPIC_DEFAULT_MODEL=claude-3-sonnet-20240229
ANTHROPIC_TIMEOUT=30s
ANTHROPIC_MAX_RETRIES=3
```

### 2. Tool Configuration

Configure built-in tools and external API integrations.

#### HTTP Tools

```bash
HTTP_TIMEOUT=30s
HTTP_MAX_RETRIES=3
HTTP_USER_AGENT=ml-graph/1.0
```

#### File System Tools

```bash
FS_ALLOW_READ=true
FS_ALLOW_WRITE=true
FS_BASE_PATH=/tmp
FS_MAX_FILE_SIZE=10MB
```

#### External API Keys

```bash
WEATHER_API_KEY=your_weather_api_key_here
NEWS_API_KEY=your_news_api_key_here
SEARCH_API_KEY=your_search_api_key_here
```

### 3. Database Configuration

Configure databases for state persistence and checkpointing.

#### Redis (Distributed State)

```bash
REDIS_URL=redis://localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

#### PostgreSQL (Persistent Checkpoints)

```bash
DATABASE_URL=postgresql://user:password@localhost:5432/mlgraph
DB_MAX_CONNECTIONS=10
DB_MAX_IDLE_CONNECTIONS=5
```

#### SQLite (Local Development)

```bash
SQLITE_PATH=./mlgraph.db
```

### 4. Application Configuration

```bash
PORT=8080
HOST=localhost
ENVIRONMENT=development
LOG_LEVEL=info

# Graph Execution
GRAPH_DEFAULT_TIMEOUT=300s
GRAPH_MAX_CONCURRENT_NODES=10
GRAPH_ENABLE_CHECKPOINTING=true
GRAPH_CHECKPOINT_INTERVAL=10s

# Security
ENABLE_AUTH=false
JWT_SECRET=your_jwt_secret_here
API_RATE_LIMIT=100
```

### 5. Monitoring and Observability

```bash
# Metrics
ENABLE_METRICS=true
METRICS_PORT=9090
METRICS_PATH=/metrics

# Tracing
ENABLE_TRACING=true
JAEGER_ENDPOINT=http://localhost:14268/api/traces
TRACE_SAMPLING_RATE=0.1

# Logging
LOG_FORMAT=json
LOG_OUTPUT=stdout
LOG_FILE_PATH=./logs/mlgraph.log
```

## Using Configuration in Code

### Basic Usage

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/monelogics/ml-graph/config"
)

func main() {
    // Load configuration from environment
    cfg, err := config.LoadFromEnv()
    if err != nil {
        log.Fatal("Failed to load config:", err)
    }
    
    // Validate configuration
    if err := cfg.Validate(); err != nil {
        log.Fatal("Invalid config:", err)
    }
    
    // Use configuration
    fmt.Printf("Server will run on %s:%d\n", cfg.App.Host, cfg.App.Port)
    fmt.Printf("Default LLM provider: %s\n", cfg.LLM.DefaultProvider)
}
```

### LLM Provider Configuration

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "github.com/monelogics/ml-graph/config"
    "github.com/monelogics/ml-graph/llm"
)

func main() {
    cfg, err := config.LoadFromEnv()
    if err != nil {
        log.Fatal(err)
    }
    
    // Get provider configuration
    providerCfg, err := cfg.GetLLMProviderConfig("gemini")
    if err != nil {
        log.Fatal(err)
    }
    
    // Create provider with configuration
    provider, err := llm.NewGeminiProvider(&llm.ProviderConfig{
        APIKey:    providerCfg.APIKey,
        BaseURL:   providerCfg.BaseURL,
        Timeout:   providerCfg.Timeout,
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Use provider...
    fmt.Printf("Provider configured: %s\n", provider.Name())
}
```

## Configuration Validation

The configuration system includes validation to ensure all required settings are present and valid:

```go
cfg, err := config.LoadFromEnv()
if err != nil {
    log.Fatal("Failed to load config:", err)
}

// This will check:
// - At least one LLM provider is configured
// - Default provider is valid and enabled
// - Port numbers are valid
// - Required fields are present
if err := cfg.Validate(); err != nil {
    log.Fatal("Configuration validation failed:", err)
}
```

## Environment-Specific Configuration

### Development

```bash
ENVIRONMENT=development
LOG_LEVEL=debug
ENABLE_METRICS=true
ENABLE_TRACING=true
DEBUG_MODE=true
```

### Production

```bash
ENVIRONMENT=production
LOG_LEVEL=info
LOG_FORMAT=json
ENABLE_AUTH=true
API_RATE_LIMIT=1000
ENABLE_METRICS=true
ENABLE_TRACING=false
```

### Testing

```bash
ENVIRONMENT=test
LOG_LEVEL=warn
ENABLE_MOCK_PROVIDERS=true
MOCK_RESPONSE_DELAY=10ms
TEST_TIMEOUT=10s
```

## Security Best Practices

1. **Never commit `.env` files** - They're included in `.gitignore`
2. **Use strong JWT secrets** - Generate with `openssl rand -base64 32`
3. **Rotate API keys regularly** - Set up key rotation policies
4. **Use least privilege** - Only enable features you need
5. **Monitor access logs** - Enable comprehensive logging in production

## Troubleshooting

### Common Issues

1. **Missing API Key**: Ensure your LLM provider API key is set
2. **Invalid Timeout**: Use Go duration format (e.g., "30s", "5m", "1h")
3. **Port Conflicts**: Check that ports aren't already in use
4. **File Permissions**: Ensure write permissions for log files and SQLite database

### Debug Configuration

Enable debug mode to see loaded configuration:

```bash
DEBUG_MODE=true
LOG_LEVEL=debug
```

This will output the configuration (with sensitive values redacted) at startup.

## Example Configurations

### Minimal Setup (Local Development)

```bash
GEMINI_API_KEY=your_api_key_here
PORT=8080
LOG_LEVEL=debug
```

### Production Setup

```bash
# LLM Configuration
GEMINI_API_KEY=your_production_api_key
GEMINI_TIMEOUT=60s
GEMINI_MAX_RETRIES=5

# Database
DATABASE_URL=postgresql://user:pass@prod-db:5432/mlgraph
REDIS_URL=redis://prod-redis:6379

# Security
ENABLE_AUTH=true
JWT_SECRET=your_strong_jwt_secret_here
API_RATE_LIMIT=1000

# Monitoring
ENABLE_METRICS=true
ENABLE_TRACING=true
JAEGER_ENDPOINT=http://jaeger:14268/api/traces

# Application
PORT=8080
ENVIRONMENT=production
LOG_LEVEL=info
LOG_FORMAT=json
```

### Docker Compose Setup

See the Docker Compose section for a complete containerized setup with all dependencies.