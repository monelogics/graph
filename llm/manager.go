package llm

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// ProviderRegistry manages LLM providers
type ProviderRegistry struct {
	mu        sync.RWMutex
	providers map[string]Provider
	factories map[string]ProviderFactory
}

// ProviderFactory creates a provider from configuration
type ProviderFactory func(*ProviderConfig) (Provider, error)

// NewProviderRegistry creates a new provider registry
func NewProviderRegistry() *ProviderRegistry {
	registry := &ProviderRegistry{
		providers: make(map[string]Provider),
		factories: make(map[string]ProviderFactory),
	}

	// Register built-in providers
	registry.RegisterFactory("gemini", func(config *ProviderConfig) (Provider, error) {
		return NewGeminiProvider(config)
	})

	// Register mock provider for testing
	registry.RegisterFactory("mock", func(config *ProviderConfig) (Provider, error) {
		return NewMockProvider("mock"), nil
	})

	return registry
}

// RegisterFactory registers a provider factory
func (r *ProviderRegistry) RegisterFactory(name string, factory ProviderFactory) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.factories[strings.ToLower(name)] = factory
}

// CreateProvider creates a provider instance
func (r *ProviderRegistry) CreateProvider(name string, config *ProviderConfig) (Provider, error) {
	r.mu.RLock()
	factory, exists := r.factories[strings.ToLower(name)]
	r.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("unknown provider: %s", name)
	}

	return factory(config)
}

// RegisterProvider registers a provider instance
func (r *ProviderRegistry) RegisterProvider(name string, provider Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.providers[strings.ToLower(name)] = provider
}

// GetProvider retrieves a registered provider
func (r *ProviderRegistry) GetProvider(name string) (Provider, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	provider, exists := r.providers[strings.ToLower(name)]
	return provider, exists
}

// ListProviders returns names of all registered providers
func (r *ProviderRegistry) ListProviders() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.providers))
	for name := range r.providers {
		names = append(names, name)
	}
	return names
}

// ListFactories returns names of all registered factories
func (r *ProviderRegistry) ListFactories() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.factories))
	for name := range r.factories {
		names = append(names, name)
	}
	return names
}

// CloseAll closes all registered providers
func (r *ProviderRegistry) CloseAll() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var errors []string
	for name, provider := range r.providers {
		if err := provider.Close(); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", name, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("errors closing providers: %s", strings.Join(errors, "; "))
	}

	return nil
}

// Global registry instance
var defaultRegistry = NewProviderRegistry()

// Package-level convenience functions

// RegisterFactory registers a provider factory in the default registry
func RegisterFactory(name string, factory ProviderFactory) {
	defaultRegistry.RegisterFactory(name, factory)
}

// CreateProvider creates a provider using the default registry
func CreateProvider(name string, config *ProviderConfig) (Provider, error) {
	return defaultRegistry.CreateProvider(name, config)
}

// RegisterProvider registers a provider in the default registry
func RegisterProvider(name string, provider Provider) {
	defaultRegistry.RegisterProvider(name, provider)
}

// GetProvider retrieves a provider from the default registry
func GetProvider(name string) (Provider, bool) {
	return defaultRegistry.GetProvider(name)
}

// ListProviders returns all provider names from the default registry
func ListProviders() []string {
	return defaultRegistry.ListProviders()
}

// ListFactories returns all factory names from the default registry
func ListFactories() []string {
	return defaultRegistry.ListFactories()
}

// CloseAll closes all providers in the default registry
func CloseAll() error {
	return defaultRegistry.CloseAll()
}

// LLMManager provides a high-level interface for managing LLM interactions
type LLMManager struct {
	registry *ProviderRegistry
	configs  map[string]*ProviderConfig
	mu       sync.RWMutex
}

// NewLLMManager creates a new LLM manager
func NewLLMManager() *LLMManager {
	return &LLMManager{
		registry: NewProviderRegistry(),
		configs:  make(map[string]*ProviderConfig),
	}
}

// AddProvider adds a provider configuration
func (m *LLMManager) AddProvider(name, providerType string, config *ProviderConfig) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Store config
	m.configs[name] = config

	// Create and register provider
	provider, err := m.registry.CreateProvider(providerType, config)
	if err != nil {
		return fmt.Errorf("failed to create provider %s: %w", name, err)
	}

	m.registry.RegisterProvider(name, provider)
	return nil
}

// GenerateContent generates content using the specified provider
func (m *LLMManager) GenerateContent(ctx context.Context, providerName string, req *GenerateRequest) (*GenerateResponse, error) {
	provider, exists := m.registry.GetProvider(providerName)
	if !exists {
		return nil, fmt.Errorf("provider %s not found", providerName)
	}

	return provider.GenerateContent(ctx, req)
}

// GenerateContentStream generates streaming content using the specified provider
func (m *LLMManager) GenerateContentStream(ctx context.Context, providerName string, req *GenerateRequest) (<-chan *StreamChunk, error) {
	provider, exists := m.registry.GetProvider(providerName)
	if !exists {
		return nil, fmt.Errorf("provider %s not found", providerName)
	}

	return provider.GenerateContentStream(ctx, req)
}

// ListModels returns available models for the specified provider
func (m *LLMManager) ListModels(ctx context.Context, providerName string) ([]ModelInfo, error) {
	provider, exists := m.registry.GetProvider(providerName)
	if !exists {
		return nil, fmt.Errorf("provider %s not found", providerName)
	}

	return provider.ListModels(ctx)
}

// GetProviderNames returns names of all configured providers
func (m *LLMManager) GetProviderNames() []string {
	return m.registry.ListProviders()
}

// Close closes all providers
func (m *LLMManager) Close() error {
	return m.registry.CloseAll()
}

// Global manager instance
var defaultManager = NewLLMManager()

// Package-level convenience functions for the default manager

// AddProviderGlobal adds a provider to the default manager
func AddProviderGlobal(name, providerType string, config *ProviderConfig) error {
	return defaultManager.AddProvider(name, providerType, config)
}

// GenerateContentGlobal generates content using the default manager
func GenerateContentGlobal(ctx context.Context, providerName string, req *GenerateRequest) (*GenerateResponse, error) {
	return defaultManager.GenerateContent(ctx, providerName, req)
}

// GenerateContentStreamGlobal generates streaming content using the default manager
func GenerateContentStreamGlobal(ctx context.Context, providerName string, req *GenerateRequest) (<-chan *StreamChunk, error) {
	return defaultManager.GenerateContentStream(ctx, providerName, req)
}

// ListModelsGlobal returns available models for the specified provider using the default manager
func ListModelsGlobal(ctx context.Context, providerName string) ([]ModelInfo, error) {
	return defaultManager.ListModels(ctx, providerName)
}

// GetProviderNamesGlobal returns names of all configured providers in the default manager
func GetProviderNamesGlobal() []string {
	return defaultManager.GetProviderNames()
}

// CloseGlobal closes all providers in the default manager
func CloseGlobal() error {
	return defaultManager.Close()
}
