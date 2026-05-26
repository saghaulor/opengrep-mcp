package runner

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
)

// TestDumpASTCommandConstruction verifies that buildDumpASTArgs produces the expected
// docker argv containing all required flags: run, --rm, read-only /src mount,
// backend ImageRef, semgrep scan --dump-ast --json -l <language> /src/<filename>.
func TestDumpASTCommandConstruction(t *testing.T) {
	cfg := &config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   "test-token",
	}

	dir := "/tmp/myproject"
	filename := "main.go"
	language := "go"

	args := buildDumpASTArgs(cfg, dir, filename, language)

	// Must start with "run" and "--rm"
	if len(args) < 2 {
		t.Fatalf("expected at least 2 args, got %d: %v", len(args), args)
	}
	if args[0] != "run" {
		t.Errorf("args[0]: expected 'run', got %q", args[0])
	}
	if args[1] != "--rm" {
		t.Errorf("args[1]: expected '--rm', got %q", args[1])
	}

	// Must contain a read-only /src mount for the directory
	expectMount := dir + ":/src:ro"
	foundMount := false
	for _, a := range args {
		if a == expectMount {
			foundMount = true
			break
		}
	}
	if !foundMount {
		t.Errorf("expected mount arg %q in args: %v", expectMount, args)
	}

	// Must contain the backend ImageRef
	imageRef := cfg.Backend.ImageRef()
	foundImage := false
	for _, a := range args {
		if a == imageRef {
			foundImage = true
			break
		}
	}
	if !foundImage {
		t.Errorf("expected imageRef %q in args: %v", imageRef, args)
	}

	// Must contain semgrep, scan, --dump-ast, --json, -l, language, /src/<filename>
	required := []string{"semgrep", "scan", "--dump-ast", "--json", "-l", language, "/src/" + filename}
	for _, req := range required {
		found := false
		for _, a := range args {
			if a == req {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expected arg %q in args: %v", req, args)
		}
	}

	// Token must NOT appear in args (T-04-05: AST dump needs no auth)
	for _, a := range args {
		if strings.Contains(a, "test-token") {
			t.Errorf("token must NOT appear in DumpAST args, but found %q in args: %v", a, args)
		}
	}
}

// TestDumpASTRequiresLanguage verifies that DumpAST returns an error (before any Docker
// invocation) when the language argument is empty (Pitfall 5 from RESEARCH).
func TestDumpASTRequiresLanguage(t *testing.T) {
	r := NewRunnerWithConfig(&config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   "test-token",
	})

	ctx := context.Background()
	_, err := r.DumpAST(ctx, "/tmp/some/file.py", "", 30)
	if err == nil {
		t.Fatal("expected error for empty language, got nil")
	}
	if !strings.Contains(err.Error(), "language is required") {
		t.Errorf("expected error to contain 'language is required', got: %q", err.Error())
	}
}

// TestDumpASTReadOnlyMount verifies that the mount argument produced by buildDumpASTArgs
// contains ":/src:ro" — confirming read-only posture (T-04-04).
func TestDumpASTReadOnlyMount(t *testing.T) {
	cfg := &config.RunnerConfig{
		Backend: config.BackendOpengrep,
	}

	args := buildDumpASTArgs(cfg, "/workspace/project", "app.py", "python")

	foundRO := false
	for _, a := range args {
		if strings.Contains(a, ":/src:ro") {
			foundRO = true
			break
		}
	}
	if !foundRO {
		t.Errorf("expected an arg containing ':/src:ro' for read-only mount, args: %v", args)
	}
}

// TestDumpASTTimeoutReturnsError verifies that a context that expires before the Docker
// command completes results in an error (not a partial/empty success), matching
// REQ-mcp-O7 parity with RunScan. Skipped in -short mode to avoid Docker invocation.
func TestDumpASTTimeoutReturnsError(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker-touching test in short mode")
	}

	r := NewRunnerWithConfig(&config.RunnerConfig{
		Backend: config.BackendSemgrepPro,
		Token:   "test-token",
	})

	// 1 millisecond context — expires before Docker can respond
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
	defer cancel()

	// Sleep to ensure context expires
	time.Sleep(5 * time.Millisecond)

	_, err := r.DumpAST(ctx, "/tmp/nonexistent/file.go", "go", 30)
	if err == nil {
		t.Fatal("expected error for expired context, got nil")
	}
}
