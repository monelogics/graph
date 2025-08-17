package mlgraph

import (
	"fmt"
)

// EdgeType represents different types of edges
type EdgeType string

const (
	EdgeTypeRegular     EdgeType = "regular"
	EdgeTypeConditional EdgeType = "conditional"
	EdgeTypeWeighted    EdgeType = "weighted"
	EdgeTypeLoop        EdgeType = "loop"
)

// EdgeConfig contains configuration for an edge
type EdgeConfig struct {
	Type      EdgeType
	Weight    float64
	Condition func(*State) bool
	Metadata  map[string]any
}

// ConditionalEdge represents an edge that is only traversed if a condition is met
type ConditionalEdge struct {
	From      string
	To        string
	Condition func(*State) bool
	Priority  int // Lower priority executes first
	Metadata  map[string]any
}

// NewConditionalEdge creates a new conditional edge
func NewConditionalEdge(from, to string, condition func(*State) bool) *ConditionalEdge {
	return &ConditionalEdge{
		From:      from,
		To:        to,
		Condition: condition,
		Priority:  0,
		Metadata:  make(map[string]any),
	}
}

// Evaluate checks if the edge should be traversed
func (e *ConditionalEdge) Evaluate(state *State) bool {
	if e.Condition == nil {
		return true // No condition means always traverse
	}
	return e.Condition(state)
}

// WeightedEdge represents an edge with a weight/cost
type WeightedEdge struct {
	From     string
	To       string
	Weight   float64
	Metadata map[string]any
}

// NewWeightedEdge creates a new weighted edge
func NewWeightedEdge(from, to string, weight float64) *WeightedEdge {
	return &WeightedEdge{
		From:     from,
		To:       to,
		Weight:   weight,
		Metadata: make(map[string]any),
	}
}

// LoopEdge represents an edge that creates a loop in the graph
type LoopEdge struct {
	From          string
	To            string
	MaxIterations int
	LoopCondition func(*State, int) bool // State and current iteration
	Metadata      map[string]any
}

// NewLoopEdge creates a new loop edge
func NewLoopEdge(from, to string, maxIterations int, condition func(*State, int) bool) *LoopEdge {
	return &LoopEdge{
		From:          from,
		To:            to,
		MaxIterations: maxIterations,
		LoopCondition: condition,
		Metadata:      make(map[string]any),
	}
}

// ShouldContinue checks if the loop should continue
func (e *LoopEdge) ShouldContinue(state *State, iteration int) bool {
	if iteration >= e.MaxIterations {
		return false
	}
	if e.LoopCondition == nil {
		return iteration < e.MaxIterations
	}
	return e.LoopCondition(state, iteration)
}

// EdgeRouter manages edge routing and control flow
type EdgeRouter struct {
	edges            map[string][]EdgeConfig
	conditionalEdges map[string][]*ConditionalEdge
	loopEdges        map[string]*LoopEdge
	loopCounters     map[string]int
}

// NewEdgeRouter creates a new edge router
func NewEdgeRouter() *EdgeRouter {
	return &EdgeRouter{
		edges:            make(map[string][]EdgeConfig),
		conditionalEdges: make(map[string][]*ConditionalEdge),
		loopEdges:        make(map[string]*LoopEdge),
		loopCounters:     make(map[string]int),
	}
}

// AddEdge adds a regular edge
func (r *EdgeRouter) AddEdge(from, to string, config EdgeConfig) {
	if r.edges[from] == nil {
		r.edges[from] = []EdgeConfig{}
	}
	r.edges[from] = append(r.edges[from], EdgeConfig{
		Type:     EdgeTypeRegular,
		Weight:   config.Weight,
		Metadata: config.Metadata,
	})
}

// AddConditionalEdge adds a conditional edge
func (r *EdgeRouter) AddConditionalEdge(edge *ConditionalEdge) {
	if r.conditionalEdges[edge.From] == nil {
		r.conditionalEdges[edge.From] = []*ConditionalEdge{}
	}
	r.conditionalEdges[edge.From] = append(r.conditionalEdges[edge.From], edge)
}

// AddLoopEdge adds a loop edge
func (r *EdgeRouter) AddLoopEdge(edge *LoopEdge) {
	r.loopEdges[edge.From] = edge
	r.loopCounters[edge.From] = 0
}

// GetNextNodes returns the next nodes to execute based on the current node and state
func (r *EdgeRouter) GetNextNodes(currentNode string, state *State) ([]string, error) {
	nextNodes := []string{}

	// Check for loop edges first
	if loopEdge, exists := r.loopEdges[currentNode]; exists {
		iteration := r.loopCounters[currentNode]
		if loopEdge.ShouldContinue(state, iteration) {
			r.loopCounters[currentNode]++
			nextNodes = append(nextNodes, loopEdge.To)
			return nextNodes, nil
		}
		// Reset counter if loop is done
		r.loopCounters[currentNode] = 0
	}

	// Check conditional edges
	if condEdges, exists := r.conditionalEdges[currentNode]; exists {
		for _, edge := range condEdges {
			if edge.Evaluate(state) {
				nextNodes = append(nextNodes, edge.To)
			}
		}
	}

	// If no conditional edges matched or exist, check regular edges
	if len(nextNodes) == 0 {
		if edges, exists := r.edges[currentNode]; exists {
			for _, edge := range edges {
				// For regular edges, we can still apply conditions if they exist
				if edge.Condition == nil || edge.Condition(state) {
					// In a real implementation, we'd track the 'to' node
					// For now, we return the edges we have
					nextNodes = append(nextNodes, currentNode) // Placeholder
				}
			}
		}
	}

	return nextNodes, nil
}

