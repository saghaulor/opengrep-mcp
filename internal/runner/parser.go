package runner

import (
	"encoding/json"
	"fmt"

	"github.com/security_reviewer/opengrep-mcp/internal/schema"
)


// SemgrepOutput represents the JSON output from Semgrep
type SemgrepOutput struct {
	Results []SemgrepResult `json:"results"`
	Errors  []SemgrepError  `json:"errors"`
}

// SemgrepResult represents a single finding from Semgrep
type SemgrepResult struct {
	CheckID string          `json:"check_id"`
	Path    string          `json:"path"`
	Start   SemgrepPosition `json:"start"`
	End     SemgrepPosition `json:"end"`
	Extra   SemgrepExtra    `json:"extra"`
}

// SemgrepPosition represents a file position
type SemgrepPosition struct {
	Line   int `json:"line"`
	Column int `json:"column"`
}

// SemgrepExtra contains the message and other metadata
type SemgrepExtra struct {
	Message       string             `json:"message"`
	Severity      string             `json:"severity"`
	Fingerprint   string             `json:"fingerprint"`
	DataflowTrace []json.RawMessage  `json:"dataflow_trace"`
}

// SemgrepError represents an error from Semgrep
type SemgrepError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// ParseAndNormalize parses Semgrep JSON output and normalizes findings to schema.Finding format
//
// Performs selective field mapping:
// - Maps check_id → RuleID
// - Maps path → FilePath
// - Maps start/end positions → StartLine, StartColumn, EndLine, EndColumn
// - Maps extra.message → Message
// - Maps extra.severity → Severity
// - Maps extra.fingerprint → Fingerprint
//
// Special handling:
// - REQ-mcp-O7: Sets HasTaint=true when dataflow_trace is present
// - Returns error if Semgrep JSON contains errors array
// - No panics on invalid JSON (returns error instead)
func ParseAndNormalize(rawJSON string) ([]schema.Finding, error) {
	var output SemgrepOutput

	// Parse JSON safely (no panics on invalid JSON)
	if err := json.Unmarshal([]byte(rawJSON), &output); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// Check for Semgrep errors and propagate them
	if len(output.Errors) > 0 {
		errMsg := "Semgrep errors: "
		for _, e := range output.Errors {
			errMsg += fmt.Sprintf("[%d] %s ", e.Code, e.Message)
		}
		return nil, fmt.Errorf("%s", errMsg)
	}

	// Map results to normalized findings (selective field mapping per D-15)
	findings := make([]schema.Finding, 0, len(output.Results))
	for _, result := range output.Results {
		finding := schema.Finding{
			RuleID:      result.CheckID,
			FilePath:    result.Path,
			StartLine:   result.Start.Line,
			StartColumn: result.Start.Column,
			EndLine:     result.End.Line,
			EndColumn:   result.End.Column,
			Message:     result.Extra.Message,
			Severity:    result.Extra.Severity,
			Fingerprint: result.Extra.Fingerprint,
			// HasTaint is set true if dataflow_trace is present (REQ-mcp-O7)
			HasTaint: len(result.Extra.DataflowTrace) > 0,
		}
		findings = append(findings, finding)
	}

	return findings, nil
}
