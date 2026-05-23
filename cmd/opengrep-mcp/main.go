package main

import (
	"log"
	"net/http"

	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
	// Create MCP server
	srv := server.NewServer()

	// Register tools
	if err := server.RegisterTools(srv); err != nil {
		log.Fatalf("failed to register tools: %v", err)
	}

	// Simple HTTP server for now (Gofr integration in phase 4b)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	log.Println("opengrep-mcp server listening on :8000")
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
