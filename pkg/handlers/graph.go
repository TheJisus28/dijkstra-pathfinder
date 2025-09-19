package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/TheJisus28/dijkstra-pathfinder/pkg/models"
	"github.com/TheJisus28/dijkstra-pathfinder/pkg/services"
)

// GraphHandler handles HTTP requests related to graph operations
type GraphHandler struct {
	dijkstraService *services.DijkstraService
}

// NewGraphHandler creates a new instance of GraphHandler
func NewGraphHandler(dijkstraService *services.DijkstraService) *GraphHandler {
	return &GraphHandler{
		dijkstraService: dijkstraService,
	}
}

// SolveShortestPath handles POST /solve requests to find the shortest path
func (h *GraphHandler) SolveShortestPath(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Content-Type", "application/json")

	// Handle preflight OPTIONS request
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Validate HTTP method
	if r.Method != http.MethodPost {
		h.sendErrorResponse(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req models.PathRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request data
	if err := h.validateRequest(&req); err != nil {
		h.sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Build graph from request data
	graph := h.buildGraph(&req)

	// Validate nodes exist in graph
	startNode := models.Node(strings.TrimSpace(req.StartNode))
	endNode := models.Node(strings.TrimSpace(req.EndNode))

	if err := h.dijkstraService.ValidatePath(graph, string(startNode), string(endNode)); err != nil {
		h.sendErrorResponse(w, err.Error(), http.StatusBadRequest)
		return
	}

	// Find shortest path
	distances, previous := h.dijkstraService.FindShortestPath(graph, startNode)
	path := h.dijkstraService.ReconstructPath(previous, startNode, endNode)

	// Prepare response
	response := models.PathResponse{
		Path:     path,
		Distance: distances[endNode],
		Success:  len(path) > 0,
	}

	if len(path) == 0 {
		response.Message = "No path found between the specified nodes"
	} else {
		response.Message = fmt.Sprintf("Shortest path found with distance %d", distances[endNode])
	}

	// Send response
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// validateRequest validates the incoming request data
func (h *GraphHandler) validateRequest(req *models.PathRequest) error {
	if len(req.Nodes) < 2 {
		return fmt.Errorf("at least 2 nodes are required")
	}

	if len(req.Edges) < 1 {
		return fmt.Errorf("at least 1 edge is required")
	}

	if strings.TrimSpace(req.StartNode) == "" {
		return fmt.Errorf("start node is required")
	}

	if strings.TrimSpace(req.EndNode) == "" {
		return fmt.Errorf("end node is required")
	}

	// Validate that start and end nodes exist in the nodes list
	nodeExists := func(target string, nodes []string) bool {
		for _, node := range nodes {
			if strings.TrimSpace(node) == strings.TrimSpace(target) {
				return true
			}
		}
		return false
	}

	if !nodeExists(req.StartNode, req.Nodes) {
		return fmt.Errorf("start node '%s' not found in nodes list", req.StartNode)
	}

	if !nodeExists(req.EndNode, req.Nodes) {
		return fmt.Errorf("end node '%s' not found in nodes list", req.EndNode)
	}

	// Validate edges
	for i, edge := range req.Edges {
		if strings.TrimSpace(edge.From) == "" {
			return fmt.Errorf("edge %d: 'from' node is required", i+1)
		}
		if strings.TrimSpace(edge.To) == "" {
			return fmt.Errorf("edge %d: 'to' node is required", i+1)
		}
		if edge.Distance <= 0 {
			return fmt.Errorf("edge %d: distance must be greater than 0", i+1)
		}
		if !nodeExists(edge.From, req.Nodes) {
			return fmt.Errorf("edge %d: 'from' node '%s' not found in nodes list", i+1, edge.From)
		}
		if !nodeExists(edge.To, req.Nodes) {
			return fmt.Errorf("edge %d: 'to' node '%s' not found in nodes list", i+1, edge.To)
		}
	}

	return nil
}

// buildGraph constructs a graph from the request data
func (h *GraphHandler) buildGraph(req *models.PathRequest) *models.Graph {
	graph := models.NewGraph()

	// Add all nodes
	for _, node := range req.Nodes {
		graph.AddNode(strings.TrimSpace(node))
	}

	// Add all edges
	for _, edge := range req.Edges {
		fromNode := strings.TrimSpace(edge.From)
		toNode := strings.TrimSpace(edge.To)
		weight := int(edge.Distance)
		graph.AddEdge(fromNode, toNode, weight)
	}

	return graph
}

// sendErrorResponse sends a standardized error response
func (h *GraphHandler) sendErrorResponse(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	errorResponse := models.ErrorResponse{
		Error:   http.StatusText(statusCode),
		Message: message,
		Code:    statusCode,
	}

	json.NewEncoder(w).Encode(errorResponse)
}
