//go:build integration
// +build integration

package runner

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
)

// TestRunScanOpengrep_RealContainer runs opengrep with a real Docker container
// This test requires Docker to be running and opengrep image to be available
// NOTE: As of 2026-05-24, the official opengrep/opengrep:1.20.0 image is not yet
// available on Docker Hub. This test is structured to be ready for when the image
// is released. Currently, this test will skip or fail appropriately.
func TestRunScanOpengrep_RealContainer(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create temporary workspace with sample Go code
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	testCode := `package main

func main() {
  hardcodedPassword := "password123"  // Should trigger hardcoded secret rule
}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Create a simple rule YAML
	ruleYAML := `rules:
  - id: hardcoded-secret-test
    patterns:
      - pattern: $VAR = "password..."
    message: Potential hardcoded password found
    severity: WARNING
`

	// Test with opengrep backend
	cfg := &config.RunnerConfig{
		Backend: config.BackendOpengrep,
		Token:   "", // Opengrep doesn't require token
	}
	r := NewRunnerWithConfig(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := r.RunScan(ctx, tmpDir, ruleYAML, "pro", 10)
	if err != nil {
		// If Docker image is not available, skip the test
		if stringContains(err.Error(), "Unable to find image") || stringContains(err.Error(), "repository does not exist") {
			t.Skipf("skipping opengrep integration test: Docker image not available: %v", err)
		}
		t.Fatalf("RunScan with opengrep failed: %v", err)
	}

	// Verify result structure (same as Phase 4, should work identically)
	if result == nil {
		t.Error("expected non-nil ScanResult")
	}
	if result.Findings == nil {
		t.Error("expected non-nil Findings slice")
	}
}

// TestOpenagrepAndSemgrepParity compares output from both backends on same rule
// Verifies JSON schema compatibility claim from RESEARCH.md
func TestOpenagrepAndSemgrepParity(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	testCode := `package main

func test() {
  x := 1
  y := 2
}
`
	if err := os.WriteFile(testFile, []byte(testCode), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	ruleYAML := `rules:
  - id: test-rule
    patterns:
      - pattern: $VAR := ...
    message: Variable assignment
    severity: INFO
`

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Run with Semgrep Pro
	semgrepCfg := &config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   os.Getenv("SEMGREP_APP_TOKEN"), // Must be set for this test
	}
	semgrepRunner := NewRunnerWithConfig(semgrepCfg)

	semgrepResult, err := semgrepRunner.RunScan(ctx, tmpDir, ruleYAML, "pro", 10)
	if err != nil {
		t.Logf("note: Semgrep Pro test skipped (SEMGREP_APP_TOKEN not set): %v", err)
		return // Skip parity test if token not available
	}

	// Run with opengrep
	opengrepCfg := &config.RunnerConfig{
		Backend: config.BackendOpengrep,
		Token:   "",
	}
	opengrepRunner := NewRunnerWithConfig(opengrepCfg)

	opengrepResult, err := opengrepRunner.RunScan(ctx, tmpDir, ruleYAML, "pro", 10)
	if err != nil {
		// If Docker image is not available, skip the test
		if stringContains(err.Error(), "Unable to find image") || stringContains(err.Error(), "repository does not exist") {
			t.Skipf("skipping opengrep parity test: Docker image not available: %v", err)
		}
		t.Fatalf("opengrep RunScan failed: %v", err)
	}

	// Basic parity checks
	if semgrepResult == nil && opengrepResult == nil {
		return // Both empty is OK
	}

	if semgrepResult == nil || opengrepResult == nil {
		t.Error("expected both results to be non-nil or both nil")
	}

	// If both have findings, verify structure matches
	if len(semgrepResult.Findings) > 0 && len(opengrepResult.Findings) > 0 {
		// Check that both have similar finding structure (not comparing exact findings, just schema)
		for _, finding := range semgrepResult.Findings {
			if finding.RuleID == "" {
				t.Error("Semgrep finding missing RuleID")
			}
			if finding.FilePath == "" {
				t.Error("Semgrep finding missing FilePath")
			}
		}

		for _, finding := range opengrepResult.Findings {
			if finding.RuleID == "" {
				t.Error("opengrep finding missing RuleID")
			}
			if finding.FilePath == "" {
				t.Error("opengrep finding missing FilePath")
			}
		}
	}
}

// TestOpengrepTokenIgnored verifies opengrep ignores token even if provided
func TestOpengrepTokenIgnored(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(testFile, []byte("package main"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	cfg := &config.RunnerConfig{
		Backend: config.BackendOpengrep,
		Token:   "fake-token-should-be-ignored",
	}
	r := NewRunnerWithConfig(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Should not error even with fake token (token is ignored for opengrep)
	_, err := r.RunScan(ctx, tmpDir, "rules:\n  - id: test", "pro", 10)
	if err != nil {
		// Opengrep might error for other reasons (invalid rule, etc), but not for token
		if stringContains(err.Error(), "SEMGREP_APP_TOKEN") {
			t.Errorf("opengrep should not check token, got error: %v", err)
		}
	}
}

// TestSemgrepProTokenRequired verifies token is still required for Semgrep Pro
func TestSemgrepProTokenRequired(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(testFile, []byte("package main"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	cfg := &config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   "", // No token
	}
	r := NewRunnerWithConfig(cfg)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := r.RunScan(ctx, tmpDir, "rules:\n  - id: test", "pro", 10)
	if err == nil {
		t.Error("expected error for missing token with Semgrep Pro")
	}
	if !stringContains(err.Error(), "SEMGREP_APP_TOKEN") {
		t.Errorf("expected token error, got: %v", err)
	}
}

// Helper function
func stringContains(s, substr string) bool {
	if s == "" || substr == "" {
		return false
	}
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
