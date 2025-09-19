package services

import (
	"reflect"
	"testing"

	"github.com/TheJisus28/dijkstra-pathfinder/pkg/models"
)

func TestDijkstraService_FindShortestPath(t *testing.T) {
	service := NewDijkstraService()

	tests := []struct {
		name     string
		graph    *models.Graph
		start    models.Node
		expected map[models.Node]int
	}{
		{
			name: "Simple linear graph",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 5)
				g.AddEdge("B", "C", 3)
				return g
			}(),
			start: "A",
			expected: map[models.Node]int{
				"A": 0,
				"B": 5,
				"C": 8,
			},
		},
		{
			name: "Triangle graph with shortest path through intermediate node",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 4)
				g.AddEdge("B", "C", 2)
				g.AddEdge("A", "C", 10)
				return g
			}(),
			start: "A",
			expected: map[models.Node]int{
				"A": 0,
				"B": 4,
				"C": 6, // A->B->C (4+2=6) is better than A->C (10)
			},
		},
		{
			name: "Single node graph",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddNode("A")
				return g
			}(),
			start: "A",
			expected: map[models.Node]int{
				"A": 0,
			},
		},
		{
			name: "Complex graph with multiple paths",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 2)
				g.AddEdge("A", "C", 4)
				g.AddEdge("B", "C", 1)
				g.AddEdge("B", "D", 7)
				g.AddEdge("C", "D", 3)
				return g
			}(),
			start: "A",
			expected: map[models.Node]int{
				"A": 0,
				"B": 2,
				"C": 3, // A->B->C (2+1=3) is better than A->C (4)
				"D": 6, // A->B->C->D (2+1+3=6) is better than A->B->D (2+7=9)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			distances, _ := service.FindShortestPath(tt.graph, tt.start)

			if !reflect.DeepEqual(distances, tt.expected) {
				t.Errorf("FindShortestPath() = %v, expected %v", distances, tt.expected)
			}
		})
	}
}

func TestDijkstraService_ReconstructPath(t *testing.T) {
	service := NewDijkstraService()

	tests := []struct {
		name     string
		graph    *models.Graph
		start    models.Node
		end      models.Node
		expected []string
	}{
		{
			name: "Direct path",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 5)
				return g
			}(),
			start:    "A",
			end:      "B",
			expected: []string{"A", "B"},
		},
		{
			name: "Path through intermediate node",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 2)
				g.AddEdge("B", "C", 3)
				g.AddEdge("A", "C", 10) // Direct path is longer
				return g
			}(),
			start:    "A",
			end:      "C",
			expected: []string{"A", "B", "C"},
		},
		{
			name: "Same start and end node",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddNode("A")
				return g
			}(),
			start:    "A",
			end:      "A",
			expected: []string{"A"},
		},
		{
			name: "No path exists",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddNode("A")
				g.AddNode("B") // B is isolated
				return g
			}(),
			start:    "A",
			end:      "B",
			expected: []string{}, // No path
		},
		{
			name: "Complex path selection",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 1)
				g.AddEdge("A", "C", 4)
				g.AddEdge("B", "C", 2)
				g.AddEdge("B", "D", 5)
				g.AddEdge("C", "D", 1)
				return g
			}(),
			start:    "A",
			end:      "D",
			expected: []string{"A", "B", "C", "D"}, // A->B->C->D (1+2+1=4) vs A->B->D (1+5=6)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, previous := service.FindShortestPath(tt.graph, tt.start)
			result := service.ReconstructPath(previous, tt.start, tt.end)

			if !reflect.DeepEqual(result, tt.expected) {
				t.Errorf("ReconstructPath() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

func TestDijkstraService_ValidatePath(t *testing.T) {
	service := NewDijkstraService()

	tests := []struct {
		name      string
		graph     *models.Graph
		start     string
		end       string
		wantError bool
	}{
		{
			name: "Valid nodes",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddEdge("A", "B", 5)
				return g
			}(),
			start:     "A",
			end:       "B",
			wantError: false,
		},
		{
			name: "Start node doesn't exist",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddNode("B")
				return g
			}(),
			start:     "A",
			end:       "B",
			wantError: true,
		},
		{
			name: "End node doesn't exist",
			graph: func() *models.Graph {
				g := models.NewGraph()
				g.AddNode("A")
				return g
			}(),
			start:     "A",
			end:       "B",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := service.ValidatePath(tt.graph, tt.start, tt.end)
			if (err != nil) != tt.wantError {
				t.Errorf("ValidatePath() error = %v, wantError %v", err, tt.wantError)
			}
		})
	}
}

// Benchmark test for performance
func BenchmarkDijkstraService_FindShortestPath(b *testing.B) {
	service := NewDijkstraService()

	// Create a larger graph for benchmarking
	graph := models.NewGraph()
	for i := 0; i < 100; i++ {
		for j := i + 1; j < 100; j++ {
			if j-i <= 3 { // Connect to next 3 nodes
				graph.AddEdge(string(rune('A'+i)), string(rune('A'+j)), j-i)
			}
		}
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.FindShortestPath(graph, "A")
	}
}
