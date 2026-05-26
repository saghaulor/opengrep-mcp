package main

import (
	"context"
	"log"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/runner"
	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
	// T-04-02: Route all log output to stderr — stdout is the MCP JSON-RPC wire protocol.
	// This must be the FIRST statement to prevent any stray log output from corrupting
	// the MCP wire before log.SetOutput is called. (RESEARCH Pitfall 1)
	log.SetOutput(os.Stderr)

	// Backend selection from SAST_ENGINE env var (Phase 5, D-18).
	// Default: opengrep (open-source, forward-looking).
	backendStr := os.Getenv("SAST_ENGINE")
	if backendStr == "" {
		backendStr = "opengrep"
	}
	backend := config.Backend(backendStr)
	if err := backend.Validate(); err != nil {
		log.Fatalf("invalid SAST_ENGINE: %v", err)
	}

	// Read token from environment at startup (REQ-mcp-O10).
	// Token is never re-read per-request; stored immutably in RunnerConfig.
	token := os.Getenv("SEMGREP_APP_TOKEN")
	if backend == config.BackendSemgrepPro && token == "" {
		log.Println("WARNING: SEMGREP_APP_TOKEN not set for semgrep-pro backend")
	}

	r := runner.NewRunnerWithConfig(&config.RunnerConfig{
		Backend: backend,
		Token:   token,
	})

	mcpServer := mcp.NewServer(&mcp.Implementation{Name: "opengrep-mcp", Version: "v1.0.0"}, nil)
	if err := server.RegisterTools(mcpServer, r); err != nil {
		log.Fatal(err)
	}

	// Run MCP server over stdio transport (D-03: Claude spawns this binary as a subprocess).
	// StdioTransport reads JSON-RPC from os.Stdin and writes to os.Stdout.
	if err := mcpServer.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		log.Fatal(err)
	}
}
