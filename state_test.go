package mlgraph

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestNewState(t *testing.T) {
	s := NewState()
	if s == nil {
		t.Fatal("NewState() returned nil")
	}

	if len(s.Keys()) != 0 {
		t.Errorf("Expected empty state, got %d keys", len(s.Keys()))
	}
}

func TestStateGetSet(t *testing.T) {
	s := NewState()

	// Set and get string
	s.Set("name", "Alice")
	val, exists := s.Get("name")
	if !exists {
		t.Fatal("Key 'name' should exist")
	}
	if val != "Alice" {
		t.Errorf("Expected 'Alice', got %v", val)
	}

	// Get non-existent key
	_, exists = s.Get("unknown")
	if exists {
		t.Fatal("Key 'unknown' should not exist")
	}
}

func TestStateTypedGetters(t *testing.T) {
	s := NewState()
	s.Set("string", "hello")
	s.Set("int", 42)
	s.Set("float", 3.14)
	s.Set("bool", true)

	// Test GetString
	str, ok := s.GetString("string")
	if !ok || str != "hello" {
		t.Errorf("GetString failed: %v, %v", str, ok)
	}

	// Test GetInt
	num, ok := s.GetInt("int")
	if !ok || num != 42 {
		t.Errorf("GetInt failed: %v, %v", num, ok)
	}

	// Test GetFloat64
	f, ok := s.GetFloat64("float")
	if !ok || f != 3.14 {
		t.Errorf("GetFloat64 failed: %v, %v", f, ok)
	}

	// Test GetBool
	b, ok := s.GetBool("bool")
	if !ok || b != true {
		t.Errorf("GetBool failed: %v, %v", b, ok)
	}

	// Test type mismatch
	_, ok = s.GetString("int")
	if ok {
		t.Error("GetString should fail for int value")
	}
}

func TestStateUpdate(t *testing.T) {
	s := NewState()
	s.Set("a", 1)
	s.Set("b", 2)

	updates := map[string]any{
		"b": 20,
		"c": 30,
	}

	s.Update(updates)

	a, _ := s.Get("a")
	b, _ := s.Get("b")
	c, _ := s.Get("c")

	if a != 1 {
		t.Errorf("Expected a=1, got %v", a)
	}
	if b != 20 {
		t.Errorf("Expected b=20, got %v", b)
	}
	if c != 30 {
		t.Errorf("Expected c=30, got %v", c)
	}
}

func TestStateDelete(t *testing.T) {
	s := NewState()
	s.Set("key", "value")

	s.Delete("key")

	_, exists := s.Get("key")
	if exists {
		t.Error("Key should be deleted")
	}
}

func TestStateClear(t *testing.T) {
	s := NewState()
	s.Set("a", 1)
	s.Set("b", 2)
	s.SendToChannel("ch1", "msg")

	s.Clear()

	if len(s.Keys()) != 0 {
		t.Error("State should be empty after clear")
	}

	if len(s.GetChannels()) != 0 {
		t.Error("Channels should be empty after clear")
	}
}

func TestStateKeys(t *testing.T) {
	s := NewState()
	s.Set("a", 1)
	s.Set("b", 2)
	s.Set("c", 3)

	keys := s.Keys()
	if len(keys) != 3 {
		t.Errorf("Expected 3 keys, got %d", len(keys))
	}

	keyMap := make(map[string]bool)
	for _, key := range keys {
		keyMap[key] = true
	}

	if !keyMap["a"] || !keyMap["b"] || !keyMap["c"] {
		t.Error("Not all keys returned")
	}
}

func TestStateAll(t *testing.T) {
	s := NewState()
	s.Set("a", 1)
	s.Set("b", "two")

	all := s.All()
	if len(all) != 2 {
		t.Errorf("Expected 2 items, got %d", len(all))
	}

	if all["a"] != 1 || all["b"] != "two" {
		t.Error("Incorrect values returned")
	}

	// Verify it's a copy
	all["c"] = 3
	_, exists := s.Get("c")
	if exists {
		t.Error("All() should return a copy")
	}
}

func TestStateChannels(t *testing.T) {
	s := NewState()

	// Send messages
	s.SendToChannel("ch1", "msg1")
	s.SendToChannel("ch1", "msg2")
	s.SendToChannel("ch2", 123)

	// Receive messages
	msgs1 := s.ReceiveFromChannel("ch1")
	if len(msgs1) != 2 {
		t.Errorf("Expected 2 messages in ch1, got %d", len(msgs1))
	}
	if msgs1[0] != "msg1" || msgs1[1] != "msg2" {
		t.Error("Incorrect messages in ch1")
	}

	msgs2 := s.ReceiveFromChannel("ch2")
	if len(msgs2) != 1 || msgs2[0] != 123 {
		t.Error("Incorrect messages in ch2")
	}

	// Non-existent channel
	msgs3 := s.ReceiveFromChannel("ch3")
	if len(msgs3) != 0 {
		t.Error("Non-existent channel should return empty slice")
	}

	// Clear channel
	s.ClearChannel("ch1")
	msgs1 = s.ReceiveFromChannel("ch1")
	if len(msgs1) != 0 {
		t.Error("Channel should be empty after clear")
	}

	// Get channels
	channels := s.GetChannels()
	if len(channels) != 1 || channels[0] != "ch2" {
		t.Error("Incorrect channels returned")
	}
}

