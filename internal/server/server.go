// Package server implements MCP tool registration and handler logic for opengrep-mcp.
//
// This package registers three MCP tools (scan_with_rule, scan_directory, get_ast)
// using the official github.com/modelcontextprotocol/go-sdk. Each handler validates
// tier before touching any downstream runner (REQ-mcp-O3/O4).
package server

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)

// Runner is the interface that the tool handlers use to execute scans and AST dumps.
// *runner.Runner already satisfies this interface after plan 04-02 (DumpAST added).
type Runner interface {
	RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error)
	DumpAST(ctx context.Context, path, language string, timeoutSecs int) (string, error)
	Config() *config.RunnerConfig
}

// ScanWithRuleInput defines the typed input for the scan_with_rule tool.
// The SDK reflects struct tags to generate JSON schema automatically.
type ScanWithRuleInput struct {
	Path           string `json:"path"            jsonschema:"path to file or directory to scan"`
	Rule           string `json:"rule"            jsonschema:"semgrep rule YAML string or local file path"`
	Tier           string `json:"tier"            jsonschema:"scan tier, must be 'pro'"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds (default 60 when omitted or <= 0)"`
}

// ScanDirectoryInput defines the typed input for the scan_directory tool.
// Rules is REQUIRED per D-08: caller must supply a ruleset.
type ScanDirectoryInput struct {
	Path           string `json:"path"            jsonschema:"directory path to scan"`
	Rules          string `json:"rules"           jsonschema:"semgrep ruleset: registry shorthand (p/owasp-top-ten) or local YAML path"`
	Tier           string `json:"tier"            jsonschema:"scan tier, must be 'pro'"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds (default 60 when omitted or <= 0)"`
}

// GetASTInput defines the typed input for the get_ast tool.
// Language is REQUIRED per D-06/Pitfall 5 to avoid auto-detection ambiguity.
type GetASTInput struct {
	Path           string `json:"path"            jsonschema:"path to source file to dump AST for"`
	Language       string `json:"language"        jsonschema:"language hint: python, go, javascript, java, etc."`
	Tier           string `json:"tier"            jsonschema:"scan tier, must be 'pro'"`
	TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds (default 60 when omitted or <= 0)"`
}

// defaultTimeout is the fallback timeout when the caller provides 0 or negative value.
const defaultTimeout = 60

// deniedPrefixes lists host path prefixes that must never be mounted into a container.
var deniedPrefixes = []string{"/proc", "/sys", "/dev"}

// validatePath rejects paths that are unsafe to mount as Docker volumes.
// Rules: must be absolute, must not traverse up with "..", must not start with
// a denied kernel/device prefix.
func validatePath(p string) error {
	if strings.Contains(p, "..") {
		return fmt.Errorf("invalid_request: path must not contain '..': %q", p)
	}
	cleaned := filepath.Clean(p)
	if !filepath.IsAbs(cleaned) {
		return fmt.Errorf("invalid_request: path must be absolute, got %q", p)
	}
	for _, prefix := range deniedPrefixes {
		if cleaned == prefix || strings.HasPrefix(cleaned, prefix+"/") {
			return fmt.Errorf("invalid_request: path %q is not allowed", p)
		}
	}
	return nil
}

// errTierText is the error message returned for invalid tier values.
const errTierText = "invalid_request: tier must be 'pro'"

// RegisterTools registers all three MCP tools on the provided server.
// It must be called before server.Run or server.Connect.
func RegisterTools(s *mcp.Server, r Runner) error {
	mcp.AddTool(s, &mcp.Tool{
		Name:        "scan_with_rule",
		Description: "Scan a file or directory with a specific Semgrep/opengrep rule YAML. Tier must be 'pro'.",
	}, makeScanWithRuleHandler(r))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "scan_directory",
		Description: "Scan a directory with a semgrep ruleset. Rules field is required. Tier must be 'pro'.",
	}, makeScanDirectoryHandler(r))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ast",
		Description: "Dump the AST of a source file using semgrep --dump-ast --json. Language field is required. Tier must be 'pro'.",
	}, makeGetASTHandler(r))

	return nil
}

// resolveTimeout returns timeoutSecs when positive, otherwise the defaultTimeout.
// Centralises the default-timeout logic shared by all three handlers (REQ-mcp-O15).
func resolveTimeout(timeoutSecs int) int {
	if timeoutSecs <= 0 {
		return defaultTimeout
	}
	return timeoutSecs
}

