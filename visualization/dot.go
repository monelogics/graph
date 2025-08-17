package visualization

import (
	"fmt"
	"html"
	"strings"
	"time"
)

// DOTExporter exports graphs to DOT format for Graphviz
type DOTExporter struct {
	config DOTConfig
}

// DOTConfig configures the DOT export
type DOTConfig struct {
	// Graph options
	GraphName    string
	GraphType    string // "digraph" or "graph"
	RankDir      string // "TB", "LR", "BT", "RL"
	
	// Node styling
	NodeShape     string
	NodeStyle     string
	NodeFillColor string
	NodeFontName  string
	NodeFontSize  int
	
	// Edge styling
	EdgeStyle     string
	EdgeColor     string
	EdgeFontName  string
	EdgeFontSize  int
	
	// Layout options
	Splines       string // "true", "false", "ortho", "polyline"
	Overlap       string // "true", "false", "scale"
	Sep           float64
	
	// Colors
	Colors map[string]string
	
	// Custom attributes
	GraphAttrs map[string]string
	NodeAttrs  map[string]string
	EdgeAttrs  map[string]string
}

// NewDOTExporter creates a new DOT exporter
func NewDOTExporter(config DOTConfig) *DOTExporter {
	// Set defaults
	if config.GraphType == "" {
		config.GraphType = "digraph"
	}
	if config.GraphName == "" {
		config.GraphName = "graph"
	}
	if config.RankDir == "" {
		config.RankDir = "TB"
	}
	if config.NodeShape == "" {
		config.NodeShape = "box"
	}
	if config.NodeStyle == "" {
		config.NodeStyle = "filled"
	}
	if config.NodeFillColor == "" {
		config.NodeFillColor = "lightblue"
	}
	if config.NodeFontName == "" {
		config.NodeFontName = "Arial"
	}
	if config.NodeFontSize == 0 {
		config.NodeFontSize = 12
	}
	if config.EdgeStyle == "" {
		config.EdgeStyle = "solid"
	}
	if config.EdgeColor == "" {
		config.EdgeColor = "black"
	}
	if config.EdgeFontName == "" {
		config.EdgeFontName = "Arial"
	}
	if config.EdgeFontSize == 0 {
		config.EdgeFontSize = 10
	}
	if config.Splines == "" {
		config.Splines = "true"
	}
	if config.Overlap == "" {
		config.Overlap = "false"
	}
	if config.Colors == nil {
		config.Colors = getDefaultColors()
	}
	if config.GraphAttrs == nil {
		config.GraphAttrs = make(map[string]string)
	}
	if config.NodeAttrs == nil {
		config.NodeAttrs = make(map[string]string)
	}
	if config.EdgeAttrs == nil {
		config.EdgeAttrs = make(map[string]string)
	}

	return &DOTExporter{config: config}
}

// DefaultDOTConfig returns a default DOT configuration
func DefaultDOTConfig() DOTConfig {
	return DOTConfig{
		GraphName:    "ml_graph",
		GraphType:    "digraph",
		RankDir:      "TB",
		NodeShape:    "box",
		NodeStyle:    "filled,rounded",
		NodeFillColor: "lightblue",
		NodeFontName: "Arial",
		NodeFontSize: 12,
		EdgeStyle:    "solid",
		EdgeColor:    "black",
		EdgeFontName: "Arial",
		EdgeFontSize: 10,
		Splines:      "true",
		Overlap:      "false",
		Colors:       getDefaultColors(),
		GraphAttrs:   make(map[string]string),
		NodeAttrs:    make(map[string]string),
		EdgeAttrs:    make(map[string]string),
	}
}

// ExportableGraph represents a graph that can be exported to DOT
type ExportableGraph interface {
	GetNodes() []GraphNode
	GetEdges() []GraphEdge
	GetMetadata() map[string]interface{}
}

// GraphNode represents a node in the graph
type GraphNode struct {
	ID          string
	Label       string
	Type        string
	Description string
	Status      string // "pending", "running", "completed", "failed"
	Metadata    map[string]interface{}
}

// GraphEdge represents an edge in the graph
type GraphEdge struct {
	From     string
	To       string
	Label    string
	Weight   float64
	Type     string
	Metadata map[string]interface{}
}

// Export exports a graph to DOT format
func (e *DOTExporter) Export(graph ExportableGraph) (string, error) {
	var dot strings.Builder

	// Graph header
	dot.WriteString(fmt.Sprintf("%s %s {\n", e.config.GraphType, e.config.GraphName))

	// Graph attributes
	e.writeGraphAttributes(&dot)

	// Node defaults
	e.writeNodeDefaults(&dot)

	// Edge defaults
	e.writeEdgeDefaults(&dot)

	// Nodes
	nodes := graph.GetNodes()
	for _, node := range nodes {
		e.writeNode(&dot, node)
	}

	// Edges
	edges := graph.GetEdges()
	for _, edge := range edges {
		e.writeEdge(&dot, edge)
	}

	// Subgraphs for grouping (if metadata indicates clusters)
	if clusters := e.extractClusters(graph); len(clusters) > 0 {
		e.writeClusters(&dot, clusters)
	}

	dot.WriteString("}\n")
	return dot.String(), nil
}

