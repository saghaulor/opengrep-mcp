package server

import (
	"context"
	"fmt"
	"time"

	"github.com/security_reviewer/opengrep-mcp/internal/runner"
	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)

// ScanWithRuleInput defines input for scan_with_rule tool
type ScanWithRuleInput struct {
	Path           string `json:"path"`
	Rule           string `json:"rule"`
	Tier           string `json:"tier"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// ScanDirectoryInput defines input for scan_directory tool
type ScanDirectoryInput struct {
	Path           string `json:"path"`
	Tier           string `json:"tier"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// GetASTInput defines input for get_ast tool
type GetASTInput struct {
	Path           string `json:"path"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

// Tool represents an MCP tool
type Tool struct {
	Name        string
	Description string
	InputSchema interface{}
}

// Server represents the MCP server
type Server struct {
	tools  []Tool
	runner *runner.Runner
}

// NewServer creates a new MCP server
func NewServer() *Server {
	return &Server{
		tools:  make([]Tool, 0),
		runner: nil,
	}
}

// NewServerWithRunner creates a new MCP server with a runner
func NewServerWithRunner(r *runner.Runner) *Server {
	return &Server{
		tools:  make([]Tool, 0),
		runner: r,
	}
}

// ListTools returns all registered tools
func (s *Server) ListTools() []Tool {
	return s.tools
}

// ValidateTier checks if tier is valid (only 'pro' allowed in v1)
func (s *Server) ValidateTier(tier string) error {
	if tier != "pro" {
		return ErrInvalidTier
	}
	return nil
}

// RegisterTools registers all three MCP tools
func RegisterTools(s *Server) error {
	// scan_with_rule tool
	s.tools = append(s.tools, Tool{
		Name:        "scan_with_rule",
		Description: "Scan a file with a specific Semgrep rule",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":             map[string]string{"type": "string"},
				"rule":             map[string]string{"type": "string"},
				"tier":             map[string]string{"type": "string"},
				"timeout_seconds":  map[string]string{"type": "integer"},
			},
			"required": []string{"path", "rule", "tier", "timeout_seconds"},
		},
	})

	// scan_directory tool
	s.tools = append(s.tools, Tool{
		Name:        "scan_directory",
		Description: "Scan a directory with Semgrep",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":             map[string]string{"type": "string"},
				"tier":             map[string]string{"type": "string"},
				"timeout_seconds":  map[string]string{"type": "integer"},
			},
			"required": []string{"path", "tier", "timeout_seconds"},
		},
	})

	// get_ast tool
	s.tools = append(s.tools, Tool{
		Name:        "get_ast",
		Description: "Get AST for a file",
		InputSchema: map[string]interface{}{
			"type": "object",
			"properties": map[string]interface{}{
				"path":             map[string]string{"type": "string"},
				"timeout_seconds":  map[string]string{"type": "integer"},
			},
			"required": []string{"path", "timeout_seconds"},
		},
	})

	return nil
}

// ScanWithRule handler for scan_with_rule tool
func (s *Server) ScanWithRule(input ScanWithRuleInput) (*schema.ScanResult, error) {
	// Validate tier
	if err := s.ValidateTier(input.Tier); err != nil {
		return nil, err
	}

	// If no runner configured, return error
	if s.runner == nil {
		return nil, fmt.Errorf("runner not configured")
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(input.TimeoutSeconds)*time.Second)
	defer cancel()

	// Run scan
	result, err := s.runner.RunScan(ctx, input.Path, input.Rule, input.Tier, input.TimeoutSeconds)
	if err != nil {
		// Return error in ScanResult structure
		return &schema.ScanResult{
			Error: fmt.Sprintf("scan failed: %v", err),
		}, nil
	}

	return result, nil
}

// ScanDirectory handler for scan_directory tool
func (s *Server) ScanDirectory(input ScanDirectoryInput) error {
	return s.ValidateTier(input.Tier)
}

// GetAST handler for get_ast tool
func (s *Server) GetAST(input GetASTInput) error {
	return nil
}

// ErrInvalidTier error for invalid tier values
var ErrInvalidTier = fmt.Errorf("invalid_request: tier must be 'pro'")