// scanResultToText marshals a *schema.ScanResult to JSON and wraps it in a TextContent
// CallToolResult. Returns an IsError result if marshalling fails.
func scanResultToText(result *schema.ScanResult) *mcp.CallToolResult {
	jsonBytes, err := json.Marshal(result)
	if err != nil {
		return errorResult(fmt.Sprintf("serialization_error: %s", err.Error()))
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{
			&mcp.TextContent{Text: string(jsonBytes)},
		},
	}
}

// errorResult creates a CallToolResult with IsError=true and the given message as TextContent.
// Use for all business-logic failures (RESEARCH Pitfall 3: never return a non-nil Go error).
func errorResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{
			&mcp.TextContent{Text: msg},
		},
	}
}

// makeScanWithRuleHandler returns the scan_with_rule tool handler closed over runner r.
func makeScanWithRuleHandler(r Runner) func(context.Context, *mcp.CallToolRequest, ScanWithRuleInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ScanWithRuleInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any runner call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return errorResult(errTierText), nil, nil
		}

		// CR-02: Validate path before it is used in a Docker volume mount.
		if err := validatePath(in.Path); err != nil {
			return errorResult(err.Error()), nil, nil
		}

		timeout := resolveTimeout(in.TimeoutSeconds)

		// T-04-03: Wrap scan in context with timeout to prevent hung scans blocking stdio loop
		scanCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
		defer cancel()

		result, err := r.RunScan(scanCtx, in.Path, in.Rule, in.Tier, timeout)
		if err != nil {
			// Business-logic error: return as MCP tool error, NOT a Go error return
			// (RESEARCH Pitfall 3: non-nil Go error becomes a JSON-RPC protocol error)
			return errorResult(fmt.Sprintf("scan_error: %s", err.Error())), nil, nil
		}

		return scanResultToText(result), nil, nil
	}
}

// makeScanDirectoryHandler returns the scan_directory tool handler.
// Passes in.Rules as the ruleYAML argument to RunScan (D-08/D-09).
// No --config auto fallback (RESEARCH Pitfall 4: silently runs with no rules).
func makeScanDirectoryHandler(r Runner) func(context.Context, *mcp.CallToolRequest, ScanDirectoryInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ScanDirectoryInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any downstream call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return errorResult(errTierText), nil, nil
		}

		// CR-02: Validate path before it is used in a Docker volume mount.
		if err := validatePath(in.Path); err != nil {
			return errorResult(err.Error()), nil, nil
		}

		timeout := resolveTimeout(in.TimeoutSeconds)

		// T-04-06: Wrap in context with timeout (T-04-03 parity for scan_directory)
		scanCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
		defer cancel()

		// D-09: pass in.Rules as ruleYAML — no default, no --config auto (D-08/Pitfall 4)
		result, err := r.RunScan(scanCtx, in.Path, in.Rules, in.Tier, timeout)
		if err != nil {
			return errorResult(fmt.Sprintf("scan_error: %s", err.Error())), nil, nil
		}

		return scanResultToText(result), nil, nil
	}
}

// makeGetASTHandler returns the get_ast tool handler.
// Calls r.DumpAST and returns the raw AST JSON string verbatim as TextContent.
// Language is required (D-06/Pitfall 5); empty language returns IsError before DumpAST call.
func makeGetASTHandler(r Runner) func(context.Context, *mcp.CallToolRequest, GetASTInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in GetASTInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any downstream call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return errorResult(errTierText), nil, nil
		}

		// Pitfall 5: language is required for get_ast — check before any runner call
		if in.Language == "" {
			return errorResult("invalid_request: language is required for get_ast"), nil, nil
		}

		// CR-02: Validate path before it is used in a Docker volume mount.
		if err := validatePath(in.Path); err != nil {
			return errorResult(err.Error()), nil, nil
		}

		timeout := resolveTimeout(in.TimeoutSeconds)

		// T-04-06: Wrap in context with timeout
		astCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
		defer cancel()

		// DumpAST returns raw AST JSON verbatim — do NOT re-marshal (RESEARCH)
		astJSON, err := r.DumpAST(astCtx, in.Path, in.Language, timeout)
		if err != nil {
			return errorResult(fmt.Sprintf("ast_error: %s", err.Error())), nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: astJSON},
			},
		}, nil, nil
	}
}
