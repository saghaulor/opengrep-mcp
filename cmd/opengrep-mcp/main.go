package main

import (
	"log"
	"net/http"
	"os"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/runner"
	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
	// Phase 5: Backend selection from SAST_ENGINE environment variable (per D-10)
	// Default: opengrep (open-source, free, forward-looking choice)
	// Alternatives: semgrep-pro (commercial)
	backendStr := os.Getenv("SAST_ENGINE")
	if backendStr == "" {
		backendStr = "opengrep" // Default: opengrep (open-source, free, forward-looking)
	}

	backend := config.Backend(backendStr)
	if err := backend.Validate(); err != nil {
		log.Fatalf("invalid SAST_ENGINE: %v", err)
	}

	// Read token from environment at startup (REQ-mcp-O8)
	// Token is read once and passed to all scan requests
	// Only required for Semgrep Pro backend; ignored for opengrep
	token := os.Getenv("SEMGREP_APP_TOKEN")
	if backend == config.BackendSemgrepPro && token == "" {
		log.Println("WARNING: SEMGREP_APP_TOKEN not set. Semgrep Pro scans will fail.")
	}

	// Create runner with backend config (Phase 5: backend-aware)
	runnerCfg := &config.RunnerConfig{
		Backend: backend,
		Token:   token,
	}
	r := runner.NewRunnerWithConfig(runnerCfg)

	// Create MCP server with runner context
	srv := server.NewServerWithRunner(r)

	// Register tools
	if err := server.RegisterTools(srv); err != nil {
		log.Fatalf("failed to register tools: %v", err)
	}

	// Health endpoint
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status": "ok"}`))
	})

	log.Printf("opengrep-mcp server listening on :8000 (backend: %s)", backend)
	if err := http.ListenAndServe(":8000", nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
