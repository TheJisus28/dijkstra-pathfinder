package models

// Node represents a node in the graph
type Node string

// Graph represents a graph using an adjacency list
type Graph struct {
	Nodes map[Node]map[Node]int `json:"nodes"`
}

// NewGraph creates a new empty graph
func NewGraph() *Graph {
	return &Graph{
		Nodes: make(map[Node]map[Node]int),
	}
}

// AddNode adds a node to the graph
func (g *Graph) AddNode(node string) {
	nodeKey := Node(node)
	if _, exists := g.Nodes[nodeKey]; !exists {
		g.Nodes[nodeKey] = make(map[Node]int)
	}
}

// AddEdge adds an edge between two nodes with a given weight
// Creates an undirected graph by adding the edge in both directions
func (g *Graph) AddEdge(from, to string, weight int) {
	g.AddNode(from)
	g.AddNode(to)

	fromNode := Node(from)
	toNode := Node(to)

	g.Nodes[fromNode][toNode] = weight
	g.Nodes[toNode][fromNode] = weight // Undirected graph
}

// HasNode checks if a node exists in the graph
func (g *Graph) HasNode(node string) bool {
	_, exists := g.Nodes[Node(node)]
	return exists
}

// GetNeighbors returns all neighbors of a given node
func (g *Graph) GetNeighbors(node string) map[Node]int {
	if neighbors, exists := g.Nodes[Node(node)]; exists {
		return neighbors
	}
	return make(map[Node]int)
}

// GetNodeCount returns the number of nodes in the graph
func (g *Graph) GetNodeCount() int {
	return len(g.Nodes)
}
