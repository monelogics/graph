package mlgraph

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// ExecutionResult represents the result of a graph execution
type ExecutionResult struct {
	State         *State
	ExecutedNodes []string
	Errors        []error
	ExecutionTime time.Duration
	CompletedAt   time.Time
	Success       bool
}

// NodeExecutor handles the execution of individual nodes
type NodeExecutor interface {
	Execute(ctx context.Context, node Node, state *State) error
}

// DefaultNodeExecutor is the default implementation of NodeExecutor
type DefaultNodeExecutor struct{}

// Execute executes a node
func (e *DefaultNodeExecutor) Execute(ctx context.Context, node Node, state *State) error {
	return node.Execute(ctx, state)
}

// Executor manages the execution of a graph
type Executor struct {
	graph        *Graph[string, Node]
	nodeExecutor NodeExecutor
	controlFlow  *ControlFlow
	state        *State
	config       ExecutorConfig
	mu           sync.RWMutex

	// Execution tracking
	executedNodes []string
	errors        []error
	startTime     time.Time
}

// ExecutorConfig contains configuration for the executor
type ExecutorConfig struct {
	MaxConcurrency     int
	Timeout            time.Duration
	EnableCheckpoints  bool
	CheckpointInterval time.Duration
	RetryPolicy        RetryPolicy
	ErrorHandler       func(error, string, *State) bool // Returns true to continue
	BeforeNode         func(string, *State)
	AfterNode          func(string, *State, error)
}

// RetryPolicy defines how to retry failed nodes
type RetryPolicy struct {
	MaxRetries     int
	RetryDelay     time.Duration
	BackoffFactor  float64
	RetryCondition func(error) bool
}

// DefaultExecutorConfig returns a default configuration
func DefaultExecutorConfig() ExecutorConfig {
	return ExecutorConfig{
		MaxConcurrency:     10,
		Timeout:            30 * time.Minute,
		EnableCheckpoints:  false,
		CheckpointInterval: 5 * time.Minute,
		RetryPolicy: RetryPolicy{
			MaxRetries:    3,
			RetryDelay:    1 * time.Second,
			BackoffFactor: 2.0,
		},
	}
}

// NewExecutor creates a new executor
func NewExecutor(graph *Graph[string, Node], config ExecutorConfig) *Executor {
	executor := &Executor{
		graph:         graph,
		nodeExecutor:  &DefaultNodeExecutor{},
		controlFlow:   NewControlFlow(),
		state:         NewState(),
		config:        config,
		executedNodes: []string{},
		errors:        []error{},
	}

	// Populate control flow with graph edges
	executor.populateControlFlow()
	return executor
}

// populateControlFlow transfers graph edges to the control flow system
func (e *Executor) populateControlFlow() {
	// Get all nodes from the graph
	nodes := e.graph.Nodes()

	// For each node, get its edges and add them to the control flow
	for _, nodeID := range nodes {
		edges, err := e.graph.GetEdges(nodeID)
		if err != nil {
			continue // Skip nodes with no edges or errors
		}

		for _, edge := range edges {
			// Add edge to control flow router
			config := EdgeConfig{
				From:     edge.From,
				To:       edge.To,
				Type:     EdgeTypeRegular,
				Weight:   edge.Weight,
				Metadata: edge.Data,
			}
			e.controlFlow.router.AddEdge(edge.From, edge.To, config)
		}
	}
}

// SetState sets the initial state
func (e *Executor) SetState(state *State) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.state = state
}

// GetState returns the current state
func (e *Executor) GetState() *State {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.state
}

// Run executes the graph from the specified start node
func (e *Executor) Run(ctx context.Context, startNodeID string) (*ExecutionResult, error) {
	e.mu.Lock()
	e.startTime = time.Now()
	e.executedNodes = []string{}
	e.errors = []error{}
	e.mu.Unlock()

	// Validate start node exists
	if _, exists := e.graph.GetNode(startNodeID); !exists {
		return nil, fmt.Errorf("start node %s not found", startNodeID)
	}

	// Set up context with timeout
	execCtx := ctx
	if e.config.Timeout > 0 {
		var cancel context.CancelFunc
		execCtx, cancel = context.WithTimeout(ctx, e.config.Timeout)
		defer cancel()
	}

	// Initialize control flow
	e.controlFlow.SetStartNode(startNodeID)

	// Set up checkpointing if enabled
	var checkpointTicker *time.Ticker
	if e.config.EnableCheckpoints {
		checkpointTicker = time.NewTicker(e.config.CheckpointInterval)
		defer checkpointTicker.Stop()

		go e.checkpointLoop(execCtx, checkpointTicker.C)
	}

	// Main execution loop
	for !e.controlFlow.IsComplete() {
		select {
		case <-execCtx.Done():
			return e.createResult(false), execCtx.Err()
		default:
			if err := e.executeStep(execCtx); err != nil {
				e.recordError(err)
				if !e.handleError(err) {
					return e.createResult(false), err
				}
			}
		}
	}

	return e.createResult(true), nil
}

