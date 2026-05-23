package main

import (
	"log"
	"net/http"
	"os"

	"github.com/security_reviewer/opengrep-mcp/internal/runner"
	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
	// Read SEMGREP_APP_TOKEN from environment at startup (REQ-mcp-O8)
	// Token is read once and passed to all scan requests
	token := os.Getenv("SEMGREP_APP_TOKEN")
	if token == "" {
		log.Println("WARNING: SEMGREP_APP_TOKEN not set. Pro tier scans will fail.")
	}

	// Create runner with token (D-11: read token at startup)
	r := runner.NewRunner(token)

	// Create MCP server with runner context (D-12: token passed via runner to all scans)
	srv := server.NewServerWithRunner(r)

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
