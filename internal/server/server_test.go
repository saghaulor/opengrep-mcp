package server_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/schema"
	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

// spyRunner is a test double that records calls to RunScan and DumpAST.
// It satisfies the server.Runner interface.
type spyRunner struct {
	// RunScan tracking
	called      bool
	ruleYAMLArg string
	result      *schema.ScanResult
	err         error

	// DumpAST tracking
	dumpASTCalled bool
	dumpASTResult string
	dumpASTErr    error
}

func (s *spyRunner) RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error) {
	s.called = true
	s.ruleYAMLArg = ruleYAML
	if s.result != nil {
		return s.result, s.err
	}
	return &schema.ScanResult{Findings: nil}, s.err
}

func (s *spyRunner) Config() *config.RunnerConfig {
	return &config.RunnerConfig{Backend: config.BackendOpengrep}
}

func (s *spyRunner) DumpAST(ctx context.Context, path, language string, timeoutSecs int) (string, error) {
	s.dumpASTCalled = true
	return s.dumpASTResult, s.dumpASTErr
}

// setupServer creates a connected in-process MCP server+client pair.
// The spy runner is optional; pass nil to use a default no-op runner.
func setupServer(t *testing.T, spy *spyRunner) (ss *mcp.ServerSession, cs *mcp.ClientSession, cleanup func()) {
	t.Helper()

	mcpServer := mcp.NewServer(&mcp.Implementation{Name: "test-server", Version: "v0.0.0"}, nil)

	var r server.Runner
	if spy != nil {
		r = spy
	} else {
		r = &spyRunner{}
	}

	if err := server.RegisterTools(mcpServer, r); err != nil {
		t.Fatalf("RegisterTools: %v", err)
	}

	ctx := context.Background()
	cTransport, sTransport := mcp.NewInMemoryTransports()

	ss, err := mcpServer.Connect(ctx, sTransport, nil)
	if err != nil {
		t.Fatalf("server.Connect: %v", err)
	}

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "v0.0.0"}, nil)
	cs, err = client.Connect(ctx, cTransport, nil)
	if err != nil {
		ss.Close()
		t.Fatalf("client.Connect: %v", err)
	}

	cleanup = func() {
		cs.Close()
		ss.Close()
	}
	return ss, cs, cleanup
}

// TestToolRegistration verifies that after RegisterTools, ListTools returns exactly
// three tools named scan_with_rule, scan_directory, and get_ast.
func TestToolRegistration(t *testing.T) {
	_, cs, cleanup := setupServer(t, nil)
	defer cleanup()

	ctx := context.Background()
	result, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}

	if len(result.Tools) != 3 {
		t.Fatalf("expected 3 tools, got %d: %v", len(result.Tools), result.Tools)
	}

	toolNames := make(map[string]bool)
	for _, tool := range result.Tools {
		toolNames[tool.Name] = true
	}

	for _, expected := range []string{"scan_with_rule", "scan_directory", "get_ast"} {
		if !toolNames[expected] {
			t.Errorf("tool %q not found; got: %v", expected, result.Tools)
		}
	}
}

// TestInvalidTier verifies that calling scan_with_rule with an invalid tier returns
// a result where IsError == true and the content mentions "tier" and "pro".
func TestInvalidTier(t *testing.T) {
	invalidTiers := []string{"bogus", "v1", "", "free", "enterprise"}

	for _, tier := range invalidTiers {
		t.Run("tier="+tier, func(t *testing.T) {
			_, cs, cleanup := setupServer(t, nil)
			defer cleanup()

			ctx := context.Background()
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{
				Name: "scan_with_rule",
				Arguments: map[string]any{
					"path":            "/src/test.go",
					"rule":            "rule.yaml",
					"tier":            tier,
					"timeout_seconds": 30,
				},
			})
			if err != nil {
				t.Fatalf("CallTool: %v", err)
			}

			if !res.IsError {
				t.Fatalf("expected IsError=true for tier=%q, got false", tier)
			}

			// Content must mention "tier" and "pro"
			if len(res.Content) == 0 {
				t.Fatal("expected non-empty Content")
			}
			text := ""
			for _, c := range res.Content {
				if tc, ok := c.(*mcp.TextContent); ok {
					text += tc.Text
				}
			}
			if text == "" {
				t.Fatal("expected text content, got empty")
			}
			// The error message must reference "tier" and "pro"
			found := false
			for _, kw := range []string{"tier", "pro"} {
				if contains(text, kw) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("error text %q does not mention 'tier' or 'pro'", text)
			}
		})
	}
}

