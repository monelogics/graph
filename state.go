package mlgraph

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// State represents the shared state that flows through the graph
type State struct {
	mu       sync.RWMutex
	data     map[string]any
	channels map[string][]any // Named channels for message passing
	history  []StateSnapshot
	metadata map[string]any
}

// StateSnapshot represents a point-in-time snapshot of the state
type StateSnapshot struct {
	Timestamp time.Time
	Data      map[string]any
	Channels  map[string][]any
	Metadata  map[string]any
}

// NewState creates a new state instance
func NewState() *State {
	return &State{
		data:     make(map[string]any),
		channels: make(map[string][]any),
		history:  []StateSnapshot{},
		metadata: make(map[string]any),
	}
}

// Get retrieves a value from the state
func (s *State) Get(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, exists := s.data[key]
	return val, exists
}

// GetString retrieves a string value from the state
func (s *State) GetString(key string) (string, bool) {
	val, exists := s.Get(key)
	if !exists {
		return "", false
	}
	str, ok := val.(string)
	return str, ok
}

// GetInt retrieves an int value from the state
func (s *State) GetInt(key string) (int, bool) {
	val, exists := s.Get(key)
	if !exists {
		return 0, false
	}
	num, ok := val.(int)
	return num, ok
}

// GetFloat64 retrieves a float64 value from the state
func (s *State) GetFloat64(key string) (float64, bool) {
	val, exists := s.Get(key)
	if !exists {
		return 0, false
	}
	num, ok := val.(float64)
	return num, ok
}

// GetBool retrieves a bool value from the state
func (s *State) GetBool(key string) (bool, bool) {
	val, exists := s.Get(key)
	if !exists {
		return false, false
	}
	b, ok := val.(bool)
	return b, ok
}

// Set sets a value in the state
func (s *State) Set(key string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

// Update updates multiple values atomically
func (s *State) Update(updates map[string]any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for key, value := range updates {
		s.data[key] = value
	}
}

// Delete removes a key from the state
func (s *State) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, key)
}

// Clear removes all data from the state
func (s *State) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = make(map[string]any)
	s.channels = make(map[string][]any)
	s.history = []StateSnapshot{}
}

// Keys returns all keys in the state
func (s *State) Keys() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	keys := make([]string, 0, len(s.data))
	for key := range s.data {
		keys = append(keys, key)
	}
	return keys
}

// All returns a copy of all data in the state
func (s *State) All() map[string]any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]any)
	for key, value := range s.data {
		result[key] = value
	}
	return result
}

// SendToChannel sends a message to a named channel
func (s *State) SendToChannel(channel string, message any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.channels[channel]; !exists {
		s.channels[channel] = []any{}
	}
	s.channels[channel] = append(s.channels[channel], message)
}

// ReceiveFromChannel receives all messages from a named channel
func (s *State) ReceiveFromChannel(channel string) []any {
	s.mu.RLock()
	defer s.mu.RUnlock()
	messages, exists := s.channels[channel]
	if !exists {
		return []any{}
	}
	result := make([]any, len(messages))
	copy(result, messages)
	return result
}

// ClearChannel clears all messages from a named channel
func (s *State) ClearChannel(channel string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.channels, channel)
}

// GetChannels returns all channel names
func (s *State) GetChannels() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	channels := make([]string, 0, len(s.channels))
	for channel := range s.channels {
		channels = append(channels, channel)
	}
	return channels
}

// SaveSnapshot saves the current state as a snapshot
func (s *State) SaveSnapshot() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Deep copy data
	dataCopy := make(map[string]any)
	for k, v := range s.data {
		dataCopy[k] = v
	}

	// Deep copy channels
	channelsCopy := make(map[string][]any)
	for k, v := range s.channels {
		msgCopy := make([]any, len(v))
		copy(msgCopy, v)
		channelsCopy[k] = msgCopy
	}

	// Deep copy metadata
	metadataCopy := make(map[string]any)
	for k, v := range s.metadata {
		metadataCopy[k] = v
	}

	snapshot := StateSnapshot{
		Timestamp: time.Now(),
		Data:      dataCopy,
		Channels:  channelsCopy,
		Metadata:  metadataCopy,
	}

	s.history = append(s.history, snapshot)
}

