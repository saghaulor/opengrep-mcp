package runner

import (
	"testing"
)

// TestParseValidSemgrepJSON verifies Semgrep output parses without panic
func TestParseValidSemgrepJSON(t *testing.T) {
	// Minimal valid Semgrep JSON output
	rawJSON := `{
		"results": [
			{
				"check_id": "test-rule",
				"path": "test.py",
				"start": {"line": 10, "column": 1},
				"end": {"line": 10, "column": 5},
				"extra": {
					"message": "Test finding",
					"severity": "ERROR"
				}
			}
		],
		"errors": []
	}`

	findings, err := ParseAndNormalize(rawJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	f := findings[0]
	if f.RuleID != "test-rule" {
		t.Errorf("expected RuleID=test-rule, got %s", f.RuleID)
	}
	if f.FilePath != "test.py" {
		t.Errorf("expected FilePath=test.py, got %s", f.FilePath)
	}
	if f.StartLine != 10 {
		t.Errorf("expected StartLine=10, got %d", f.StartLine)
	}
	if f.Message != "Test finding" {
		t.Errorf("expected Message=Test finding, got %s", f.Message)
	}
	if f.Severity != "ERROR" {
		t.Errorf("expected Severity=ERROR, got %s", f.Severity)
	}
}

// TestParseSelectiveFieldMapping verifies unknown fields are ignored
func TestParseSelectiveFieldMapping(t *testing.T) {
	rawJSON := `{
		"results": [
			{
				"check_id": "rule1",
				"path": "file.py",
				"start": {"line": 5, "column": 2},
				"end": {"line": 5, "column": 10},
				"extra": {
					"message": "Message",
					"severity": "WARNING",
					"fingerprint": "fp123",
					"unknown_field": "should be ignored"
				}
			}
		],
		"errors": [],
		"unknown_top_level": "ignored"
	}`

	findings, err := ParseAndNormalize(rawJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	f := findings[0]
	if f.Fingerprint != "fp123" {
		t.Errorf("expected Fingerprint=fp123, got %s", f.Fingerprint)
	}
}

// TestParseWithDataflowTrace sets HasTaint=true when dataflow_trace present
func TestParseWithDataflowTrace(t *testing.T) {
	rawJSON := `{
		"results": [
			{
				"check_id": "taint-rule",
				"path": "file.py",
				"start": {"line": 20, "column": 1},
				"end": {"line": 20, "column": 5},
				"extra": {
					"message": "Taint finding",
					"severity": "HIGH",
					"dataflow_trace": [{"file": "test.py", "line": 1}]
				}
			}
		],
		"errors": []
	}`

	findings, err := ParseAndNormalize(rawJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	if !findings[0].HasTaint {
		t.Error("expected HasTaint=true when dataflow_trace present")
	}
}

// TestParseEmptyResults handles zero findings gracefully
func TestParseEmptyResults(t *testing.T) {
	rawJSON := `{"results": [], "errors": []}`

	findings, err := ParseAndNormalize(rawJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(findings) != 0 {
		t.Fatalf("expected 0 findings, got %d", len(findings))
	}
}

// TestParseSemgrepErrors returns error if Semgrep reported errors
func TestParseSemgrepErrors(t *testing.T) {
	rawJSON := `{
		"results": [],
		"errors": [
			{
				"code": 1,
				"message": "Config parse error"
			}
		]
	}`

	_, err := ParseAndNormalize(rawJSON)
	if err == nil {
		t.Fatal("expected error when Semgrep errors present")
	}
}

// TestParseMalformedJSON returns error without panicking
func TestParseMalformedJSON(t *testing.T) {
	rawJSON := `{"results": [invalid json]}`

	_, err := ParseAndNormalize(rawJSON)
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
	// Should not panic
}

// TestParseMissingFields handles missing optional fields
func TestParseMissingFields(t *testing.T) {
	rawJSON := `{
		"results": [
			{
				"check_id": "rule-no-severity",
				"path": "file.py",
				"start": {"line": 1, "column": 1},
				"end": {"line": 1, "column": 2},
				"extra": {
					"message": "No severity"
				}
			}
		],
		"errors": []
	}`

	findings, err := ParseAndNormalize(rawJSON)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(findings) != 1 {
		t.Fatalf("expected 1 finding, got %d", len(findings))
	}

	f := findings[0]
	if f.Severity != "" {
		t.Errorf("expected empty Severity for missing field, got %s", f.Severity)
	}
	if f.HasTaint {
		t.Errorf("expected HasTaint=false when dataflow_trace absent, got %v", f.HasTaint)
	}
}
