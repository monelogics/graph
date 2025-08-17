package mlgraph

import (
	"sync"
	"testing"
)

func TestNewGraph(t *testing.T) {
	g := New[string, int]()
	if g == nil {
		t.Fatal("New() returned nil")
	}
	if g.NodeCount() != 0 {
		t.Errorf("Expected 0 nodes, got %d", g.NodeCount())
	}
	if g.EdgeCount() != 0 {
		t.Errorf("Expected 0 edges, got %d", g.EdgeCount())
	}
}

func TestAddNode(t *testing.T) {
	g := New[string, int]()

	// Add first node
	err := g.AddNode("A", 1)
	if err != nil {
		t.Fatalf("Failed to add node: %v", err)
	}

	// Add second node
	err = g.AddNode("B", 2)
	if err != nil {
		t.Fatalf("Failed to add node: %v", err)
	}

	// Try to add duplicate node
	err = g.AddNode("A", 3)
	if err == nil {
		t.Fatal("Expected error when adding duplicate node")
	}

	if g.NodeCount() != 2 {
		t.Errorf("Expected 2 nodes, got %d", g.NodeCount())
	}
}

func TestGetNode(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 42)

	value, exists := g.GetNode("A")
	if !exists {
		t.Fatal("Node A should exist")
	}
	if value != 42 {
		t.Errorf("Expected value 42, got %d", value)
	}

	_, exists = g.GetNode("B")
	if exists {
		t.Fatal("Node B should not exist")
	}
}

func TestUpdateNode(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)

	err := g.UpdateNode("A", 2)
	if err != nil {
		t.Fatalf("Failed to update node: %v", err)
	}

	value, _ := g.GetNode("A")
	if value != 2 {
		t.Errorf("Expected value 2, got %d", value)
	}

	err = g.UpdateNode("B", 3)
	if err == nil {
		t.Fatal("Expected error when updating non-existent node")
	}
}

func TestRemoveNode(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddNode("C", 3)
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("B", "C", 1.0)
	g.AddEdge("C", "A", 1.0)

	err := g.RemoveNode("B")
	if err != nil {
		t.Fatalf("Failed to remove node: %v", err)
	}

	if g.NodeCount() != 2 {
		t.Errorf("Expected 2 nodes, got %d", g.NodeCount())
	}

	// Check that edges to/from B are removed
	if g.HasEdge("A", "B") {
		t.Error("Edge from A to B should be removed")
	}
	if g.HasEdge("B", "C") {
		t.Error("Edge from B to C should be removed")
	}

	err = g.RemoveNode("D")
	if err == nil {
		t.Fatal("Expected error when removing non-existent node")
	}
}

func TestAddEdge(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)

	err := g.AddEdge("A", "B", 1.5)
	if err != nil {
		t.Fatalf("Failed to add edge: %v", err)
	}

	if !g.HasEdge("A", "B") {
		t.Error("Edge from A to B should exist")
	}

	if g.HasEdge("B", "A") {
		t.Error("Edge from B to A should not exist (directed graph)")
	}

	// Try to add edge from non-existent node
	err = g.AddEdge("C", "A", 1.0)
	if err == nil {
		t.Fatal("Expected error when adding edge from non-existent node")
	}

	// Try to add edge to non-existent node
	err = g.AddEdge("A", "C", 1.0)
	if err == nil {
		t.Fatal("Expected error when adding edge to non-existent node")
	}
}

func TestAddEdgeWithData(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)

	data := map[string]any{
		"label": "connection",
		"type":  "conditional",
	}

	err := g.AddEdgeWithData("A", "B", 2.0, data)
	if err != nil {
		t.Fatalf("Failed to add edge with data: %v", err)
	}

	edges, _ := g.GetEdges("A")
	if len(edges) != 1 {
		t.Fatalf("Expected 1 edge, got %d", len(edges))
	}

	if edges[0].Data["label"] != "connection" {
		t.Errorf("Expected label 'connection', got %v", edges[0].Data["label"])
	}
}

func TestGetEdges(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddNode("C", 3)
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("A", "C", 2.0)

	edges, err := g.GetEdges("A")
	if err != nil {
		t.Fatalf("Failed to get edges: %v", err)
	}

	if len(edges) != 2 {
		t.Errorf("Expected 2 edges, got %d", len(edges))
	}

	_, err = g.GetEdges("D")
	if err == nil {
		t.Fatal("Expected error when getting edges from non-existent node")
	}
}

