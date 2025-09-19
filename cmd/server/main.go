package main

import (
	"log"
	"net/http"
	"os"

	"github.com/TheJisus28/dijkstra-pathfinder/pkg/handlers"
	"github.com/TheJisus28/dijkstra-pathfinder/pkg/middleware"
	"github.com/TheJisus28/dijkstra-pathfinder/pkg/services"
)

const (
	defaultPort = "8080"
	staticDir   = "statics"
)

func main() {
	// Get port from environment or use default
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Initialize services
	dijkstraService := services.NewDijkstraService()

	// Initialize handlers
	graphHandler := handlers.NewGraphHandler(dijkstraService)

	// Setup routes
	mux := http.NewServeMux()

	// Static file serving
	fs := http.FileServer(http.Dir(staticDir))
	mux.Handle("/", fs)

	// API routes
	mux.HandleFunc("/solve", graphHandler.SolveShortestPath)

	// Health check endpoint
	mux.HandleFunc("/health", healthCheckHandler)

	// Apply middleware
	handler := middleware.LoggingMiddleware(
		middleware.CORSMiddleware(mux),
	)

	// Start server
	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📊 Web interface available at http://localhost:%s", port)
	log.Printf("🔍 API endpoint: http://localhost:%s/solve", port)
	log.Printf("❤️  Health check: http://localhost:%s/health", port)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("❌ Server failed to start: %v", err)
	}
}

// healthCheckHandler provides a simple health check endpoint
func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{
		"status": "healthy",
		"service": "dijkstra-pathfinder",
		"version": "1.0.0"
	}`))
}
