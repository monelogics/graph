package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all configuration for ML-Graph
type Config struct {
	// LLM Provider Configuration
	LLM LLMConfig `json:"llm"`

	// Tool Configuration
	Tools ToolsConfig `json:"tools"`

	// Database Configuration
	Database DatabaseConfig `json:"database"`

	// Application Configuration
	App AppConfig `json:"app"`

	// Monitoring Configuration
	Monitoring MonitoringConfig `json:"monitoring"`
}

// LLMConfig holds LLM provider configurations
type LLMConfig struct {
	// Gemini Configuration
	Gemini ProviderConfig `json:"gemini"`

	// OpenAI Configuration
	OpenAI ProviderConfig `json:"openai"`

	// Anthropic Configuration
	Anthropic ProviderConfig `json:"anthropic"`

	// Default provider
	DefaultProvider string `json:"default_provider"`
}

// ProviderConfig holds configuration for a specific LLM provider
type ProviderConfig struct {
	APIKey       string        `json:"api_key"`
	BaseURL      string        `json:"base_url"`
	DefaultModel string        `json:"default_model"`
	Timeout      time.Duration `json:"timeout"`
	MaxRetries   int           `json:"max_retries"`
	Enabled      bool          `json:"enabled"`
}

// ToolsConfig holds tool-related configuration
type ToolsConfig struct {
	HTTP HTTPToolConfig `json:"http"`
	File FileToolConfig `json:"file"`

	// External API Keys
	WeatherAPIKey string `json:"weather_api_key"`
	NewsAPIKey    string `json:"news_api_key"`
	SearchAPIKey  string `json:"search_api_key"`
}

// HTTPToolConfig holds HTTP tool configuration
type HTTPToolConfig struct {
	Timeout    time.Duration `json:"timeout"`
	MaxRetries int           `json:"max_retries"`
	UserAgent  string        `json:"user_agent"`
}