func TestRemoveEdge(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddEdge("A", "B", 1.0)

	err := g.RemoveEdge("A", "B")
	if err != nil {
		t.Fatalf("Failed to remove edge: %v", err)
	}

	if g.HasEdge("A", "B") {
		t.Error("Edge from A to B should be removed")
	}

	err = g.RemoveEdge("A", "B")
	if err == nil {
		t.Fatal("Expected error when removing non-existent edge")
	}

	err = g.RemoveEdge("C", "A")
	if err == nil {
		t.Fatal("Expected error when removing edge from non-existent node")
	}
}

func TestBFS(t *testing.T) {
	g := New[string, string]()
	g.AddNode("A", "node_a")
	g.AddNode("B", "node_b")
	g.AddNode("C", "node_c")
	g.AddNode("D", "node_d")
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("A", "C", 1.0)
	g.AddEdge("B", "D", 1.0)
	g.AddEdge("C", "D", 1.0)

	visited := []string{}
	err := g.BFS("A", func(id string, value string) bool {
		visited = append(visited, id)
		return true
	})

	if err != nil {
		t.Fatalf("BFS failed: %v", err)
	}

	if len(visited) != 4 {
		t.Errorf("Expected to visit 4 nodes, visited %d", len(visited))
	}

	if visited[0] != "A" {
		t.Errorf("Expected first visited node to be A, got %s", visited[0])
	}

	// Test early termination
	visited = []string{}
	g.BFS("A", func(id string, value string) bool {
		visited = append(visited, id)
		return id != "B" // Stop after visiting B
	})

	if len(visited) < 2 || len(visited) > 3 {
		t.Errorf("Expected to visit 2-3 nodes with early termination, visited %d", len(visited))
	}

	// Test with non-existent start node
	err = g.BFS("E", func(id string, value string) bool {
		return true
	})
	if err == nil {
		t.Fatal("Expected error with non-existent start node")
	}
}

func TestDFS(t *testing.T) {
	g := New[string, string]()
	g.AddNode("A", "node_a")
	g.AddNode("B", "node_b")
	g.AddNode("C", "node_c")
	g.AddNode("D", "node_d")
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("A", "C", 1.0)
	g.AddEdge("B", "D", 1.0)
	g.AddEdge("C", "D", 1.0)

	visited := []string{}
	err := g.DFS("A", func(id string, value string) bool {
		visited = append(visited, id)
		return true
	})

	if err != nil {
		t.Fatalf("DFS failed: %v", err)
	}

	if len(visited) != 4 {
		t.Errorf("Expected to visit 4 nodes, visited %d", len(visited))
	}

	if visited[0] != "A" {
		t.Errorf("Expected first visited node to be A, got %s", visited[0])
	}

	// Test early termination
	visited = []string{}
	g.DFS("A", func(id string, value string) bool {
		visited = append(visited, id)
		return id != "B" // Stop after visiting B
	})

	if len(visited) > 4 {
		t.Errorf("Early termination failed, visited %d nodes", len(visited))
	}

	// Test with non-existent start node
	err = g.DFS("E", func(id string, value string) bool {
		return true
	})
	if err == nil {
		t.Fatal("Expected error with non-existent start node")
	}
}

func TestTopologicalSort(t *testing.T) {
	// Create a DAG
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddNode("C", 3)
	g.AddNode("D", 4)
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("A", "C", 1.0)
	g.AddEdge("B", "D", 1.0)
	g.AddEdge("C", "D", 1.0)

	sorted, err := g.TopologicalSort()
	if err != nil {
		t.Fatalf("TopologicalSort failed: %v", err)
	}

	if len(sorted) != 4 {
		t.Errorf("Expected 4 nodes in sorted order, got %d", len(sorted))
	}

	// Verify topological order
	nodeIndex := make(map[string]int)
	for i, node := range sorted {
		nodeIndex[node] = i
	}

	// A should come before B and C
	if nodeIndex["A"] >= nodeIndex["B"] || nodeIndex["A"] >= nodeIndex["C"] {
		t.Error("A should come before B and C")
	}

	// B and C should come before D
	if nodeIndex["B"] >= nodeIndex["D"] || nodeIndex["C"] >= nodeIndex["D"] {
		t.Error("B and C should come before D")
	}

	// Test with cyclic graph
	g.AddEdge("D", "A", 1.0) // Create cycle
	_, err = g.TopologicalSort()
	if err == nil {
		t.Fatal("Expected error for cyclic graph")
	}
}

