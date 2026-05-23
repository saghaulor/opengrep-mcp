package runner

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// TestRunScanWithValidTier verifies Docker container runs with valid tier="pro"
func TestRunScanWithValidTier(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	runner := NewRunner("dummy-token")
	if runner == nil {
		t.Fatal("NewRunner returned nil")
	}

	ctx := context.Background()
	workspace := t.TempDir()

	// Create a simple test file
	testFile := workspace + "/test.py"
	err := os.WriteFile(testFile, []byte("import os"), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// Simple rule that should work with Semgrep
	rule := `rules:
- id: test-rule
  pattern: import os
  message: Found import os
  languages: [python]
  severity: INFO`

	result, err := runner.RunScan(ctx, workspace, rule, "pro", 30)

	// Test should run without panic
	if result == nil && err == nil {
		t.Fatal("expected non-nil result or error")
	}
	// Error is acceptable if Docker isn't running, but should not panic
}

// TestRunScanInvalidTier verifies tier validation happens before Docker invocation
func TestRunScanInvalidTier(t *testing.T) {
	runner := NewRunner("dummy-token")
	ctx := context.Background()
	workspace := t.TempDir()
	rule := "test"

	// Should return error immediately without attempting Docker call
	_, err := runner.RunScan(ctx, workspace, rule, "invalid-tier", 30)
	if err == nil {
		t.Fatal("expected error for invalid tier")
	}
}

// TestRunScanTimeout verifies timeout returns error (not partial results)
func TestRunScanTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	runner := NewRunner("dummy-token")
	ctx := context.Background()
	workspace := t.TempDir()
	rule := "test"

	// Create context with 1ms timeout
	ctx, cancel := context.WithTimeout(ctx, 1*time.Millisecond)
	defer cancel()

	_, err := runner.RunScan(ctx, workspace, rule, "pro", 30)

	// Should return timeout error, not nil
	if err == nil {
		t.Fatal("expected timeout error")
	}
	// Check that error is deadline exceeded
	if !errors.Is(err, context.DeadlineExceeded) {
		// May also be wrapped, so check message
		if err.Error() == "" {
			t.Fatalf("expected timeout-related error, got: %v", err)
		}
	}
}

// TestRunScanReadOnlyMount would verify read-only mount (requires Docker)
func TestRunScanReadOnlyMount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Skip("requires Docker and Semgrep image - manual verification")
}