func (e *DOTExporter) writeGraphAttributes(dot *strings.Builder) {
	// Standard attributes
	dot.WriteString(fmt.Sprintf("  rankdir=\"%s\";\n", e.config.RankDir))
	dot.WriteString(fmt.Sprintf("  splines=\"%s\";\n", e.config.Splines))
	dot.WriteString(fmt.Sprintf("  overlap=\"%s\";\n", e.config.Overlap))
	
	if e.config.Sep > 0 {
		dot.WriteString(fmt.Sprintf("  sep=\"%f\";\n", e.config.Sep))
	}

	// Custom graph attributes
	for key, value := range e.config.GraphAttrs {
		dot.WriteString(fmt.Sprintf("  %s=\"%s\";\n", key, value))
	}

	dot.WriteString("\n")
}

func (e *DOTExporter) writeNodeDefaults(dot *strings.Builder) {
	dot.WriteString("  node [\n")
	dot.WriteString(fmt.Sprintf("    shape=\"%s\",\n", e.config.NodeShape))
	dot.WriteString(fmt.Sprintf("    style=\"%s\",\n", e.config.NodeStyle))
	dot.WriteString(fmt.Sprintf("    fillcolor=\"%s\",\n", e.config.NodeFillColor))
	dot.WriteString(fmt.Sprintf("    fontname=\"%s\",\n", e.config.NodeFontName))
	dot.WriteString(fmt.Sprintf("    fontsize=%d", e.config.NodeFontSize))

	// Custom node attributes
	for key, value := range e.config.NodeAttrs {
		dot.WriteString(fmt.Sprintf(",\n    %s=\"%s\"", key, value))
	}

	dot.WriteString("\n  ];\n\n")
}

func (e *DOTExporter) writeEdgeDefaults(dot *strings.Builder) {
	dot.WriteString("  edge [\n")
	dot.WriteString(fmt.Sprintf("    style=\"%s\",\n", e.config.EdgeStyle))
	dot.WriteString(fmt.Sprintf("    color=\"%s\",\n", e.config.EdgeColor))
	dot.WriteString(fmt.Sprintf("    fontname=\"%s\",\n", e.config.EdgeFontName))
	dot.WriteString(fmt.Sprintf("    fontsize=%d", e.config.EdgeFontSize))

	// Custom edge attributes
	for key, value := range e.config.EdgeAttrs {
		dot.WriteString(fmt.Sprintf(",\n    %s=\"%s\"", key, value))
	}

	dot.WriteString("\n  ];\n\n")
}

func (e *DOTExporter) writeNode(dot *strings.Builder, node GraphNode) {
	nodeID := e.sanitizeID(node.ID)
	label := e.createNodeLabel(node)
	
	// Node attributes
	attrs := make([]string, 0)
	attrs = append(attrs, fmt.Sprintf("label=\"%s\"", html.EscapeString(label)))
	
	// Color based on node type and status
	if color := e.getNodeColor(node); color != "" {
		attrs = append(attrs, fmt.Sprintf("fillcolor=\"%s\"", color))
	}
	
	// Shape based on node type
	if shape := e.getNodeShape(node); shape != "" {
		attrs = append(attrs, fmt.Sprintf("shape=\"%s\"", shape))
	}
	
	// Tooltip with description
	if node.Description != "" {
		attrs = append(attrs, fmt.Sprintf("tooltip=\"%s\"", html.EscapeString(node.Description)))
	}

	// Status-based styling
	if node.Status != "" {
		if statusAttrs := e.getStatusAttributes(node.Status); len(statusAttrs) > 0 {
			attrs = append(attrs, statusAttrs...)
		}
	}

	dot.WriteString(fmt.Sprintf("  %s [%s];\n", nodeID, strings.Join(attrs, ", ")))
}

