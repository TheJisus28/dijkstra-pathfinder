package models

import (
	"testing"
)

func TestNewGraph(t *testing.T) {
	graph := NewGraph()

	if graph == nil {
		t.Fatal("NewGraph() returned nil")
	}

	if graph.Nodes == nil {
		t.Fatal("NewGraph() did not initialize Nodes map")
	}

	if len(graph.Nodes) != 0 {
		t.Errorf("NewGraph() should start with empty nodes, got %d nodes", len(graph.Nodes))
	}
}

func TestGraph_AddNode(t *testing.T) {
	graph := NewGraph()

	// Test adding a single node
	graph.AddNode("A")

	if !graph.HasNode("A") {
		t.Error("AddNode() did not add node A")
	}

	if graph.GetNodeCount() != 1 {
		t.Errorf("Expected 1 node, got %d", graph.GetNodeCount())
	}

	// Test adding the same node twice (should not duplicate)
	graph.AddNode("A")

	if graph.GetNodeCount() != 1 {
		t.Errorf("AddNode() should not duplicate nodes, got %d nodes", graph.GetNodeCount())
	}

	// Test adding multiple nodes
	graph.AddNode("B")
	graph.AddNode("C")

	if graph.GetNodeCount() != 3 {
		t.Errorf("Expected 3 nodes, got %d", graph.GetNodeCount())
	}
}

func TestGraph_AddEdge(t *testing.T) {
	graph := NewGraph()

	// Test adding edge between two new nodes
	graph.AddEdge("A", "B", 5)

	if !graph.HasNode("A") {
		t.Error("AddEdge() should create node A")
	}

	if !graph.HasNode("B") {
		t.Error("AddEdge() should create node B")
	}

	// Test that edge exists in both directions (undirected graph)
	neighborsA := graph.GetNeighbors("A")
	if neighborsA[Node("B")] != 5 {
		t.Errorf("Expected edge A->B with weight 5, got %d", neighborsA[Node("B")])
	}

	neighborsB := graph.GetNeighbors("B")
	if neighborsB[Node("A")] != 5 {
		t.Errorf("Expected edge B->A with weight 5, got %d", neighborsB[Node("A")])
	}
}

func TestGraph_HasNode(t *testing.T) {
	graph := NewGraph()

	// Test non-existent node
	if graph.HasNode("A") {
		t.Error("HasNode() should return false for non-existent node")
	}

	// Test existing node
	graph.AddNode("A")
	if !graph.HasNode("A") {
		t.Error("HasNode() should return true for existing node")
	}
}

func TestGraph_GetNeighbors(t *testing.T) {
	graph := NewGraph()

	// Test neighbors of non-existent node
	neighbors := graph.GetNeighbors("A")
	if len(neighbors) != 0 {
		t.Errorf("GetNeighbors() should return empty map for non-existent node, got %d neighbors", len(neighbors))
	}

	// Test neighbors of node with no edges
	graph.AddNode("A")
	neighbors = graph.GetNeighbors("A")
	if len(neighbors) != 0 {
		t.Errorf("GetNeighbors() should return empty map for isolated node, got %d neighbors", len(neighbors))
	}

	// Test neighbors of node with edges
	graph.AddEdge("A", "B", 3)
	graph.AddEdge("A", "C", 7)

	neighbors = graph.GetNeighbors("A")
	if len(neighbors) != 2 {
		t.Errorf("Expected 2 neighbors for A, got %d", len(neighbors))
	}

	if neighbors[Node("B")] != 3 {
		t.Errorf("Expected edge A->B with weight 3, got %d", neighbors[Node("B")])
	}

	if neighbors[Node("C")] != 7 {
		t.Errorf("Expected edge A->C with weight 7, got %d", neighbors[Node("C")])
	}
}

func TestGraph_GetNodeCount(t *testing.T) {
	graph := NewGraph()

	// Test empty graph
	if graph.GetNodeCount() != 0 {
		t.Errorf("Expected 0 nodes in empty graph, got %d", graph.GetNodeCount())
	}

	// Test after adding nodes
	graph.AddNode("A")
	if graph.GetNodeCount() != 1 {
		t.Errorf("Expected 1 node, got %d", graph.GetNodeCount())
	}

	graph.AddNode("B")
	graph.AddNode("C")
	if graph.GetNodeCount() != 3 {
		t.Errorf("Expected 3 nodes, got %d", graph.GetNodeCount())
	}

	// Test that adding edges doesn't change node count if nodes already exist
	graph.AddEdge("A", "B", 5)
	if graph.GetNodeCount() != 3 {
		t.Errorf("AddEdge() should not change node count for existing nodes, got %d", graph.GetNodeCount())
	}

	// Test that adding edge with new node increases count
	graph.AddEdge("C", "D", 2)
	if graph.GetNodeCount() != 4 {
		t.Errorf("AddEdge() should add new nodes, expected 4 nodes, got %d", graph.GetNodeCount())
	}
}

func TestGraph_ComplexScenario(t *testing.T) {
	graph := NewGraph()

	// Build a more complex graph representing cities
	cities := []string{"Madrid", "Barcelona", "Valencia", "Sevilla", "Bilbao"}
	connections := []struct {
		from, to string
		distance int
	}{
		{"Madrid", "Barcelona", 621},
		{"Madrid", "Valencia", 351},
		{"Madrid", "Sevilla", 532},
		{"Barcelona", "Valencia", 349},
		{"Valencia", "Sevilla", 625},
		{"Madrid", "Bilbao", 395},
		{"Barcelona", "Bilbao", 620},
	}

	// Add all connections
	for _, conn := range connections {
		graph.AddEdge(conn.from, conn.to, conn.distance)
	}

	// Verify all cities were added
	for _, city := range cities {
		if !graph.HasNode(city) {
			t.Errorf("City %s should exist in graph", city)
		}
	}

	if graph.GetNodeCount() != len(cities) {
		t.Errorf("Expected %d cities, got %d", len(cities), graph.GetNodeCount())
	}

	// Verify specific connections
	madridNeighbors := graph.GetNeighbors("Madrid")
	if len(madridNeighbors) != 4 { // Connected to Barcelona, Valencia, Sevilla, Bilbao
		t.Errorf("Madrid should have 4 connections, got %d", len(madridNeighbors))
	}

	if madridNeighbors[Node("Barcelona")] != 621 {
		t.Errorf("Madrid-Barcelona distance should be 621, got %d", madridNeighbors[Node("Barcelona")])
	}
}

// Benchmark test for graph operations
func BenchmarkGraph_AddEdge(b *testing.B) {
	graph := NewGraph()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		graph.AddEdge("A", "B", i)
	}
}

func BenchmarkGraph_HasNode(b *testing.B) {
	graph := NewGraph()

	// Pre-populate with some nodes
	for i := 0; i < 1000; i++ {
		graph.AddNode(string(rune('A' + i%26)))
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		graph.HasNode("A")
	}
}