func TestStateSnapshot(t *testing.T) {
	s := NewState()
	s.Set("version", 1)
	s.SendToChannel("log", "event1")

	// Save snapshot
	s.SaveSnapshot()

	// Modify state
	s.Set("version", 2)
	s.SendToChannel("log", "event2")

	// Save another snapshot
	s.SaveSnapshot()

	// Get history
	history := s.GetHistory()
	if len(history) != 2 {
		t.Errorf("Expected 2 snapshots, got %d", len(history))
	}

	// Restore first snapshot
	err := s.RestoreSnapshot(0)
	if err != nil {
		t.Fatalf("Failed to restore snapshot: %v", err)
	}

	version, _ := s.Get("version")
	if version != 1 {
		t.Errorf("Expected version 1 after restore, got %v", version)
	}

	logs := s.ReceiveFromChannel("log")
	if len(logs) != 1 || logs[0] != "event1" {
		t.Error("Incorrect state after restore")
	}

	// Test invalid snapshot index
	err = s.RestoreSnapshot(10)
	if err == nil {
		t.Error("Expected error for invalid snapshot index")
	}
}

func TestStateMetadata(t *testing.T) {
	s := NewState()

	s.SetMetadata("created_at", time.Now())
	s.SetMetadata("author", "test")

	author, exists := s.GetMetadata("author")
	if !exists || author != "test" {
		t.Error("Metadata not set correctly")
	}

	_, exists = s.GetMetadata("unknown")
	if exists {
		t.Error("Unknown metadata should not exist")
	}
}

func TestStateClone(t *testing.T) {
	s := NewState()
	s.Set("key", "value")
	s.SendToChannel("ch", "msg")
	s.SetMetadata("meta", "data")
	s.SaveSnapshot()

	clone := s.Clone()

	// Verify clone has same data
	val, _ := clone.Get("key")
	if val != "value" {
		t.Error("Clone has incorrect data")
	}

	msgs := clone.ReceiveFromChannel("ch")
	if len(msgs) != 1 || msgs[0] != "msg" {
		t.Error("Clone has incorrect channels")
	}

	meta, _ := clone.GetMetadata("meta")
	if meta != "data" {
		t.Error("Clone has incorrect metadata")
	}

	if len(clone.GetHistory()) != 1 {
		t.Error("Clone has incorrect history")
	}

	// Verify independence
	s.Set("key", "modified")
	val, _ = clone.Get("key")
	if val != "value" {
		t.Error("Clone should be independent")
	}
}

func TestStateJSON(t *testing.T) {
	s := NewState()
	s.Set("string", "hello")
	s.Set("number", 42)
	s.SendToChannel("ch", "msg")
	s.SetMetadata("version", "1.0")

	// Marshal
	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Failed to marshal: %v", err)
	}

	// Unmarshal
	s2 := NewState()
	err = json.Unmarshal(data, s2)
	if err != nil {
		t.Fatalf("Failed to unmarshal: %v", err)
	}

	// Verify
	str, _ := s2.GetString("string")
	if str != "hello" {
		t.Error("Incorrect string after unmarshal")
	}

	// JSON numbers are float64 by default
	num, _ := s2.Get("number")
	if numFloat, ok := num.(float64); !ok || numFloat != 42 {
		t.Errorf("Incorrect number after unmarshal: %v (%T)", num, num)
	}

	msgs := s2.ReceiveFromChannel("ch")
	if len(msgs) != 1 || msgs[0] != "msg" {
		t.Error("Incorrect channels after unmarshal")
	}

	version, _ := s2.GetMetadata("version")
	if version != "1.0" {
		t.Error("Incorrect metadata after unmarshal")
	}
}