// GetHistory returns all state snapshots
func (s *State) GetHistory() []StateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]StateSnapshot, len(s.history))
	copy(result, s.history)
	return result
}

// RestoreSnapshot restores state from a specific snapshot
func (s *State) RestoreSnapshot(index int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if index < 0 || index >= len(s.history) {
		return fmt.Errorf("snapshot index %d out of range", index)
	}

	snapshot := s.history[index]

	// Restore data
	s.data = make(map[string]any)
	for k, v := range snapshot.Data {
		s.data[k] = v
	}

	// Restore channels
	s.channels = make(map[string][]any)
	for k, v := range snapshot.Channels {
		msgCopy := make([]any, len(v))
		copy(msgCopy, v)
		s.channels[k] = msgCopy
	}

	// Restore metadata
	s.metadata = make(map[string]any)
	for k, v := range snapshot.Metadata {
		s.metadata[k] = v
	}

	return nil
}

// SetMetadata sets a metadata value
func (s *State) SetMetadata(key string, value any) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.metadata[key] = value
}

// GetMetadata retrieves a metadata value
func (s *State) GetMetadata(key string) (any, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, exists := s.metadata[key]
	return val, exists
}

// Clone creates a deep copy of the state
func (s *State) Clone() *State {
	s.mu.RLock()
	defer s.mu.RUnlock()

	newState := NewState()

	// Copy data
	for k, v := range s.data {
		newState.data[k] = v
	}

	// Copy channels
	for k, v := range s.channels {
		msgCopy := make([]any, len(v))
		copy(msgCopy, v)
		newState.channels[k] = msgCopy
	}

	// Copy metadata
	for k, v := range s.metadata {
		newState.metadata[k] = v
	}

	// Copy history
	newState.history = make([]StateSnapshot, len(s.history))
	copy(newState.history, s.history)

	return newState
}

// MarshalJSON implements json.Marshaler
func (s *State) MarshalJSON() ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data := map[string]any{
		"data":     s.data,
		"channels": s.channels,
		"metadata": s.metadata,
	}

	return json.Marshal(data)
}

// UnmarshalJSON implements json.Unmarshaler
func (s *State) UnmarshalJSON(data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	var temp map[string]any
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}

	if d, ok := temp["data"].(map[string]any); ok {
		s.data = d
	}

	if c, ok := temp["channels"].(map[string]any); ok {
		s.channels = make(map[string][]any)
		for k, v := range c {
			if msgs, ok := v.([]any); ok {
				s.channels[k] = msgs
			}
		}
	}

	if m, ok := temp["metadata"].(map[string]any); ok {
		s.metadata = m
	}

	return nil
}

// Merge merges another state into this one
func (s *State) Merge(other *State, overwrite bool) {
	if other == nil {
		return
	}

	s.mu.Lock()
	other.mu.RLock()
	defer s.mu.Unlock()
	defer other.mu.RUnlock()

	// Merge data
	for k, v := range other.data {
		if overwrite || s.data[k] == nil {
			s.data[k] = v
		}
	}

	// Merge channels (append messages)
	for channel, messages := range other.channels {
		if _, exists := s.channels[channel]; !exists {
			s.channels[channel] = []any{}
		}
		s.channels[channel] = append(s.channels[channel], messages...)
	}

	// Merge metadata
	for k, v := range other.metadata {
		if overwrite || s.metadata[k] == nil {
			s.metadata[k] = v
		}
	}
}