// FileToolConfig holds file system tool configuration
type FileToolConfig struct {
	AllowRead   bool   `json:"allow_read"`
	AllowWrite  bool   `json:"allow_write"`
	BasePath    string `json:"base_path"`
	MaxFileSize string `json:"max_file_size"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	// Redis Configuration
	RedisURL      string `json:"redis_url"`
	RedisPassword string `json:"redis_password"`
	RedisDB       int    `json:"redis_db"`

	// PostgreSQL Configuration
	DatabaseURL        string `json:"database_url"`
	MaxConnections     int    `json:"max_connections"`
	MaxIdleConnections int    `json:"max_idle_connections"`

	// SQLite Configuration
	SQLitePath string `json:"sqlite_path"`
}

// AppConfig holds application-level configuration
type AppConfig struct {
	Port        int    `json:"port"`
	Host        string `json:"host"`
	Environment string `json:"environment"`
	LogLevel    string `json:"log_level"`

	// Graph Execution
	DefaultTimeout      time.Duration `json:"default_timeout"`
	MaxConcurrentNodes  int           `json:"max_concurrent_nodes"`
	EnableCheckpointing bool          `json:"enable_checkpointing"`
	CheckpointInterval  time.Duration `json:"checkpoint_interval"`

	// Security
	EnableAuth   bool   `json:"enable_auth"`
	JWTSecret    string `json:"jwt_secret"`
	APIRateLimit int    `json:"api_rate_limit"`
}

// MonitoringConfig holds monitoring and observability configuration
type MonitoringConfig struct {
	// Metrics
	EnableMetrics bool   `json:"enable_metrics"`
	MetricsPort   int    `json:"metrics_port"`
	MetricsPath   string `json:"metrics_path"`

	// Tracing
	EnableTracing     bool    `json:"enable_tracing"`
	JaegerEndpoint    string  `json:"jaeger_endpoint"`
	TraceSamplingRate float64 `json:"trace_sampling_rate"`

	// Logging
	LogFormat   string `json:"log_format"`
	LogOutput   string `json:"log_output"`
	LogFilePath string `json:"log_file_path"`
}

// LoadEnvFile loads environment variables from .env file
// It searches for .env in the current directory and parent directories up to the project root
func LoadEnvFile() error {
	// Try to find .env file in current directory or parent directories
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	// Search up to 5 parent directories for .env file
	for i := 0; i < 5; i++ {
		envPath := filepath.Join(dir, ".env")
		if _, err := os.Stat(envPath); err == nil {
			// Found .env file, load it
			if err := godotenv.Load(envPath); err != nil {
				return fmt.Errorf("failed to load .env from %s: %w", envPath, err)
			}
			return nil
		}

		// Move to parent directory
		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root directory
			break
		}
		dir = parent
	}

	// No .env file found, but that's okay - we'll use environment variables
	return nil
}

// LoadFromEnv loads configuration from environment variables
func LoadFromEnv() (*Config, error) {
	// Try to load .env file first (ignore errors as it's optional)
	_ = LoadEnvFile()

	config := &Config{
		LLM: LLMConfig{
			Gemini: ProviderConfig{
				APIKey:       getEnv("GEMINI_API_KEY", ""),
				BaseURL:      getEnv("GEMINI_BASE_URL", "https://generativelanguage.googleapis.com"),
				DefaultModel: getEnv("GEMINI_DEFAULT_MODEL", "gemini-pro"),
				Timeout:      getEnvDuration("GEMINI_TIMEOUT", 30*time.Second),
				MaxRetries:   getEnvInt("GEMINI_MAX_RETRIES", 3),
				Enabled:      getEnv("GEMINI_API_KEY", "") != "",
			},
			OpenAI: ProviderConfig{
				APIKey:       getEnv("OPENAI_API_KEY", ""),
				BaseURL:      getEnv("OPENAI_BASE_URL", "https://api.openai.com/v1"),
				DefaultModel: getEnv("OPENAI_DEFAULT_MODEL", "gpt-3.5-turbo"),
				Timeout:      getEnvDuration("OPENAI_TIMEOUT", 30*time.Second),
				MaxRetries:   getEnvInt("OPENAI_MAX_RETRIES", 3),
				Enabled:      getEnv("OPENAI_API_KEY", "") != "",
			},
			Anthropic: ProviderConfig{
				APIKey:       getEnv("ANTHROPIC_API_KEY", ""),
				BaseURL:      getEnv("ANTHROPIC_BASE_URL", "https://api.anthropic.com"),
				DefaultModel: getEnv("ANTHROPIC_DEFAULT_MODEL", "claude-3-sonnet-20240229"),
				Timeout:      getEnvDuration("ANTHROPIC_TIMEOUT", 30*time.Second),
				MaxRetries:   getEnvInt("ANTHROPIC_MAX_RETRIES", 3),
				Enabled:      getEnv("ANTHROPIC_API_KEY", "") != "",
			},
			DefaultProvider: getEnv("DEFAULT_LLM_PROVIDER", "gemini"),
		},
		Tools: ToolsConfig{
			HTTP: HTTPToolConfig{
				Timeout:    getEnvDuration("HTTP_TIMEOUT", 30*time.Second),
				MaxRetries: getEnvInt("HTTP_MAX_RETRIES", 3),
				UserAgent:  getEnv("HTTP_USER_AGENT", "ml-graph/1.0"),
			},
			File: FileToolConfig{
				AllowRead:   getEnvBool("FS_ALLOW_READ", true),
				AllowWrite:  getEnvBool("FS_ALLOW_WRITE", true),
				BasePath:    getEnv("FS_BASE_PATH", "/tmp"),
				MaxFileSize: getEnv("FS_MAX_FILE_SIZE", "10MB"),
			},
			WeatherAPIKey: getEnv("WEATHER_API_KEY", ""),
			NewsAPIKey:    getEnv("NEWS_API_KEY", ""),
			SearchAPIKey:  getEnv("SEARCH_API_KEY", ""),
		},
		Database: DatabaseConfig{
			RedisURL:           getEnv("REDIS_URL", "redis://localhost:6379"),
			RedisPassword:      getEnv("REDIS_PASSWORD", ""),
			RedisDB:            getEnvInt("REDIS_DB", 0),
			DatabaseURL:        getEnv("DATABASE_URL", ""),
			MaxConnections:     getEnvInt("DB_MAX_CONNECTIONS", 10),
			MaxIdleConnections: getEnvInt("DB_MAX_IDLE_CONNECTIONS", 5),
			SQLitePath:         getEnv("SQLITE_PATH", "./mlgraph.db"),
		},
		App: AppConfig{
			Port:                getEnvInt("PORT", 8080),
			Host:                getEnv("HOST", "localhost"),
			Environment:         getEnv("ENVIRONMENT", "development"),
			LogLevel:            getEnv("LOG_LEVEL", "info"),
			DefaultTimeout:      getEnvDuration("GRAPH_DEFAULT_TIMEOUT", 300*time.Second),
			MaxConcurrentNodes:  getEnvInt("GRAPH_MAX_CONCURRENT_NODES", 10),
			EnableCheckpointing: getEnvBool("GRAPH_ENABLE_CHECKPOINTING", true),
			CheckpointInterval:  getEnvDuration("GRAPH_CHECKPOINT_INTERVAL", 10*time.Second),
			EnableAuth:          getEnvBool("ENABLE_AUTH", false),
			JWTSecret:           getEnv("JWT_SECRET", ""),
			APIRateLimit:        getEnvInt("API_RATE_LIMIT", 100),
		},
		Monitoring: MonitoringConfig{
			EnableMetrics:     getEnvBool("ENABLE_METRICS", true),
			MetricsPort:       getEnvInt("METRICS_PORT", 9090),
			MetricsPath:       getEnv("METRICS_PATH", "/metrics"),
			EnableTracing:     getEnvBool("ENABLE_TRACING", true),
			JaegerEndpoint:    getEnv("JAEGER_ENDPOINT", "http://localhost:14268/api/traces"),
			TraceSamplingRate: getEnvFloat64("TRACE_SAMPLING_RATE", 0.1),
			LogFormat:         getEnv("LOG_FORMAT", "json"),
			LogOutput:         getEnv("LOG_OUTPUT", "stdout"),
			LogFilePath:       getEnv("LOG_FILE_PATH", "./logs/mlgraph.log"),
		},
	}

	return config, nil
}

// Helper functions for reading environment variables

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvFloat64(key string, defaultValue float64) float64 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 64); err == nil {
			return floatValue
		}
	}
	return defaultValue
}

func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	// Check if at least one LLM provider is configured
	if !c.LLM.Gemini.Enabled && !c.LLM.OpenAI.Enabled && !c.LLM.Anthropic.Enabled {
		return fmt.Errorf("at least one LLM provider must be configured")
	}

	// Validate default provider
	switch c.LLM.DefaultProvider {
	case "gemini":
		if !c.LLM.Gemini.Enabled {
			return fmt.Errorf("default provider 'gemini' is not enabled")
		}
	case "openai":
		if !c.LLM.OpenAI.Enabled {
			return fmt.Errorf("default provider 'openai' is not enabled")
		}
	case "anthropic":
		if !c.LLM.Anthropic.Enabled {
			return fmt.Errorf("default provider 'anthropic' is not enabled")
		}
	default:
		return fmt.Errorf("invalid default provider: %s", c.LLM.DefaultProvider)
	}

	// Validate port ranges
	if c.App.Port < 1 || c.App.Port > 65535 {
		return fmt.Errorf("invalid port: %d", c.App.Port)
	}

	if c.Monitoring.MetricsPort < 1 || c.Monitoring.MetricsPort > 65535 {
		return fmt.Errorf("invalid metrics port: %d", c.Monitoring.MetricsPort)
	}

	return nil
}

// GetLLMProviderConfig returns the configuration for the specified provider
func (c *Config) GetLLMProviderConfig(provider string) (*ProviderConfig, error) {
	switch provider {
	case "gemini":
		if !c.LLM.Gemini.Enabled {
			return nil, fmt.Errorf("gemini provider is not enabled")
		}
		return &c.LLM.Gemini, nil
	case "openai":
		if !c.LLM.OpenAI.Enabled {
			return nil, fmt.Errorf("openai provider is not enabled")
		}
		return &c.LLM.OpenAI, nil
	case "anthropic":
		if !c.LLM.Anthropic.Enabled {
			return nil, fmt.Errorf("anthropic provider is not enabled")
		}
		return &c.LLM.Anthropic, nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", provider)
	}
}
