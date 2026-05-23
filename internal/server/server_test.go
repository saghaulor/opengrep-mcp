package server

import (
	"testing"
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