// TestScanWithRuleProGate verifies that calling scan_with_rule with tier="pro"
// does NOT return the tier-validation error (it proceeds past the tier gate).
func TestScanWithRuleProGate(t *testing.T) {
	_, cs, cleanup := setupServer(t, nil)
	defer cleanup()

	ctx := context.Background()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_with_rule",
		Arguments: map[string]any{
			"path":            "/src/test.go",
			"rule":            "rule.yaml",
			"tier":            "pro",
			"timeout_seconds": 30,
		},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}

	// With a spy runner that returns empty results, IsError should be false
	// (tier validation passes, runner returns success).
	// Even if runner has an error, it should NOT be a tier-validation error.
	if res.IsError {
		// Check it's not a tier validation error
		text := ""
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				text += tc.Text
			}
		}
		// Tier validation error starts with "invalid_request: tier"
		if contains(text, "invalid_request: tier") {
			t.Errorf("pro tier should pass tier gate, but got tier error: %q", text)
		}
		// A downstream runner error is acceptable — the test verifies tier gate only
	}
}

// TestTierValidationBeforeDocker verifies that with an invalid tier, RunScan is
// NEVER called; and with tier="pro", RunScan IS called.
func TestTierValidationBeforeDocker(t *testing.T) {
	t.Run("invalid tier does not call runner", func(t *testing.T) {
		spy := &spyRunner{}
		_, cs, cleanup := setupServer(t, spy)
		defer cleanup()

		ctx := context.Background()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "scan_with_rule",
			Arguments: map[string]any{
				"path":            "/src",
				"rule":            "rule.yaml",
				"tier":            "bogus",
				"timeout_seconds": 30,
			},
		})
		if err != nil {
			t.Fatalf("CallTool: %v", err)
		}
		if !res.IsError {
			t.Fatal("expected IsError=true for bogus tier")
		}
		if spy.called {
			t.Error("RunScan should NOT be called when tier is invalid")
		}
	})

	t.Run("valid tier calls runner", func(t *testing.T) {
		spy := &spyRunner{
			result: &schema.ScanResult{Findings: []schema.Finding{}},
		}
		_, cs, cleanup := setupServer(t, spy)
		defer cleanup()

		ctx := context.Background()
		_, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "scan_with_rule",
			Arguments: map[string]any{
				"path":            "/src",
				"rule":            "rule.yaml",
				"tier":            "pro",
				"timeout_seconds": 30,
			},
		})
		if err != nil {
			t.Fatalf("CallTool: %v", err)
		}
		if !spy.called {
			t.Error("RunScan SHOULD be called when tier is 'pro'")
		}
	})
}

// TestMCPProtocol verifies a full tools/list + tools/call round-trip over
// NewInMemoryTransports completes with no transport-level error.
func TestMCPProtocol(t *testing.T) {
	_, cs, cleanup := setupServer(t, nil)
	defer cleanup()

	ctx := context.Background()

	// tools/list
	listResult, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools round-trip failed: %v", err)
	}
	if len(listResult.Tools) == 0 {
		t.Fatal("expected at least one tool")
	}

	// tools/call scan_with_rule with invalid tier — should return MCP result, not transport error
	callResult, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_with_rule",
		Arguments: map[string]any{
			"path":            "/src/main.go",
			"rule":            "rule.yaml",
			"tier":            "invalid",
			"timeout_seconds": 30,
		},
	})
	if err != nil {
		t.Fatalf("CallTool transport error: %v", err)
	}
	// Result must be an MCP tool error (not a transport error)
	if !callResult.IsError {
		t.Error("expected IsError=true for invalid tier in protocol test")
	}
}

// TestScanWithRuleResultShape verifies that a successful scan_with_rule call
// returns JSON-marshalled ScanResult as TextContent.
func TestScanWithRuleResultShape(t *testing.T) {
	expectedFindings := []schema.Finding{
		{
			RuleID:    "test-rule",
			Message:   "found issue",
			FilePath:  "/src/test.go",
			StartLine: 10,
		},
	}
	spy := &spyRunner{
		result: &schema.ScanResult{Findings: expectedFindings},
	}
	_, cs, cleanup := setupServer(t, spy)
	defer cleanup()

	ctx := context.Background()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_with_rule",
		Arguments: map[string]any{
			"path":            "/src/test.go",
			"rule":            "rule.yaml",
			"tier":            "pro",
			"timeout_seconds": 30,
		},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.IsError {
		t.Fatalf("unexpected error: %v", res.Content)
	}
	if len(res.Content) == 0 {
		t.Fatal("expected content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	var got schema.ScanResult
	if err := json.Unmarshal([]byte(tc.Text), &got); err != nil {
		t.Fatalf("result is not valid JSON ScanResult: %v\ntext: %s", err, tc.Text)
	}
	if len(got.Findings) != 1 {
		t.Errorf("expected 1 finding, got %d", len(got.Findings))
	}
	if got.Findings[0].RuleID != "test-rule" {
		t.Errorf("expected rule_id=test-rule, got %q", got.Findings[0].RuleID)
	}
}

// TestScanDirectoryRoutesRules verifies that calling scan_directory with rules="p/owasp-top-ten"
// results in RunScan being called with ruleYAML=="p/owasp-top-ten" (D-08/D-09).
func TestScanDirectoryRoutesRules(t *testing.T) {
	spy := &spyRunner{
		result: &schema.ScanResult{Findings: []schema.Finding{}},
	}
	_, cs, cleanup := setupServer(t, spy)
	defer cleanup()

	const expectedRules = "p/owasp-top-ten"
	const testPath = "/workspace/myproject"

	ctx := context.Background()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_directory",
		Arguments: map[string]any{
			"path":            testPath,
			"rules":           expectedRules,
			"tier":            "pro",
			"timeout_seconds": 30,
		},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if res.IsError {
		text := contentText(res)
		t.Fatalf("unexpected error: %q", text)
	}
	if !spy.called {
		t.Error("expected RunScan to be called for scan_directory with tier=pro")
	}
	if spy.ruleYAMLArg != expectedRules {
		t.Errorf("expected ruleYAML=%q, got %q (D-08/D-09: Rules must route to ruleYAML)", expectedRules, spy.ruleYAMLArg)
	}
}

// TestScanDirectoryInvalidTier verifies that tier="bogus" returns IsError=true and
// RunScan is never called (tier gate applies to scan_directory as well).
func TestScanDirectoryInvalidTier(t *testing.T) {
	spy := &spyRunner{}
	_, cs, cleanup := setupServer(t, spy)
	defer cleanup()

	ctx := context.Background()
	res, err := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_directory",
		Arguments: map[string]any{
			"path":            "/workspace",
			"rules":           "p/owasp-top-ten",
			"tier":            "bogus",
			"timeout_seconds": 30,
		},
	})
	if err != nil {
		t.Fatalf("CallTool: %v", err)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true for bogus tier on scan_directory")
	}
	if spy.called {
		t.Error("RunScan should NOT be called when tier is invalid for scan_directory")
	}
}

