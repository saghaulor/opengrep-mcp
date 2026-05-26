// Package runner provides token-leak capture tests (REQ-mcp-O12).
// This file is separate from runner_test.go to allow editing without touching the existing test file.
package runner

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
)

// TestTokenNotInOutput verifies the sentinel token never appears in captured stdout,
// stderr, or error text during a RunScan invocation (REQ-mcp-O12).
//
// The scan may fail (Docker not running, image unavailable) — that is acceptable.
// The assertion is only that the sentinel substring never escapes to the process streams.
func TestTokenNotInOutput(t *testing.T) {
	const sentinel = "SENTINEL-TOKEN-DO-NOT-LEAK-04"

	cfg := &config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   sentinel,
	}
	r := NewRunnerWithConfig(cfg)

	// Create a temp workspace with a minimal file so the scan invocation is real.
	workspace := t.TempDir()
	testFile := workspace + "/main.go"
	if err := os.WriteFile(testFile, []byte("package main\n"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	// --- Capture os.Stdout ---
	origStdout := os.Stdout
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create stdout pipe: %v", err)
	}
	os.Stdout = stdoutW

	// --- Capture os.Stderr ---
	origStderr := os.Stderr
	stderrR, stderrW, err := os.Pipe()
	if err != nil {
		// Restore stdout before failing.
		stdoutW.Close()
		os.Stdout = origStdout
		t.Fatalf("failed to create stderr pipe: %v", err)
	}
	os.Stderr = stderrW

	// Restore both streams even if RunScan panics.
	defer func() {
		os.Stdout = origStdout
		os.Stderr = origStderr
	}()

	// Run the scan inside a short context. Failure is fine; leak is not.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	const ruleYAML = "rules: []"
	_, scanErr := r.RunScan(ctx, workspace, ruleYAML, "pro", 5)

	// Close write ends so the readers return EOF.
	stdoutW.Close()
	stderrW.Close()
	// Restore the originals immediately after closing the write ends.
	os.Stdout = origStdout
	os.Stderr = origStderr

	// Read captured bytes.
	capturedStdout, readErr := io.ReadAll(stdoutR)
	if readErr != nil {
		t.Fatalf("failed to read captured stdout: %v", readErr)
	}
	stdoutR.Close()

	capturedStderr, readErr := io.ReadAll(stderrR)
	if readErr != nil {
		t.Fatalf("failed to read captured stderr: %v", readErr)
	}
	stderrR.Close()

	// --- Assertions ---
	if strings.Contains(string(capturedStdout), sentinel) {
		t.Errorf("sentinel token leaked to stdout: %s", string(capturedStdout))
	}

	if strings.Contains(string(capturedStderr), sentinel) {
		t.Errorf("sentinel token leaked to stderr: %s", string(capturedStderr))
	}

	if scanErr != nil && strings.Contains(scanErr.Error(), sentinel) {
		t.Errorf("sentinel token leaked in error message: %v", scanErr)
	}
}
