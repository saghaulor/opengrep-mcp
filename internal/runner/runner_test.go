package runner

import (
	"testing"
)

// TestRunScanWithValidTier verifies container starts for tier="pro"
func TestRunScanWithValidTier(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Skip("RED phase: stub test - will implement in GREEN phase")
}

// TestContainerTimeout verifies timeout kills container
func TestContainerTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Skip("RED phase: stub test - will implement in GREEN phase")
}

// TestReadOnlyMount verifies /src is mounted read-only
func TestReadOnlyMount(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}
	t.Skip("RED phase: stub test - will implement in GREEN phase")
}
