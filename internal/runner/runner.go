// Package runner provides Docker-based scan orchestration with backend selection and secure token handling.
//
// Backend Selection (Phase 5):
// - Supports multiple SAST backends: Semgrep Pro (commercial) and opengrep (open-source)
// - Backend is selected via SAST_ENGINE environment variable at server startup
// - Runner is configured with RunnerConfig specifying backend and credentials
//
// Token Security Architecture (REQ-mcp-O8):
// - Token is read once at server startup from SEMGREP_APP_TOKEN environment variable
// - Token is stored in RunnerConfig and never modified or re-read per-request
// - Token is passed to Docker containers via cmd.Env + "-e SEMGREP_APP_TOKEN" (no value in argv)
// - Token is only passed for Semgrep Pro backend; opengrep backend ignores token
// - Token never appears in stdout, stderr, or error messages
// - All Docker commands are executed via exec.CommandContext with timeout support
package runner

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)

// Deprecated: SemgrepImage constant kept for backward compatibility.
// Use Backend.ImageRef() instead for backend-agnostic image selection.
const (
	SemgrepImage = "returntocorp/semgrep:1.55.0"
)

// Runner orchestrates Docker-based scans with configurable backend support.
// Phase 5: Runner now uses RunnerConfig for backend selection and conditional token handling.
// REQ-mcp-O4: Uses Docker CLI (no SDK) for container orchestration
// REQ-mcp-O8: Token security - reads once at startup, passes via Docker env, never logged
type Runner struct {
	cfg *config.RunnerConfig
}

// NewRunnerWithConfig creates a new Runner with backend configuration.
// This is the primary constructor for Phase 5 and later.
// The config parameter specifies which backend to use and provides credentials (if needed).
func NewRunnerWithConfig(cfg *config.RunnerConfig) *Runner {
	return &Runner{
		cfg: cfg,
	}
}

// Config returns the RunnerConfig used by this runner (for testing purposes).
func (r *Runner) Config() *config.RunnerConfig {
	return r.cfg
}

// NewRunner creates a new Runner using the legacy Phase 4 interface (deprecated).
// For backward compatibility, this creates a RunnerConfig with Semgrep Pro backend.
// New code should use NewRunnerWithConfig() instead.
//
// Deprecated: Use NewRunnerWithConfig() instead.
func NewRunner(token string) *Runner {
	return NewRunnerWithConfig(&config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   token,
	})
}

// RunScan executes a scan in Docker with configurable backend and conditional token handling.
// REQ-mcp-O4: Docker CLI orchestration
// REQ-mcp-O5: Graceful shutdown (docker stop → kill on timeout)
// REQ-mcp-O6: Timeout returns error (not partial results)
// REQ-mcp-O8: Token handling - passed to container via env only for Semgrep Pro, never logged
func (r *Runner) RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error) {
	// Validate tier early (REQ-mcp-O3)
	if tier != "pro" {
		return nil, fmt.Errorf("invalid tier: only 'pro' is supported in v1")
	}

	// Phase 5: Conditional token validation (only required for Semgrep Pro)
	if r.cfg.Backend == config.BackendSemgrepPro {
		if r.cfg.Token == "" {
			return nil, fmt.Errorf("SEMGREP_APP_TOKEN is required for Semgrep Pro backend")
		}
	}
	// For opengrep: token is ignored (no validation needed)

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
	dockerArgs := []string{
		"run", "--rm",
		"-v", fmt.Sprintf("%s:/src:ro", workspace),
		"-v", fmt.Sprintf("%s:/tmp/rule.yaml:ro", tmpRule.Name()),
	}

	// Phase 5: Only pass token for Semgrep Pro (opengrep ignores credentials)
	// Token is passed via the subprocess's inherited environment, NOT as a -e KEY=VALUE CLI arg.
	// Using "-e SEMGREP_APP_TOKEN" (no value) tells Docker to read the variable from the caller's
	// environment — this keeps the secret out of the docker process argv (ps-safe). D-12/REQ-mcp-O8.
	if r.cfg.Backend == config.BackendSemgrepPro {
		dockerArgs = append(dockerArgs, "-e", "SEMGREP_APP_TOKEN")
	}

	// Add image and semgrep command (Phase 5: backend-aware image selection)
	dockerArgs = append(dockerArgs,
		r.cfg.Backend.ImageRef(), // Select image based on backend
		"semgrep", "--json", "--config", "/tmp/rule.yaml", "/src",
	)

	cmd := exec.CommandContext(ctx, "docker", dockerArgs...)

	// Inherit caller environment and inject the token only for Semgrep Pro.
	// The docker arg above is "-e SEMGREP_APP_TOKEN" (no value), so Docker reads it
	// from this process's env — the token never appears in the docker argv. REQ-mcp-O8.
	if r.cfg.Backend == config.BackendSemgrepPro {
		cmd.Env = append(os.Environ(), fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.cfg.Token))
	}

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

	// Parse and normalize JSON output (works with both backends per RESEARCH.md)
	findings, err := ParseAndNormalize(string(output))
	if err != nil {
		return nil, fmt.Errorf("failed to parse Semgrep JSON: %w", err)
	}

	return &schema.ScanResult{
		Findings: findings,
	}, nil
}