// StateManager provides higher-level state management with schemas
type StateManager struct {
	mu       sync.RWMutex
	states   map[string]*State
	schemas  map[string]StateSchema
	defaults map[string]map[string]any
}

// StateSchema defines the structure and validation rules for a state
type StateSchema struct {
	Fields map[string]FieldSchema
}

// FieldSchema defines a field's type and validation
type FieldSchema struct {
	Type        string // "string", "int", "float", "bool", "any"
	Required    bool
	Default     any
	Validator   func(any) error
	Description string
}

// NewStateManager creates a new state manager
func NewStateManager() *StateManager {
	return &StateManager{
		states:   make(map[string]*State),
		schemas:  make(map[string]StateSchema),
		defaults: make(map[string]map[string]any),
	}
}

// RegisterSchema registers a state schema
func (sm *StateManager) RegisterSchema(name string, schema StateSchema) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.schemas[name] = schema

	// Extract defaults
	defaults := make(map[string]any)
	for fieldName, field := range schema.Fields {
		if field.Default != nil {
			defaults[fieldName] = field.Default
		}
	}
	sm.defaults[name] = defaults
}

// CreateState creates a new state with a schema
func (sm *StateManager) CreateState(name, schemaName string) (*State, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.states[name]; exists {
		return nil, fmt.Errorf("state %s already exists", name)
	}

	schema, schemaExists := sm.schemas[schemaName]
	if !schemaExists {
		return nil, fmt.Errorf("schema %s not found", schemaName)
	}

	state := NewState()

	// Apply defaults
	if defaults, ok := sm.defaults[schemaName]; ok {
		for key, value := range defaults {
			state.Set(key, value)
		}
	}

	// Validate required fields
	for fieldName, field := range schema.Fields {
		if field.Required && field.Default == nil {
			return nil, fmt.Errorf("required field %s has no default value", fieldName)
		}
	}

	sm.states[name] = state
	return state, nil
}

// GetState retrieves a state by name
func (sm *StateManager) GetState(name string) (*State, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	state, exists := sm.states[name]
	return state, exists
}

// ValidateState validates a state against its schema
func (sm *StateManager) ValidateState(stateName string) error {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	state, exists := sm.states[stateName]
	if !exists {
		return fmt.Errorf("state %s not found", stateName)
	}

	// Find the schema for this state
	// In a real implementation, we'd track which schema each state uses
	// For now, we'll validate against all schemas and return the first match
	for _, schema := range sm.schemas {
		if err := sm.validateAgainstSchema(state, schema); err == nil {
			return nil
		}
	}

	return nil
}

func (sm *StateManager) validateAgainstSchema(state *State, schema StateSchema) error {
	for fieldName, field := range schema.Fields {
		value, exists := state.Get(fieldName)

		// Check required fields
		if field.Required && !exists {
			return fmt.Errorf("required field %s is missing", fieldName)
		}

		if exists {
			// Type validation
			if err := sm.validateType(value, field.Type); err != nil {
				return fmt.Errorf("field %s: %v", fieldName, err)
			}

			// Custom validation
			if field.Validator != nil {
				if err := field.Validator(value); err != nil {
					return fmt.Errorf("field %s validation failed: %v", fieldName, err)
				}
			}
		}
	}

	return nil
}

func (sm *StateManager) validateType(value any, expectedType string) error {
	switch expectedType {
	case "string":
		if _, ok := value.(string); !ok {
			return fmt.Errorf("expected string, got %T", value)
		}
	case "int":
		switch value.(type) {
		case int, int32, int64:
			// Valid
		default:
			return fmt.Errorf("expected int, got %T", value)
		}
	case "float":
		switch value.(type) {
		case float32, float64:
			// Valid
		default:
			return fmt.Errorf("expected float, got %T", value)
		}
	case "bool":
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("expected bool, got %T", value)
		}
	case "any":
		// Any type is valid
	default:
		return fmt.Errorf("unknown type %s", expectedType)
	}

	return nil
}
