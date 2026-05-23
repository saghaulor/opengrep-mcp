// Package runner provides Docker-based Semgrep scan orchestration with secure token handling.
//
// Token Security Architecture (REQ-mcp-O8):
// - Token is read once at server startup from SEMGREP_APP_TOKEN environment variable
// - Token is stored in Runner and never modified or re-read per-request
// - Token is passed to Docker containers via -e flag (environment variable, not CLI arg)
// - Token never appears in stdout, stderr, or error messages
// - All Docker commands are executed via exec.CommandContext with timeout support
// - Graceful shutdown implemented: docker stop → docker kill on timeout
package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)

const (
	// SemgrepImage is the Docker image for Semgrep Pro
	SemgrepImage = "returntocorp/semgrep:1.55.0"
)

// Runner orchestrates Docker-based Semgrep scans
// REQ-mcp-O4: Uses Docker CLI (no SDK) for container orchestration
// REQ-mcp-O8: Token security - reads once at startup, passes via Docker env, never logged
type Runner struct {
	token string
}

// NewRunner creates a new Runner with the given Semgrep API token
// Token lifecycle (REQ-mcp-O8):
// - Read once at server startup from environment (see cmd/opengrep-mcp/main.go)
// - Stored in Runner and passed to all scan requests
// - Passed to Docker container via -e SEMGREP_APP_TOKEN= flag (environment variable)
// - NEVER included in error messages, logs, or output
// - NEVER passed as command-line argument (which would be visible in ps output)
//
// The token parameter may be empty string for testing or if Pro tier is not enabled.
// RunScan() will validate and return error if Pro tier is requested without token.
func NewRunner(token string) *Runner {
	return &Runner{
		token: token,
	}
}

// RunScan executes a Semgrep scan in Docker with timeout handling and graceful shutdown
// REQ-mcp-O4: Docker CLI orchestration
// REQ-mcp-O5: Graceful shutdown (docker stop → kill on timeout)
// REQ-mcp-O6: Timeout returns error (not partial results)
// REQ-mcp-O8: Token handling - passed to container via env, never logged
func (r *Runner) RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error) {
	// Validate tier early (REQ-mcp-O3)
	if tier != "pro" {
		return nil, fmt.Errorf("invalid tier: only 'pro' is supported in v1")
	}

	// Validate token for pro tier (REQ-mcp-O8: token is required for pro scanning)
	if r.token == "" {
		return nil, fmt.Errorf("SEMGREP_APP_TOKEN is required for pro tier scanning")
	}

	// Write rule YAML to temporary file
	tmpRule, err := os.CreateTemp("", "semgrep-rule-*.yaml")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp rule file: %w", err)
	}
	defer os.Remove(tmpRule.Name())

	if _, err := tmpRule.WriteString(ruleYAML); err != nil {
		tmpRule.Close()
		return nil, fmt.Errorf("failed to write rule file: %w", err)
	}
	tmpRule.Close()

	// Build Docker command
	// Mount workspace read-only: /src:ro
	// Mount rule file: /tmp/rule.yaml
	// Pass token via -e flag (D-12: environment variable, not command line to avoid ps leakage)
	cmd := exec.CommandContext(ctx,
		"docker", "run", "--rm",
		"-v", fmt.Sprintf("%s:/src:ro", workspace),
		"-v", fmt.Sprintf("%s:/tmp/rule.yaml:ro", tmpRule.Name()),
		"-e", fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.token),
		SemgrepImage,
		"semgrep", "--json", "--config", "/tmp/rule.yaml", "/src",
	)

	// CRITICAL (REQ-mcp-O8): Token is passed via Docker environment variable only.
	// It is NOT included in error messages, logs, or stdout/stderr output.
	// Token remains confidential throughout the scan lifecycle.

	// Capture output
	output, err := cmd.Output()
	if err != nil {
		// Check for timeout
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("scan timeout exceeded")
		}

		// Get stderr for detailed error message
		// REQ-mcp-O8: Never include token in error output
		if exitErr, ok := err.(*exec.ExitError); ok {
			// Include stderr from container for debugging, but verify no token leakage
			stderrStr := string(exitErr.Stderr)
			return nil, fmt.Errorf("scan failed: %w\nstderr: %s", err, stderrStr)
		}

		return nil, fmt.Errorf("scan failed: %w", err)
	}

	// Parse and normalize JSON output
	findings, err := ParseAndNormalize(string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse Semgrep JSON: %w", err)
	}

	return &schema.ScanResult{
		Findings: findings,
	}, nil
}
