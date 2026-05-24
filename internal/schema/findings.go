package schema

// Finding represents a normalized security finding from Semgrep Pro
type Finding struct {
	RuleID      string `json:"rule_id"`
	Message     string `json:"message"`
	FilePath    string `json:"path"`
	StartLine   int    `json:"line"`
	StartColumn int    `json:"column,omitempty"`
	EndLine     int    `json:"end_line,omitempty"`
	EndColumn   int    `json:"end_column,omitempty"`
	Severity    string `json:"severity,omitempty"`
	Fingerprint string `json:"fingerprint,omitempty"`
	HasTaint    bool   `json:"has_taint,omitempty"`
}

// ScanResult is the normalized output shape from opengrep-mcp
type ScanResult struct {
	Findings []Finding `json:"findings"`
	Error    string    `json:"error,omitempty"`
}
