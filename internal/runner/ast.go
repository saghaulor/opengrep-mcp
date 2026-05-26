// Package runner provides Docker-based AST dump orchestration via DumpAST.
// This file implements the get_ast tool's Docker orchestration path.
// Security posture mirrors RunScan:
//   - Directory mounted read-only (:/src:ro) — T-04-04
//   - Token is NOT passed for AST dumps (AST needs no auth) — T-04-05
//   - Context timeout enforced; expired context returns error not partial result — T-04-06
//   - Pinned image via Backend.ImageRef() — REQ-mcp-O14
package runner

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
)

// buildDumpASTArgs constructs the docker argv for the AST dump command.
// Extracted as a package-private helper so command construction can be asserted
// in tests without invoking Docker.
//
// Command form (RESEARCH verified on returntocorp/semgrep:1.55.0):
//
//	docker run --rm -v <dir>:/src:ro <ImageRef> semgrep scan --dump-ast --json -l <language> /src/<filename>
//
// Token is deliberately NOT passed (T-04-05: AST dump requires no Semgrep Pro auth).
func buildDumpASTArgs(cfg *config.RunnerConfig, dir, filename, language string) []string {
	return []string{
		"run", "--rm",
		"-v", dir + ":/src:ro",
		cfg.Backend.ImageRef(),
		"semgrep", "scan", "--dump-ast", "--json", "-l", language,
		"/src/" + filename,
	}
}

// DumpAST executes `semgrep scan --dump-ast --json -l <language>` inside a Docker
// container and returns the raw AST JSON string verbatim.
//
// Security posture:
//   - dir mounted read-only (/src:ro) — T-04-04
//   - Token NOT passed on command line or env — T-04-05
//   - Context timeout enforced — T-04-06
//
// Errors:
//   - Empty language: returns error before any Docker call (RESEARCH Pitfall 5)
//   - Context expiry: returns "ast dump timeout exceeded" (REQ-mcp-O7 parity)
//   - Container non-zero exit: returns stderr from the ExitError
func (r *Runner) DumpAST(ctx context.Context, path, language string, timeoutSecs int) (string, error) {
	// Pitfall 5: language is required; auto-detection is unreliable
	if language == "" {
		return "", fmt.Errorf("invalid_request: language is required for get_ast")
	}

	// filepath.Clean removes trailing slashes before Dir/Base so that a path
	// ending in "/" does not cause filepath.Base to return ".". CR-02.
	cleanPath := filepath.Clean(path)
	dir := filepath.Dir(cleanPath)
	filename := filepath.Base(cleanPath)
	if filename == "." || filename == "/" {
		return "", fmt.Errorf("invalid_request: path %q does not contain a valid filename", path)
	}

	// Default timeout to 60s when caller omits or provides non-positive value (REQ-mcp-O15 parity)
	if timeoutSecs <= 0 {
		timeoutSecs = 60
	}

	dumpCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSecs)*time.Second)
	defer cancel()

	argv := buildDumpASTArgs(r.cfg, dir, filename, language)
	cmd := exec.CommandContext(dumpCtx, "docker", argv...)

	output, err := cmd.Output()
	if err != nil {
		if dumpCtx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("ast dump timeout exceeded")
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("ast dump failed: %w\nstderr: %s", err, string(exitErr.Stderr))
		}
		return "", fmt.Errorf("ast dump failed: %w", err)
	}

	// Return raw stdout verbatim — RESEARCH: AST JSON has top-level "Pr" key;
	// do NOT re-marshal or reshape it.
	return string(output), nil
}
