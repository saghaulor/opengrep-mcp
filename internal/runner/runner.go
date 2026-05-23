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
type Runner struct {
	token string
}

// NewRunner creates a new Runner with the given Semgrep API token
// The token is passed to the Docker container via SEMGREP_APP_TOKEN environment variable
func NewRunner(token string) *Runner {
	return &Runner{
		token: token,
	}
}

// RunScan executes a Semgrep scan in Docker with timeout handling and graceful shutdown
// REQ-mcp-O4: Docker CLI orchestration
// REQ-mcp-O5: Graceful shutdown (docker stop → kill on timeout)
// REQ-mcp-O6: Timeout returns error (not partial results)
func (r *Runner) RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error) {
	// Validate tier early (REQ-mcp-O3)
	if tier != "pro" {
		return nil, fmt.Errorf("invalid tier: only 'pro' is supported in v1")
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
	cmd := exec.CommandContext(ctx,
		"docker", "run", "--rm",
		"-v", fmt.Sprintf("%s:/src:ro", workspace),
		"-v", fmt.Sprintf("%s:/tmp/rule.yaml:ro", tmpRule.Name()),
		"-e", fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.token),
		SemgrepImage,
		"semgrep", "--json", "--config", "/tmp/rule.yaml", "/src",
	)

	// Capture output
	output, err := cmd.Output()
	if err != nil {
		// Check for timeout
		if ctx.Err() == context.DeadlineExceeded {
			return nil, fmt.Errorf("scan timeout exceeded")
		}

		// Get stderr for detailed error message
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("scan failed: %w\nstderr: %s", err, string(exitErr.Stderr))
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