func (e *DOTExporter) writeEdge(dot *strings.Builder, edge GraphEdge) {
	fromID := e.sanitizeID(edge.From)
	toID := e.sanitizeID(edge.To)
	
	// Edge attributes
	attrs := make([]string, 0)
	
	if edge.Label != "" {
		attrs = append(attrs, fmt.Sprintf("label=\"%s\"", html.EscapeString(edge.Label)))
	}
	
	if edge.Weight > 0 {
		attrs = append(attrs, fmt.Sprintf("weight=\"%f\"", edge.Weight))
		// Vary edge thickness based on weight
		penwidth := 1.0 + (edge.Weight-1.0)*2
		if penwidth > 1.0 {
			attrs = append(attrs, fmt.Sprintf("penwidth=\"%f\"", penwidth))
		}
	}

	// Color based on edge type
	if color := e.getEdgeColor(edge); color != "" {
		attrs = append(attrs, fmt.Sprintf("color=\"%s\"", color))
	}

	// Style based on edge type
	if style := e.getEdgeStyle(edge); style != "" {
		attrs = append(attrs, fmt.Sprintf("style=\"%s\"", style))
	}

	connector := "->"
	if e.config.GraphType == "graph" {
		connector = "--"
	}

	if len(attrs) > 0 {
		dot.WriteString(fmt.Sprintf("  %s %s %s [%s];\n", fromID, connector, toID, strings.Join(attrs, ", ")))
	} else {
		dot.WriteString(fmt.Sprintf("  %s %s %s;\n", fromID, connector, toID))
	}
}

func (e *DOTExporter) writeClusters(dot *strings.Builder, clusters map[string][]string) {
	for clusterName, nodeIDs := range clusters {
		dot.WriteString(fmt.Sprintf("  subgraph cluster_%s {\n", e.sanitizeID(clusterName)))
		dot.WriteString(fmt.Sprintf("    label=\"%s\";\n", html.EscapeString(clusterName)))
		dot.WriteString("    style=filled;\n")
		dot.WriteString("    fillcolor=lightgrey;\n")
		
		for _, nodeID := range nodeIDs {
			dot.WriteString(fmt.Sprintf("    %s;\n", e.sanitizeID(nodeID)))
		}
		
		dot.WriteString("  }\n\n")
	}
}

func (e *DOTExporter) createNodeLabel(node GraphNode) string {
	if node.Label != "" {
		return node.Label
	}
	
	// Create a label from ID and type
	label := node.ID
	if node.Type != "" {
		label += fmt.Sprintf("\\n(%s)", node.Type)
	}
	
	return label
}

func (e *DOTExporter) getNodeColor(node GraphNode) string {
	// Color by type first
	if color, exists := e.config.Colors[node.Type]; exists {
		return color
	}
	
	// Color by status
	if color, exists := e.config.Colors[node.Status]; exists {
		return color
	}
	
	return ""
}

func (e *DOTExporter) getNodeShape(node GraphNode) string {
	switch node.Type {
	case "start":
		return "ellipse"
	case "end":
		return "ellipse"
	case "function":
		return "box"
	case "llm":
		return "hexagon"
	case "conditional":
		return "diamond"
	case "parallel":
		return "parallelogram"
	case "subgraph":
		return "folder"
	default:
		return ""
	}
}

func (e *DOTExporter) getStatusAttributes(status string) []string {
	switch status {
	case "running":
		return []string{"color=\"blue\"", "penwidth=\"3\""}
	case "completed":
		return []string{"color=\"green\"", "penwidth=\"2\""}
	case "failed":
		return []string{"color=\"red\"", "penwidth=\"2\""}
	case "pending":
		return []string{"color=\"gray\""}
	default:
		return []string{}
	}
}

func (e *DOTExporter) getEdgeColor(edge GraphEdge) string {
	if color, exists := e.config.Colors["edge_"+edge.Type]; exists {
		return color
	}
	return ""
}

func (e *DOTExporter) getEdgeStyle(edge GraphEdge) string {
	switch edge.Type {
	case "conditional":
		return "dashed"
	case "loop":
		return "dotted"
	case "error":
		return "bold"
	default:
		return ""
	}
}

func (e *DOTExporter) extractClusters(graph ExportableGraph) map[string][]string {
	clusters := make(map[string][]string)
	
	// Look for cluster information in node metadata
	for _, node := range graph.GetNodes() {
		if cluster, exists := node.Metadata["cluster"]; exists {
			if clusterName, ok := cluster.(string); ok {
				clusters[clusterName] = append(clusters[clusterName], node.ID)
			}
		}
	}
	
	return clusters
}

func (e *DOTExporter) sanitizeID(id string) string {
	// Replace invalid characters for DOT identifiers
	sanitized := strings.ReplaceAll(id, " ", "_")
	sanitized = strings.ReplaceAll(sanitized, "-", "_")
	sanitized = strings.ReplaceAll(sanitized, ".", "_")
	sanitized = strings.ReplaceAll(sanitized, "/", "_")
	sanitized = strings.ReplaceAll(sanitized, "\\", "_")
	
	// Ensure it starts with a letter or underscore
	if len(sanitized) > 0 && !((sanitized[0] >= 'a' && sanitized[0] <= 'z') || 
		(sanitized[0] >= 'A' && sanitized[0] <= 'Z') || sanitized[0] == '_') {
		sanitized = "_" + sanitized
	}
	
	return sanitized
}

