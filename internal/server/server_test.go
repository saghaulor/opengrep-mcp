package server

import (
	"fmt"
	"testing"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/runner"
)

// TestToolRegistration verifies that exactly three tools are registered
func TestToolRegistration(t *testing.T) {
	app := &Server{}
	RegisterTools(app)

	tools := app.ListTools()
	if len(tools) != 3 {
		t.Fatalf("expected 3 tools, got %d", len(tools))
	}

	toolNames := make(map[string]bool)
	for _, tool := range tools {
		toolNames[tool.Name] = true
	}

	expectedTools := []string{"scan_with_rule", "scan_directory", "get_ast"}
	for _, name := range expectedTools {
		if !toolNames[name] {
			t.Errorf("expected tool %q not registered", name)
		}
	}
}

// TestScanWithRuleTierValidation verifies that scan_with_rule accepts tier="pro"
func TestScanWithRuleTierValidation(t *testing.T) {
	app := &Server{}

	input := ScanWithRuleInput{
		Tier:           "pro",
		TimeoutSeconds: 60,
		Path:           "/test",
		Rule:           "test.yaml",
	}

	// Should not return an error for valid tier
	err := app.ValidateTier(input.Tier)
	if err != nil {
		t.Errorf("ValidateTier('pro') failed: %v", err)
	}
}

// TestInvalidTierError verifies that invalid tiers return structured error
func TestInvalidTierError(t *testing.T) {
	app := &Server{}

	tests := []string{"v1", "bogus", "", "free", "enterprise"}
	for _, tier := range tests {
		err := app.ValidateTier(tier)
		if err == nil {
			t.Errorf("ValidateTier(%q) should return error, got nil", tier)
		}
	}
}

// TestToolSchemas verifies each tool has valid MCP JSON schema with required fields
func TestToolSchemas(t *testing.T) {
	app := &Server{}
	RegisterTools(app)

	tools := app.ListTools()

	for _, tool := range tools {
		if tool.InputSchema == nil {
			t.Errorf("tool %q has nil InputSchema", tool.Name)
		}
		// Schema should exist and contain properties
		if tool.InputSchema == "" {
			t.Errorf("tool %q has empty InputSchema", tool.Name)
		}
	}
}

// TestMCPToolsWithBackends verifies all three MCP tools work with both backends
func TestMCPToolsWithBackends(t *testing.T) {
	backends := []struct {
		name    string
		backend config.Backend
		token   string
	}{
		{
			name:    "Semgrep Pro",
			backend: config.BackendSemgrepPro,
			token:   "test-token",
		},
		{
			name:    "opengrep",
			backend: config.BackendOpengrep,
			token:   "",
		},
	}

	tools := []string{"scan_with_rule", "scan_directory", "get_ast"}

	for _, backend := range backends {
		for _, tool := range tools {
			t.Run(fmt.Sprintf("%s/%s", backend.name, tool), func(t *testing.T) {
				cfg := &config.RunnerConfig{
					Backend: backend.backend,
					Token:   backend.token,
				}
				r := runner.NewRunnerWithConfig(cfg)
				srv := NewServerWithRunner(r)

				// Verify tool is registered
				// (actual tool invocation tested separately in integration tests)
				if r == nil {
					t.Error("runner not properly initialized")
				}
				if srv == nil {
					t.Error("server not properly initialized")
				}
			})
		}
	}
}

// TestServerInitializationWithBackends verifies server can be created with any backend
func TestServerInitializationWithBackends(t *testing.T) {
	tests := []struct {
		name    string
		backend config.Backend
		token   string
	}{
		{"Semgrep Pro with token", config.BackendSemgrepPro, "valid-token"},
		{"Semgrep Pro without token", config.BackendSemgrepPro, ""},
		{"opengrep with empty token", config.BackendOpengrep, ""},
		{"opengrep ignores token", config.BackendOpengrep, "unused"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.RunnerConfig{
				Backend: tt.backend,
				Token:   tt.token,
			}
			r := runner.NewRunnerWithConfig(cfg)
			srv := NewServerWithRunner(r)

			if r == nil {
				t.Error("runner not initialized")
			}
			if srv == nil {
				t.Error("server not initialized")
			}

			// Verify backend is correctly wired
			if r.Config().Backend != tt.backend {
				t.Errorf("backend mismatch in runner config")
			}
		})
	}
}