func TestStateMerge(t *testing.T) {
	s1 := NewState()
	s1.Set("a", 1)
	s1.Set("b", 2)
	s1.SendToChannel("ch1", "msg1")

	s2 := NewState()
	s2.Set("b", 20)
	s2.Set("c", 30)
	s2.SendToChannel("ch1", "msg2")
	s2.SendToChannel("ch2", "msg3")

	// Merge without overwrite
	s1.Merge(s2, false)

	a, _ := s1.Get("a")
	b, _ := s1.Get("b")
	c, _ := s1.Get("c")

	if a != 1 {
		t.Errorf("Expected a=1, got %v", a)
	}
	if b != 2 {
		t.Errorf("Expected b=2 (no overwrite), got %v", b)
	}
	if c != 30 {
		t.Errorf("Expected c=30, got %v", c)
	}

	msgs1 := s1.ReceiveFromChannel("ch1")
	if len(msgs1) != 2 {
		t.Errorf("Expected 2 messages in ch1, got %d", len(msgs1))
	}

	msgs2 := s1.ReceiveFromChannel("ch2")
	if len(msgs2) != 1 {
		t.Errorf("Expected 1 message in ch2, got %d", len(msgs2))
	}

	// Test merge with overwrite
	s3 := NewState()
	s3.Set("a", 100)
	s3.Set("b", 200)

	s4 := NewState()
	s4.Set("b", 2000)

	s3.Merge(s4, true)

	b3, _ := s3.Get("b")
	if b3 != 2000 {
		t.Errorf("Expected b=2000 (with overwrite), got %v", b3)
	}

	// Test merge with nil
	s3.Merge(nil, true)
	// Should not panic
}

func TestStateConcurrency(t *testing.T) {
	s := NewState()
	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent writes
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", id)
			s.Set(key, id)
			s.SendToChannel("log", fmt.Sprintf("event%d", id))
			s.SetMetadata(key, id*10)
		}(i)
	}

	// Concurrent reads
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key%d", id%10)
			s.Get(key)
			s.ReceiveFromChannel("log")
			s.GetMetadata(key)
			s.Keys()
		}(i)
	}

	wg.Wait()

	// Verify some keys exist
	keys := s.Keys()
	if len(keys) < numGoroutines/2 {
		t.Errorf("Expected at least %d keys, got %d", numGoroutines/2, len(keys))
	}
}

func TestStateManager(t *testing.T) {
	sm := NewStateManager()

	// Register schema
	schema := StateSchema{
		Fields: map[string]FieldSchema{
			"name": {
				Type:     "string",
				Required: true,
				Default:  "unnamed",
			},
			"age": {
				Type:     "int",
				Required: false,
			},
			"active": {
				Type:    "bool",
				Default: true,
			},
		},
	}

	sm.RegisterSchema("user", schema)

	// Create state with schema
	state, err := sm.CreateState("user1", "user")
	if err != nil {
		t.Fatalf("Failed to create state: %v", err)
	}

	// Check defaults applied
	name, _ := state.GetString("name")
	if name != "unnamed" {
		t.Errorf("Default not applied: expected 'unnamed', got %s", name)
	}

	active, _ := state.GetBool("active")
	if !active {
		t.Error("Default not applied: expected true")
	}

	// Try to create duplicate state
	_, err = sm.CreateState("user1", "user")
	if err == nil {
		t.Error("Expected error for duplicate state")
	}

	// Get state
	retrieved, exists := sm.GetState("user1")
	if !exists || retrieved != state {
		t.Error("Failed to retrieve state")
	}

	// Try with non-existent schema
	_, err = sm.CreateState("user2", "nonexistent")
	if err == nil {
		t.Error("Expected error for non-existent schema")
	}
}

func TestStateManagerValidation(t *testing.T) {
	sm := NewStateManager()

	// Register schema with validator
	schema := StateSchema{
		Fields: map[string]FieldSchema{
			"email": {
				Type:     "string",
				Required: true,
				Validator: func(v any) error {
					email, ok := v.(string)
					if !ok || len(email) < 5 {
						return fmt.Errorf("invalid email")
					}
					return nil
				},
			},
			"age": {
				Type: "int",
				Validator: func(v any) error {
					age, ok := v.(int)
					if !ok || age < 0 || age > 150 {
						return fmt.Errorf("invalid age")
					}
					return nil
				},
			},
		},
	}

	sm.RegisterSchema("person", schema)

	// Test type validation
	err := sm.validateType("hello", "string")
	if err != nil {
		t.Errorf("String validation failed: %v", err)
	}

	err = sm.validateType(42, "string")
	if err == nil {
		t.Error("Expected error for wrong type")
	}

	err = sm.validateType(42, "int")
	if err != nil {
		t.Errorf("Int validation failed: %v", err)
	}

	err = sm.validateType(3.14, "float")
	if err != nil {
		t.Errorf("Float validation failed: %v", err)
	}

	err = sm.validateType(true, "bool")
	if err != nil {
		t.Errorf("Bool validation failed: %v", err)
	}

	err = sm.validateType("anything", "any")
	if err != nil {
		t.Errorf("Any validation failed: %v", err)
	}

	err = sm.validateType("test", "unknown")
	if err == nil {
		t.Error("Expected error for unknown type")
	}
}
