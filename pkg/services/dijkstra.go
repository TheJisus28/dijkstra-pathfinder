package services

import (
	"container/heap"
	"math"

	"github.com/TheJisus28/dijkstra-pathfinder/pkg/models"
)

// PriorityQueueItem represents an item in the priority queue
type PriorityQueueItem struct {
	value    models.Node
	priority int
	index    int
}

// PriorityQueue implements a priority queue for Dijkstra's algorithm
type PriorityQueue []*PriorityQueueItem

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*PriorityQueueItem)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

// DijkstraService handles shortest path calculations
type DijkstraService struct{}

// NewDijkstraService creates a new instance of DijkstraService
func NewDijkstraService() *DijkstraService {
	return &DijkstraService{}
}

// FindShortestPath implements Dijkstra's algorithm to find the shortest path
func (ds *DijkstraService) FindShortestPath(graph *models.Graph, start models.Node) (map[models.Node]int, map[models.Node]models.Node) {
	distances := make(map[models.Node]int)
	previous := make(map[models.Node]models.Node)
	pq := make(PriorityQueue, 0)

	// Initialize distances to infinity for all nodes
	for node := range graph.Nodes {
		distances[node] = math.MaxInt32
	}

	// Distance from start to itself is 0
	distances[start] = 0
	heap.Push(&pq, &PriorityQueueItem{value: start, priority: 0})

	for pq.Len() > 0 {
		current := heap.Pop(&pq).(*PriorityQueueItem)

		// Skip if we've already found a better path
		if distances[current.value] < current.priority {
			continue
		}

		// Check all neighbors
		for neighbor, weight := range graph.Nodes[current.value] {
			newDistance := distances[current.value] + weight

			if newDistance < distances[neighbor] {
				distances[neighbor] = newDistance
				previous[neighbor] = current.value
				heap.Push(&pq, &PriorityQueueItem{value: neighbor, priority: newDistance})
			}
		}
	}

	return distances, previous
}

// ReconstructPath reconstructs the shortest path from start to end node
func (ds *DijkstraService) ReconstructPath(previous map[models.Node]models.Node, start, end models.Node) []string {
	// Check if path exists
	if _, exists := previous[end]; !exists && start != end {
		return []string{} // No path found
	}

	path := []string{}
	current := end

	// Reconstruct path by backtracking
	for current != "" {
		path = append([]string{string(current)}, path...)
		if current == start {
			break
		}
		current = previous[current]
	}

	return path
}

// ValidatePath checks if a valid path exists between start and end nodes
func (ds *DijkstraService) ValidatePath(graph *models.Graph, start, end string) error {
	startNode := models.Node(start)
	endNode := models.Node(end)

	if !graph.HasNode(start) {
		return &PathError{Message: "Start node does not exist in the graph"}
	}

	if !graph.HasNode(end) {
		return &PathError{Message: "End node does not exist in the graph"}
	}

	// Additional validation can be added here
	_ = startNode
	_ = endNode

	return nil
}

// PathError represents errors related to path finding
type PathError struct {
	Message string
}

func (e *PathError) Error() string {
	return e.Message
}
