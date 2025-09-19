package models

// PathRequest represents the request payload for finding shortest path
type PathRequest struct {
	StartNode string     `json:"start" validate:"required"`
	EndNode   string     `json:"end" validate:"required"`
	Nodes     []string   `json:"nodes" validate:"required,min=2"`
	Edges     []EdgeData `json:"edges" validate:"required,min=1"`
}

// EdgeData represents an edge between two nodes
type EdgeData struct {
	From     string  `json:"from" validate:"required"`
	To       string  `json:"to" validate:"required"`
	Distance float64 `json:"distance" validate:"required,gt=0"`
}

// PathResponse represents the response payload with the shortest path
type PathResponse struct {
	Path     []string `json:"path"`
	Distance int      `json:"distance"`
	Success  bool     `json:"success"`
	Message  string   `json:"message,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}