func getDefaultColors() map[string]string {
	return map[string]string{
		// Node types
		"start":       "lightgreen",
		"end":         "lightcoral",
		"function":    "lightblue",
		"llm":         "lightyellow",
		"conditional": "lightpink",
		"parallel":    "lightcyan",
		"subgraph":    "lightgray",
		
		// Node statuses
		"pending":   "white",
		"running":   "lightblue",
		"completed": "lightgreen",
		"failed":    "lightcoral",
		
		// Edge types
		"edge_regular":     "black",
		"edge_conditional": "blue",
		"edge_loop":        "purple",
		"edge_error":       "red",
	}
}

// ExecutionTracer tracks execution state for visualization
type ExecutionTracer struct {
	nodes     map[string]*TrackedNode
	edges     map[string]*TrackedEdge
	startTime time.Time
	endTime   *time.Time
}

// TrackedNode represents a node with execution tracking
type TrackedNode struct {
	GraphNode
	StartTime   *time.Time
	EndTime     *time.Time
	Duration    time.Duration
	Error       string
	CallCount   int
	LastCalled  *time.Time
}

// TrackedEdge represents an edge with execution tracking
type TrackedEdge struct {
	GraphEdge
	TraversalCount int
	LastTraversed  *time.Time
}

// NewExecutionTracer creates a new execution tracer
func NewExecutionTracer() *ExecutionTracer {
	return &ExecutionTracer{
		nodes:     make(map[string]*TrackedNode),
		edges:     make(map[string]*TrackedEdge),
		startTime: time.Now(),
	}
}

// TrackNodeStart tracks when a node starts execution
func (t *ExecutionTracer) TrackNodeStart(nodeID string) {
	now := time.Now()
	if node, exists := t.nodes[nodeID]; exists {
		node.StartTime = &now
		node.Status = "running"
		node.CallCount++
		node.LastCalled = &now
	}
}

// TrackNodeEnd tracks when a node completes execution
func (t *ExecutionTracer) TrackNodeEnd(nodeID string, err error) {
	now := time.Now()
	if node, exists := t.nodes[nodeID]; exists {
		node.EndTime = &now
		if node.StartTime != nil {
			node.Duration = now.Sub(*node.StartTime)
		}
		
		if err != nil {
			node.Status = "failed"
			node.Error = err.Error()
		} else {
			node.Status = "completed"
		}
	}
}

// TrackEdgeTraversal tracks when an edge is traversed
func (t *ExecutionTracer) TrackEdgeTraversal(from, to string) {
	edgeKey := fmt.Sprintf("%s->%s", from, to)
	now := time.Now()
	
	if edge, exists := t.edges[edgeKey]; exists {
		edge.TraversalCount++
		edge.LastTraversed = &now
	}
}

// AddNode adds a node to the tracer
func (t *ExecutionTracer) AddNode(node GraphNode) {
	t.nodes[node.ID] = &TrackedNode{
		GraphNode: node,
		CallCount: 0,
	}
}

// AddEdge adds an edge to the tracer
func (t *ExecutionTracer) AddEdge(edge GraphEdge) {
	edgeKey := fmt.Sprintf("%s->%s", edge.From, edge.To)
	t.edges[edgeKey] = &TrackedEdge{
		GraphEdge:      edge,
		TraversalCount: 0,
	}
}

// GetNodes returns all tracked nodes
func (t *ExecutionTracer) GetNodes() []GraphNode {
	nodes := make([]GraphNode, 0, len(t.nodes))
	for _, node := range t.nodes {
		nodes = append(nodes, node.GraphNode)
	}
	return nodes
}

// GetEdges returns all tracked edges
func (t *ExecutionTracer) GetEdges() []GraphEdge {
	edges := make([]GraphEdge, 0, len(t.edges))
	for _, edge := range t.edges {
		edges = append(edges, edge.GraphEdge)
	}
	return edges
}

// GetMetadata returns execution metadata
func (t *ExecutionTracer) GetMetadata() map[string]interface{} {
	metadata := make(map[string]interface{})
	metadata["start_time"] = t.startTime
	if t.endTime != nil {
		metadata["end_time"] = *t.endTime
		metadata["total_duration"] = t.endTime.Sub(t.startTime)
	}
	metadata["node_count"] = len(t.nodes)
	metadata["edge_count"] = len(t.edges)
	
	return metadata
}

// MarkComplete marks the execution as complete
func (t *ExecutionTracer) MarkComplete() {
	now := time.Now()
	t.endTime = &now
}

// ExportWithExecution exports the graph with execution information
func (e *DOTExporter) ExportWithExecution(tracer *ExecutionTracer) (string, error) {
	return e.Export(tracer)
}