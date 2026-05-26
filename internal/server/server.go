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
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)

// Runner is the interface that the tool handlers use to execute scans.
// *runner.Runner already satisfies this interface.
type Runner interface {
	RunScan(ctx context.Context, workspace, ruleYAML, tier string, timeoutSecs int) (*schema.ScanResult, error)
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
		Description: "Scan a directory with a semgrep ruleset. Tier must be 'pro'. Handler body wired in plan 04-02.",
	}, makeScanDirectoryHandler(r))

	mcp.AddTool(s, &mcp.Tool{
		Name:        "get_ast",
		Description: "Dump the AST of a source file using semgrep --dump-ast --json. Tier must be 'pro'. Handler body wired in plan 04-02.",
	}, makeGetASTHandler(r))

	return nil
}

// makeScanWithRuleHandler returns the scan_with_rule tool handler closed over runner r.
func makeScanWithRuleHandler(r Runner) func(context.Context, *mcp.CallToolRequest, ScanWithRuleInput) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, _ *mcp.CallToolRequest, in ScanWithRuleInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any runner call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: errTierText},
				},
			}, nil, nil
		}

		// Apply default timeout when caller omits or provides non-positive value (REQ-mcp-O15)
		timeoutSecs := in.TimeoutSeconds
		if timeoutSecs <= 0 {
			timeoutSecs = defaultTimeout
		}

		// T-04-03: Wrap scan in context with timeout to prevent hung scans blocking stdio loop
		scanCtx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSecs)*time.Second)
		defer cancel()

		result, err := r.RunScan(scanCtx, in.Path, in.Rule, in.Tier, timeoutSecs)
		if err != nil {
			// Business-logic error: return as MCP tool error, NOT a Go error return
			// (RESEARCH Pitfall 3: non-nil Go error becomes a JSON-RPC protocol error)
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("scan_error: %s", err.Error())},
				},
			}, nil, nil
		}

		jsonBytes, err := json.Marshal(result)
		if err != nil {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: fmt.Sprintf("serialization_error: %s", err.Error())},
				},
			}, nil, nil
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{Text: string(jsonBytes)},
			},
		}, nil, nil
	}
}

// makeScanDirectoryHandler returns the scan_directory tool handler.
// Tier validation is final; full Docker body is wired in plan 04-02.
func makeScanDirectoryHandler(_ Runner) func(context.Context, *mcp.CallToolRequest, ScanDirectoryInput) (*mcp.CallToolResult, any, error) {
	return func(_ context.Context, _ *mcp.CallToolRequest, in ScanDirectoryInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any downstream call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: errTierText},
				},
			}, nil, nil
		}

		// Stub: full Docker body wired in plan 04-02
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: "not_implemented: scan_directory body wired in plan 04-02"},
			},
		}, nil, nil
	}
}

// makeGetASTHandler returns the get_ast tool handler.
// Tier validation is final; full Docker body is wired in plan 04-02.
func makeGetASTHandler(_ Runner) func(context.Context, *mcp.CallToolRequest, GetASTInput) (*mcp.CallToolResult, any, error) {
	return func(_ context.Context, _ *mcp.CallToolRequest, in GetASTInput) (*mcp.CallToolResult, any, error) {
		// T-04-01: Tier validation BEFORE any downstream call (REQ-mcp-O3/O4)
		if in.Tier != "pro" {
			return &mcp.CallToolResult{
				IsError: true,
				Content: []mcp.Content{
					&mcp.TextContent{Text: errTierText},
				},
			}, nil, nil
		}

		// Stub: full Docker body wired in plan 04-02
		return &mcp.CallToolResult{
			IsError: true,
			Content: []mcp.Content{
				&mcp.TextContent{Text: "not_implemented: get_ast body wired in plan 04-02"},
			},
		}, nil, nil
	}
}
