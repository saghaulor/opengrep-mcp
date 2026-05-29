// Package config provides backend selection and configuration for SAST engine support.
//
// The package implements a Backend enum pattern that allows the server to support
// multiple SAST backends (Semgrep Pro, opengrep) with environment-based selection
// at server startup. This enables flexible deployment without code changes.
package config

import (
	"fmt"
	"os"
)

// Backend represents a supported SAST engine backend.
// Backends are selected via SAST_ENGINE environment variable at server startup.
type Backend string

const (
	// BackendSemgrepPro is the Semgrep Pro backend (commercial, proprietary)
	BackendSemgrepPro Backend = "semgrep-pro"

	// BackendOpengrep is the opengrep backend (open-source, free)
	BackendOpengrep Backend = "opengrep"
)

// Validate checks if Backend is a known value.
// Returns nil if the backend is valid, or an error if the backend string is unknown.
func (b Backend) Validate() error {
	switch b {
	case BackendSemgrepPro, BackendOpengrep:
		return nil
	default:
		return fmt.Errorf("unknown backend: %s", b)
	}
}

// ImageRef returns the Docker image URL and tag for this backend.
// Must only be called after Validate() returns nil.
// Returns pinned versions: Semgrep 1.55.0, opengrep 1.20.0 (verified on 2026-05-24).
//
// For the opengrep backend the OPENGREP_IMAGE environment variable overrides
// the default image, which allows locally built images to be used without
// recompiling the binary:
//
//	OPENGREP_IMAGE=opengrep:test opengrep-mcp
func (b Backend) ImageRef() string {
	switch b {
	case BackendSemgrepPro:
		return "returntocorp/semgrep:1.55.0"
	case BackendOpengrep:
		if override := os.Getenv("OPENGREP_IMAGE"); override != "" {
			return override
		}
		return "opengrep/opengrep:1.20.0"
	default:
		// Should never be reached if Validate() called first
		return ""
	}
}

// RunnerConfig holds backend selection and credentials for scan execution.
// The Token field is only used for BackendSemgrepPro; it is ignored for BackendOpengrep.
type RunnerConfig struct {
	// Backend selects which SAST engine to use for scans.
	Backend Backend

	// Token is the API token for the backend (only required for Semgrep Pro).
	// For opengrep, this field is ignored.
	Token string
}
