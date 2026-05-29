package config

import (
	"os"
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
	// Ensure OPENGREP_IMAGE is unset for the default-ref tests.
	t.Setenv("OPENGREP_IMAGE", "")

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
			name:        "opengrep image default",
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

// TestImageRefEnvOverride verifies that OPENGREP_IMAGE overrides the default opengrep image.
func TestImageRefEnvOverride(t *testing.T) {
	const localImage = "opengrep:test"
	t.Setenv("OPENGREP_IMAGE", localImage)

	t.Run("opengrep env override applied", func(t *testing.T) {
		img := BackendOpengrep.ImageRef()
		if img != localImage {
			t.Fatalf("ImageRef() with OPENGREP_IMAGE set: expected %q, got %q", localImage, img)
		}
	})

	t.Run("semgrep-pro unaffected by OPENGREP_IMAGE", func(t *testing.T) {
		img := BackendSemgrepPro.ImageRef()
		const want = "returntocorp/semgrep:1.55.0"
		if img != want {
			t.Fatalf("ImageRef() semgrep-pro should not be affected by OPENGREP_IMAGE: expected %q, got %q", want, img)
		}
	})
}

// TestImageRefEnvOverrideEmpty verifies that an empty OPENGREP_IMAGE falls back to the default.
func TestImageRefEnvOverrideEmpty(t *testing.T) {
	t.Setenv("OPENGREP_IMAGE", "")
	img := BackendOpengrep.ImageRef()
	const want = "opengrep/opengrep:1.20.0"
	if img != want {
		t.Fatalf("ImageRef() with empty OPENGREP_IMAGE: expected default %q, got %q", want, img)
	}
}

// TestImageRefNoEnvVar verifies the default opengrep image when OPENGREP_IMAGE is unset.
func TestImageRefNoEnvVar(t *testing.T) {
	os.Unsetenv("OPENGREP_IMAGE") //nolint:errcheck
	img := BackendOpengrep.ImageRef()
	const want = "opengrep/opengrep:1.20.0"
	if img != want {
		t.Fatalf("ImageRef() with no OPENGREP_IMAGE env: expected %q, got %q", want, img)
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