// ResetLoopCounters resets all loop counters
func (r *EdgeRouter) ResetLoopCounters() {
	for key := range r.loopCounters {
		r.loopCounters[key] = 0
	}
}

// ControlFlow manages the overall control flow of graph execution
type ControlFlow struct {
	router       *EdgeRouter
	currentNodes []string
	visitedNodes map[string]int
	maxVisits    int
}

// NewControlFlow creates a new control flow manager
func NewControlFlow() *ControlFlow {
	return &ControlFlow{
		router:       NewEdgeRouter(),
		currentNodes: []string{},
		visitedNodes: make(map[string]int),
		maxVisits:    100, // Prevent infinite loops
	}
}

// SetStartNode sets the starting node(s)
func (cf *ControlFlow) SetStartNode(nodeID string) {
	cf.currentNodes = []string{nodeID}
}

// SetStartNodes sets multiple starting nodes (for parallel execution)
func (cf *ControlFlow) SetStartNodes(nodeIDs []string) {
	cf.currentNodes = nodeIDs
}

// GetCurrentNodes returns the current nodes to execute
func (cf *ControlFlow) GetCurrentNodes() []string {
	return cf.currentNodes
}

// MarkVisited marks a node as visited
func (cf *ControlFlow) MarkVisited(nodeID string) error {
	cf.visitedNodes[nodeID]++
	if cf.visitedNodes[nodeID] > cf.maxVisits {
		return fmt.Errorf("node %s exceeded max visits (%d)", nodeID, cf.maxVisits)
	}
	return nil
}

// GetVisitCount returns how many times a node has been visited
func (cf *ControlFlow) GetVisitCount(nodeID string) int {
	return cf.visitedNodes[nodeID]
}

// UpdateFlow updates the control flow after executing nodes
func (cf *ControlFlow) UpdateFlow(completedNodes []string, state *State) error {
	nextNodes := []string{}

	for _, node := range completedNodes {
		if err := cf.MarkVisited(node); err != nil {
			return err
		}

		nodes, err := cf.router.GetNextNodes(node, state)
		if err != nil {
			return fmt.Errorf("failed to get next nodes for %s: %w", node, err)
		}

		nextNodes = append(nextNodes, nodes...)
	}

	cf.currentNodes = cf.deduplicateNodes(nextNodes)
	return nil
}

// deduplicateNodes removes duplicate node IDs
func (cf *ControlFlow) deduplicateNodes(nodes []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, node := range nodes {
		if !seen[node] {
			seen[node] = true
			result = append(result, node)
		}
	}

	return result
}

// IsComplete checks if the control flow has completed
func (cf *ControlFlow) IsComplete() bool {
	return len(cf.currentNodes) == 0
}

// Reset resets the control flow
func (cf *ControlFlow) Reset() {
	cf.currentNodes = []string{}
	cf.visitedNodes = make(map[string]int)
	cf.router.ResetLoopCounters()
}

// EdgeBuilder provides a fluent interface for building edges
type EdgeBuilder struct {
	from      string
	to        string
	edgeType  EdgeType
	weight    float64
	condition func(*State) bool
	priority  int
	metadata  map[string]any
}

// NewEdgeBuilder creates a new edge builder
func NewEdgeBuilder(from, to string) *EdgeBuilder {
	return &EdgeBuilder{
		from:     from,
		to:       to,
		edgeType: EdgeTypeRegular,
		weight:   1.0,
		metadata: make(map[string]any),
	}
}

// WithCondition adds a condition to the edge
func (b *EdgeBuilder) WithCondition(condition func(*State) bool) *EdgeBuilder {
	b.condition = condition
	b.edgeType = EdgeTypeConditional
	return b
}

// WithWeight sets the edge weight
func (b *EdgeBuilder) WithWeight(weight float64) *EdgeBuilder {
	b.weight = weight
	if b.edgeType == EdgeTypeRegular {
		b.edgeType = EdgeTypeWeighted
	}
	return b
}

// WithPriority sets the edge priority (for conditional edges)
func (b *EdgeBuilder) WithPriority(priority int) *EdgeBuilder {
	b.priority = priority
	return b
}

// WithMetadata adds metadata to the edge
func (b *EdgeBuilder) WithMetadata(key string, value any) *EdgeBuilder {
	b.metadata[key] = value
	return b
}

// Build creates the appropriate edge type
func (b *EdgeBuilder) Build() any {
	switch b.edgeType {
	case EdgeTypeConditional:
		edge := NewConditionalEdge(b.from, b.to, b.condition)
		edge.Priority = b.priority
		edge.Metadata = b.metadata
		return edge
	case EdgeTypeWeighted:
		edge := NewWeightedEdge(b.from, b.to, b.weight)
		edge.Metadata = b.metadata
		return edge
	default:
		return EdgeConfig{
			Type:      EdgeTypeRegular,
			Weight:    b.weight,
			Condition: b.condition,
			Metadata:  b.metadata,
		}
	}
}