// executeStep executes one step of the graph
func (e *Executor) executeStep(ctx context.Context) error {
	currentNodes := e.controlFlow.GetCurrentNodes()

	if len(currentNodes) == 0 {
		return nil
	}

	// Execute nodes (potentially in parallel)
	if len(currentNodes) == 1 {
		// Single node execution
		return e.executeSingleNode(ctx, currentNodes[0])
	} else {
		// Parallel execution
		return e.executeParallelNodes(ctx, currentNodes)
	}
}

// executeSingleNode executes a single node
func (e *Executor) executeSingleNode(ctx context.Context, nodeID string) error {
	node, exists := e.graph.GetNode(nodeID)
	if !exists {
		return fmt.Errorf("node %s not found", nodeID)
	}

	// Before hook
	if e.config.BeforeNode != nil {
		e.config.BeforeNode(nodeID, e.state)
	}

	// Execute with retry
	err := e.executeWithRetry(ctx, node)

	// After hook
	if e.config.AfterNode != nil {
		e.config.AfterNode(nodeID, e.state, err)
	}

	if err != nil {
		return fmt.Errorf("node %s execution failed: %w", nodeID, err)
	}

	e.recordExecution(nodeID)

	// Handle special node types
	if err := e.handleSpecialNode(ctx, node); err != nil {
		return err
	}

	// Update control flow
	return e.controlFlow.UpdateFlow([]string{nodeID}, e.state)
}

// executeParallelNodes executes multiple nodes in parallel
func (e *Executor) executeParallelNodes(ctx context.Context, nodeIDs []string) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(nodeIDs))
	successNodes := make([]string, 0, len(nodeIDs))
	successMu := sync.Mutex{}

	// Semaphore for concurrency control
	sem := make(chan struct{}, e.config.MaxConcurrency)

	for _, nodeID := range nodeIDs {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()

			// Acquire semaphore
			sem <- struct{}{}
			defer func() { <-sem }()

			node, exists := e.graph.GetNode(id)
			if !exists {
				errChan <- fmt.Errorf("node %s not found", id)
				return
			}

			// Before hook
			if e.config.BeforeNode != nil {
				e.config.BeforeNode(id, e.state)
			}

			// Execute with retry
			err := e.executeWithRetry(ctx, node)

			// After hook
			if e.config.AfterNode != nil {
				e.config.AfterNode(id, e.state, err)
			}

			if err != nil {
				errChan <- fmt.Errorf("node %s execution failed: %w", id, err)
				return
			}

			e.recordExecution(id)

			// Handle special node types
			if err := e.handleSpecialNode(ctx, node); err != nil {
				errChan <- err
				return
			}

			successMu.Lock()
			successNodes = append(successNodes, id)
			successMu.Unlock()
		}(nodeID)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	var errs []error
	for err := range errChan {
		errs = append(errs, err)
		e.recordError(err)
	}

	if len(errs) > 0 && !e.handleError(errs[0]) {
		return errs[0]
	}

	// Update control flow with successful nodes
	return e.controlFlow.UpdateFlow(successNodes, e.state)
}

// executeWithRetry executes a node with retry logic
func (e *Executor) executeWithRetry(ctx context.Context, node Node) error {
	policy := e.config.RetryPolicy
	var lastErr error

	for attempt := 0; attempt <= policy.MaxRetries; attempt++ {
		if attempt > 0 {
			// Calculate delay with backoff
			delay := time.Duration(float64(policy.RetryDelay) *
				pow(policy.BackoffFactor, float64(attempt-1)))

			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				// Continue with retry
			}
		}

		err := e.nodeExecutor.Execute(ctx, node, e.state)
		if err == nil {
			return nil
		}

		lastErr = err

		// Check if we should retry
		if policy.RetryCondition != nil && !policy.RetryCondition(err) {
			return err
		}
	}

	return fmt.Errorf("failed after %d attempts: %w", policy.MaxRetries+1, lastErr)
}