func TestHasCycle(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddNode("C", 3)
	g.AddEdge("A", "B", 1.0)
	g.AddEdge("B", "C", 1.0)

	if g.HasCycle() {
		t.Error("DAG should not have cycle")
	}

	// Add edge to create cycle
	g.AddEdge("C", "A", 1.0)

	if !g.HasCycle() {
		t.Error("Graph should have cycle")
	}

	// Test self-loop
	g2 := New[string, int]()
	g2.AddNode("A", 1)
	g2.AddEdge("A", "A", 1.0)

	if !g2.HasCycle() {
		t.Error("Self-loop should be detected as cycle")
	}
}

func TestClone(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddEdge("A", "B", 1.5)

	data := map[string]any{"key": "value"}
	g.AddEdgeWithData("B", "A", 2.0, data)

	clone := g.Clone()

	// Verify nodes are copied
	if clone.NodeCount() != g.NodeCount() {
		t.Errorf("Clone has different node count: %d vs %d", clone.NodeCount(), g.NodeCount())
	}

	// Verify edges are copied
	if clone.EdgeCount() != g.EdgeCount() {
		t.Errorf("Clone has different edge count: %d vs %d", clone.EdgeCount(), g.EdgeCount())
	}

	// Modify original and verify clone is unchanged
	g.AddNode("C", 3)
	if clone.NodeCount() == g.NodeCount() {
		t.Error("Clone should be independent of original")
	}

	// Verify edge data is deep copied
	edges, _ := g.GetEdges("B")
	edges[0].Data["key"] = "modified"

	cloneEdges, _ := clone.GetEdges("B")
	if cloneEdges[0].Data["key"] != "value" {
		t.Error("Clone's edge data should be independent of original")
	}
}

func TestConcurrency(t *testing.T) {
	g := New[int, int]()

	// Add initial nodes
	for i := 0; i < 10; i++ {
		g.AddNode(i, i*10)
	}

	var wg sync.WaitGroup
	numGoroutines := 100

	// Concurrent reads
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			nodeID := id % 10
			_, _ = g.GetNode(nodeID)
			_ = g.HasEdge(nodeID, (nodeID+1)%10)
			_ = g.NodeCount()
			_ = g.EdgeCount()
		}(i)
	}

	// Concurrent writes
	wg.Add(numGoroutines)
	for i := 0; i < numGoroutines; i++ {
		go func(id int) {
			defer wg.Done()
			from := id % 10
			to := (id + 1) % 10
			_ = g.AddEdge(from, to, float64(id))
			_ = g.UpdateNode(from, id*100)
		}(i)
	}

	wg.Wait()

	// Verify graph is still consistent
	if g.NodeCount() != 10 {
		t.Errorf("Expected 10 nodes after concurrent operations, got %d", g.NodeCount())
	}
}

func TestGenericsWithDifferentTypes(t *testing.T) {
	// Test with int keys and string values
	g1 := New[int, string]()
	g1.AddNode(1, "one")
	g1.AddNode(2, "two")
	g1.AddEdge(1, 2, 1.0)

	val1, _ := g1.GetNode(1)
	if val1 != "one" {
		t.Errorf("Expected 'one', got %s", val1)
	}

	// Test with string keys and struct values
	type Person struct {
		Name string
		Age  int
	}

	g2 := New[string, Person]()
	g2.AddNode("alice", Person{Name: "Alice", Age: 30})
	g2.AddNode("bob", Person{Name: "Bob", Age: 25})
	g2.AddEdge("alice", "bob", 1.0)

	val2, _ := g2.GetNode("alice")
	if val2.Name != "Alice" {
		t.Errorf("Expected 'Alice', got %s", val2.Name)
	}
}

func TestNodes(t *testing.T) {
	g := New[string, int]()
	g.AddNode("A", 1)
	g.AddNode("B", 2)
	g.AddNode("C", 3)

	nodes := g.Nodes()
	if len(nodes) != 3 {
		t.Errorf("Expected 3 nodes, got %d", len(nodes))
	}

	// Check all nodes are present
	nodeMap := make(map[string]bool)
	for _, node := range nodes {
		nodeMap[node] = true
	}

	if !nodeMap["A"] || !nodeMap["B"] || !nodeMap["C"] {
		t.Error("Not all nodes returned")
	}
}
