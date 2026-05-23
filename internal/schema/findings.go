package schema

// Finding represents a normalized security finding from Semgrep Pro
type Finding struct {
	Class      string `json:"class"`
	Message    string `json:"message"`
	Path       string `json:"path"`
	Line       int    `json:"line"`
	Confidence string `json:"confidence"`
}

// ScanResult is the normalized output shape from opengrep-mcp
type ScanResult struct {
	Findings []Finding `json:"findings"`
	Error    string    `json:"error,omitempty"`
}