// handleSpecialNode handles special node types that affect control flow
func (e *Executor) handleSpecialNode(ctx context.Context, node Node) error {
	switch n := node.(type) {
	case *ConditionalNode:
		// Conditional nodes determine the next node based on their execution
		nextKey := fmt.Sprintf("conditional_%s_next", n.ID)
		if next, exists := e.state.GetMetadata(nextKey); exists {
			if nextNode, ok := next.(string); ok {
				e.controlFlow.SetStartNode(nextNode)
			}
		}
	case *ParallelNode:
		// Handle parallel node execution
		return e.executeParallelSubnodes(ctx, n)
	case *SubgraphNode:
		// Handle subgraph execution
		return e.executeSubgraph(ctx, n)
	}
	return nil
}

// executeParallelSubnodes executes the nodes referenced by a ParallelNode
func (e *Executor) executeParallelSubnodes(ctx context.Context, node *ParallelNode) error {
	if node.WaitAll {
		return e.executeParallelNodes(ctx, node.NodeIDs)
	}

	// Execute any one (race condition)
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errChan := make(chan error, len(node.NodeIDs))
	successChan := make(chan string, 1)

	for _, nodeID := range node.NodeIDs {
		go func(id string) {
			n, exists := e.graph.GetNode(id)
			if !exists {
				errChan <- fmt.Errorf("node %s not found", id)
				return
			}

			if err := e.executeWithRetry(ctx, n); err != nil {
				errChan <- err
				return
			}

			select {
			case successChan <- id:
				cancel() // Cancel other goroutines
			default:
			}
		}(nodeID)
	}

	// Wait for first success or all failures
	for i := 0; i < len(node.NodeIDs); i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case nodeID := <-successChan:
			e.recordExecution(nodeID)
			return nil
		case err := <-errChan:
			e.recordError(err)
			// Continue waiting for success
		}
	}

	return fmt.Errorf("all parallel nodes failed")
}

// executeSubgraph executes a subgraph
func (e *Executor) executeSubgraph(ctx context.Context, node *SubgraphNode) error {
	// In a real implementation, this would:
	// 1. Load the referenced graph
	// 2. Map inputs from parent state to subgraph state
	// 3. Execute the subgraph
	// 4. Map outputs back to parent state

	// For now, this is a placeholder
	e.state.SetMetadata(fmt.Sprintf("subgraph_%s_executed", node.ID), true)
	return nil
}

// checkpointLoop runs the checkpoint loop
func (e *Executor) checkpointLoop(ctx context.Context, ticker <-chan time.Time) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker:
			e.saveCheckpoint()
		}
	}
}

// saveCheckpoint saves a checkpoint
func (e *Executor) saveCheckpoint() {
	e.mu.Lock()
	defer e.mu.Unlock()

	e.state.SaveSnapshot()
	// In a real implementation, this would persist to storage
}

// recordExecution records that a node was executed
func (e *Executor) recordExecution(nodeID string) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.executedNodes = append(e.executedNodes, nodeID)
}

// recordError records an error
func (e *Executor) recordError(err error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.errors = append(e.errors, err)
}

// handleError handles an error using the configured error handler
func (e *Executor) handleError(err error) bool {
	if e.config.ErrorHandler == nil {
		return false
	}

	// Get the current node for context
	currentNodes := e.controlFlow.GetCurrentNodes()
	nodeContext := ""
	if len(currentNodes) > 0 {
		nodeContext = currentNodes[0]
	}

	return e.config.ErrorHandler(err, nodeContext, e.state)
}

// createResult creates an execution result
func (e *Executor) createResult(success bool) *ExecutionResult {
	e.mu.RLock()
	defer e.mu.RUnlock()

	return &ExecutionResult{
		State:         e.state.Clone(),
		ExecutedNodes: append([]string{}, e.executedNodes...),
		Errors:        append([]error{}, e.errors...),
		ExecutionTime: time.Since(e.startTime),
		CompletedAt:   time.Now(),
		Success:       success,
	}
}

// pow is a helper function for power calculation
func pow(base, exp float64) float64 {
	result := 1.0
	for i := 0; i < int(exp); i++ {
		result *= base
	}
	return result
}