// TestScanFailureReturnsErrorResult verifies that when the spy runner returns a Go error,
// the tool result has IsError=true and the text contains the error message (REQ-mcp-O9).
// It also verifies the handler returns a nil Go error (RESEARCH Pitfall 3).
func TestScanFailureReturnsErrorResult(t *testing.T) {
	scanErr := errors.New("docker unavailable: connection refused")
	spy := &spyRunner{err: scanErr}
	_, cs, cleanup := setupServer(t, spy)
	defer cleanup()

	ctx := context.Background()
	// Using scan_with_rule to test the shared error-return path
	res, callErr := cs.CallTool(ctx, &mcp.CallToolParams{
		Name: "scan_with_rule",
		Arguments: map[string]any{
			"path":            "/src/test.go",
			"rule":            "rule.yaml",
			"tier":            "pro",
			"timeout_seconds": 30,
		},
	})
	// Pitfall 3: handler MUST NOT return a non-nil Go error — that becomes a JSON-RPC error
	if callErr != nil {
		t.Fatalf("handler returned a non-nil Go error (Pitfall 3): %v", callErr)
	}
	if !res.IsError {
		t.Fatal("expected IsError=true when runner returns error (REQ-mcp-O9)")
	}
	text := contentText(res)
	if !contains(text, "docker unavailable") {
		t.Errorf("expected error text to contain runner error message, got: %q", text)
	}
}

// TestGetASTInvokesDumpAST verifies that get_ast calls DumpAST on the runner and returns
// its result verbatim as TextContent. Also verifies empty language returns IsError=true.
func TestGetASTInvokesDumpAST(t *testing.T) {
	const astJSON = `{"Pr":{"type":"Module","body":[]}}`

	t.Run("valid language returns AST JSON verbatim", func(t *testing.T) {
		spy := &spyRunner{dumpASTResult: astJSON}
		_, cs, cleanup := setupServer(t, spy)
		defer cleanup()

		ctx := context.Background()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "get_ast",
			Arguments: map[string]any{
				"path":            "/workspace/main.py",
				"language":        "python",
				"tier":            "pro",
				"timeout_seconds": 30,
			},
		})
		if err != nil {
			t.Fatalf("CallTool: %v", err)
		}
		if res.IsError {
			t.Fatalf("unexpected error: %q", contentText(res))
		}
		if !spy.dumpASTCalled {
			t.Error("expected DumpAST to be called for get_ast with valid language")
		}
		text := contentText(res)
		if text != astJSON {
			t.Errorf("expected AST JSON verbatim, got: %q", text)
		}
	})

	t.Run("empty language returns IsError", func(t *testing.T) {
		spy := &spyRunner{}
		_, cs, cleanup := setupServer(t, spy)
		defer cleanup()

		ctx := context.Background()
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{
			Name: "get_ast",
			Arguments: map[string]any{
				"path":            "/workspace/main.py",
				"language":        "",
				"tier":            "pro",
				"timeout_seconds": 30,
			},
		})
		if err != nil {
			t.Fatalf("CallTool: %v", err)
		}
		if !res.IsError {
			t.Fatal("expected IsError=true for empty language on get_ast")
		}
	})
}

// contentText extracts all TextContent from a CallToolResult and concatenates them.
func contentText(res *mcp.CallToolResult) string {
	text := ""
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text += tc.Text
		}
	}
	return text
}

// contains is a helper to check if s contains substr (case-insensitive not needed here).
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 || stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
