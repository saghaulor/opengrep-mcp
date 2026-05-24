package config

import (
	"testing"
)

// TestBackendValidate verifies backend validation against known constants
func TestBackendValidate(t *testing.T) {
	tests := []struct {
		name    string
		backend Backend
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid: semgrep-pro",
			backend: BackendSemgrepPro,
			wantErr: false,
		},
		{
			name:    "valid: opengrep",
			backend: BackendOpengrep,
			wantErr: false,
		},
		{
			name:    "invalid: unknown backend",
			backend: Backend("invalid"),
			wantErr: true,
			errMsg:  "unknown backend: invalid",
		},
		{
			name:    "invalid: empty backend",
			backend: Backend(""),
			wantErr: true,
			errMsg:  "unknown backend: ",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.backend.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() wantErr=%v, got err=%v", tt.wantErr, err)
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Fatalf("Validate() error message mismatch: expected %q, got %q", tt.errMsg, err.Error())
			}
		})
	}
}

// TestImageRef verifies correct Docker image is returned per backend
func TestImageRef(t *testing.T) {
	tests := []struct {
		name        string
		backend     Backend
		expectedImg string
	}{
		{
			name:        "semgrep-pro image",
			backend:     BackendSemgrepPro,
			expectedImg: "returntocorp/semgrep:1.55.0",
		},
		{
			name:        "opengrep image",
			backend:     BackendOpengrep,
			expectedImg: "opengrep/opengrep:1.20.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img := tt.backend.ImageRef()
			if img != tt.expectedImg {
				t.Fatalf("ImageRef() mismatch: expected %q, got %q", tt.expectedImg, img)
			}
		})
	}
}

// TestBackendSemgrepProConstant verifies BackendSemgrepPro constant exists and has correct value
func TestBackendSemgrepProConstant(t *testing.T) {
	if BackendSemgrepPro != "semgrep-pro" {
		t.Fatalf("BackendSemgrepPro constant mismatch: expected 'semgrep-pro', got %q", BackendSemgrepPro)
	}
}

// TestBackendOpenagrepConstant verifies BackendOpengrep constant exists and has correct value
func TestBackendOpenagrepConstant(t *testing.T) {
	if BackendOpengrep != "opengrep" {
		t.Fatalf("BackendOpengrep constant mismatch: expected 'opengrep', got %q", BackendOpengrep)
	}
}

// TestRunnerConfigExists verifies RunnerConfig struct is defined
func TestRunnerConfigExists(t *testing.T) {
	cfg := &RunnerConfig{
		Backend: BackendSemgrepPro,
		Token:   "test-token",
	}
	if cfg == nil {
		t.Fatal("RunnerConfig not defined")
	}
	if cfg.Backend != BackendSemgrepPro {
		t.Fatalf("RunnerConfig.Backend not set correctly")
	}
	if cfg.Token != "test-token" {
		t.Fatalf("RunnerConfig.Token not set correctly")
	}
}

// TestRunnerConfigWithEmptyBackend verifies empty backend is caught
func TestRunnerConfigWithEmptyBackend(t *testing.T) {
	cfg := &RunnerConfig{
		Backend: Backend(""),
		Token:   "test-token",
	}
	if cfg == nil {
		t.Fatal("RunnerConfig should be constructible (validation at construction deferred)")
	}
	// Validation should happen when config is used, not at construction
	err := cfg.Backend.Validate()
	if err == nil {
		t.Fatal("expected validation error for empty backend")
	}
}
