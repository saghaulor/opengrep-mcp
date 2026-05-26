---
phase: 04-stdio-mcp-integration
reviewed: 2026-05-26T00:00:00Z
depth: standard
files_reviewed: 10
files_reviewed_list:
  - cmd/opengrep-mcp/main.go
  - go.mod
  - internal/runner/ast.go
  - internal/runner/ast_test.go
  - internal/runner/parser.go
  - internal/runner/token_leak_test.go
  - internal/server/server.go
  - internal/server/server_test.go
  - scripts/verify-no-token.sh
  - Makefile
findings:
  critical: 2
  warning: 6
  info: 2
  total: 10
status: issues_found
---

# Phase 04: Code Review Report

**Reviewed:** 2026-05-26T00:00:00Z
**Depth:** standard
**Files Reviewed:** 10
**Status:** issues_found

## Summary

Phase 04 delivers the core MCP stdio integration: three registered tools (`scan_with_rule`, `scan_directory`, `get_ast`), a Docker-based runner with token security, and an AST dump path. The architecture is sound — tier gating before runner dispatch, errors returned as MCP tool results rather than Go errors, and `log.SetOutput(os.Stderr)` first in `main`. Two critical defects were found: a security misrepresentation in token passing (token appears in the `docker` process argv contrary to the comment claiming `ps` safety), and unrestricted path traversal via user-controlled Docker volume mounts. Six warnings cover a double-timeout anti-pattern, a dead schema field, a broken `verify-static` exit code, a stale Makefile reference, a test logic bug (OR vs AND), and a `[]interface{}` field violating project type conventions.

## Critical Issues

### CR-01: Token Visible in `ps` Output — Security Claim Contradicts Implementation

**File:** `internal/runner/runner.go:111`
**Issue:** The comment at line 109 states the token is passed "not command line to avoid ps leakage," but the implementation appends `"-e", fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.cfg.Token)` to `dockerArgs` — making the token a literal argument in the `docker run` command line. On Linux, any user who can run `ps aux` while a scan is in flight will see `docker run ... -e SEMGREP_APP_TOKEN=<secret> ...` in the process table. The `-e KEY=VALUE` form is command-line exposure; it is not equivalent to using `cmd.Env` to set the calling process's environment. The `token_leak_test.go` captures `os.Stdout`/`os.Stderr` of the Go process but does NOT inspect the `docker` child's argv, so the test cannot detect this leak vector.

**Fix:** Use `--env-file` with a temp file, or pass the token via the `docker` subprocess's inherited environment using `cmd.Env`:

```go
cmd := exec.CommandContext(ctx, "docker", dockerArgs...)
// Inherit the current environment, then add the token only for semgrep-pro.
if r.cfg.Backend == config.BackendSemgrepPro {
    cmd.Env = append(os.Environ(), fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.cfg.Token))
    // Then in dockerArgs use: "-e", "SEMGREP_APP_TOKEN"  (no value — docker reads it from the caller env)
}
```

This keeps the secret out of the `docker` process's argv entirely.

---

### CR-02: Path Traversal via Unsanitized User-Supplied Paths in Docker Volume Mounts

**File:** `internal/server/server.go:129,157,188` / `internal/runner/runner.go:104-105` / `internal/runner/ast.go:31-32`
**Issue:** All three tool handlers accept user-supplied `path`/`workspace` strings and pass them verbatim to Docker `-v` mount arguments with no validation whatsoever. A malicious or misbehaving MCP client can supply paths such as:

- `/../../../etc` — mounts the host root or sensitive directories read-only into the container
- `/proc` — exposes host kernel internals
- A path containing colons or shell metacharacters that may distort the `-v` argument parsing

The read-only `:ro` flag limits writes back to the host, but the container image (and any vulnerability within Semgrep/opengrep) can read arbitrary host filesystem paths. Because this is an MCP server intended to be spawned by Claude as a subprocess, the effective caller boundary is the LLM prompt — an adversarial prompt can supply an arbitrary path.

**Fix:** Validate all incoming paths before use. At minimum:

```go
// In server.go, before calling r.RunScan or r.DumpAST:
func validatePath(p string) error {
    cleaned := filepath.Clean(p)
    if !filepath.IsAbs(cleaned) {
        return fmt.Errorf("invalid_request: path must be absolute, got %q", p)
    }
    // Optionally: enforce path is beneath an allowed workspace root.
    return nil
}
```

Additionally, `ast.go:31` builds `/src/` + `filename` directly (`"/src/" + filename`). If `filepath.Base(path)` returns something unexpected (e.g., for a path ending in `/`), this could resolve to `/src/` inside the container with no filename — a logic error on top of the traversal concern.

---

## Warnings

### WR-01: Double Context Timeout in `get_ast` / `DumpAST` Call Chain

**File:** `internal/server/server.go:184,188` / `internal/runner/ast.go:65`
**Issue:** `makeGetASTHandler` creates `astCtx` via `context.WithTimeout(ctx, timeout)` (line 184), then passes both `astCtx` **and** the raw `timeout` integer to `r.DumpAST`. Inside `DumpAST`, a second `context.WithTimeout(ctx, timeout)` is created (line 65 of `ast.go`), where `ctx` is already the already-deadline-constrained `astCtx`. The inner context effectively re-applies the same duration on top of the outer one — the actual allowed wall-clock time is whichever deadline fires first, which is the outer one (since both start near-simultaneously). The `timeout` integer parameter to `DumpAST` is therefore redundant when called from the server handler; it only has effect when `DumpAST` is called without a pre-existing deadline. The same structurally-redundant pattern appears for `RunScan` / the scan handlers, though `RunScan` does not create a child context internally (so the int is harmlessly forwarded but ignored by the runner).

The same pattern does NOT apply to `RunScan` because `RunScan` does not create a derived context internally — it uses the passed `ctx` directly. But `DumpAST` does, making the `timeoutSecs` parameter redundant in the server call path and the overall design contract inconsistent.

**Fix:** Choose one owner of the timeout. Option A — server owns the timeout, `DumpAST` uses the passed context directly (remove internal `context.WithTimeout` from `DumpAST`, require callers to pre-arm a deadline). Option B — runner owns the timeout, server passes no deadline in the context (remove server-side `context.WithTimeout` for `get_ast`).

---

### WR-02: `ScanResult.Error` Field is Dead — Never Populated

**File:** `internal/schema/findings.go:20` / `internal/runner/runner.go:150-153`
**Issue:** `ScanResult` declares an `Error string` field with JSON tag `"error,omitempty"`. The intent appears to be in-band error reporting: the MCP result JSON could carry an `"error"` key. However `RunScan` never populates this field — every error path in `runner.go` returns `(nil, error)` rather than `(&schema.ScanResult{Error: msg}, nil)`. This means the `Error` field is always the zero value and never appears in JSON output. Any downstream consumer expecting `$.error` in the JSON will never receive it; errors are instead surfaced via the MCP `IsError` + `TextContent` mechanism.

**Fix:** Either remove the `Error` field from `ScanResult` to eliminate dead schema surface, or consistently populate it and return `(result, nil)` from runner error paths — then update `server.go` to check `result.Error` instead of the Go error. Mixing both error channels creates an ambiguous contract.

---

### WR-03: `verify-static` Makefile Target Always Exits 0

**File:** `Makefile:26`
**Issue:** The `verify-static` recipe is:
```
@file $(BINARY_PATH) | grep -q "statically linked" && echo "✓ Binary is statically linked" || (echo "✗ Binary is NOT statically linked"; file $(BINARY_PATH))
```
When `grep -q` fails (binary is NOT statically linked), the `||` branch executes `(echo; file)`. A subshell containing only `echo` and `file` always exits 0, so Make sees exit code 0 and considers the target succeeded even when the binary is dynamically linked. The `all` target depends on `verify-static`, meaning `make all` will pass silently when CGO leaks in.

**Fix:**
```makefile
verify-static: build
	@if file $(BINARY_PATH) | grep -q "statically linked"; then \
		echo "✓ Binary is statically linked"; \
	else \
		echo "✗ Binary is NOT statically linked"; file $(BINARY_PATH); exit 1; \
	fi
```

---

### WR-04: `deps` Makefile Target Greps for Removed `gofr` Dependency

**File:** `Makefile:33`
**Issue:** The `deps` target runs:
```
@go list -deps ./cmd/$(BINARY_NAME) | grep -E "github.com|gofr"
```
`gofr` was explicitly removed during the Phase 4 replan (per git history). The grep pattern will never match `gofr` (it is no longer a dependency), so the intent of this target — to show relevant dependencies — silently no longer reflects reality. The pattern `github.com|gofr` will match all github.com dependencies (which is most of them) but the `gofr` arm is dead.

**Fix:** Remove `gofr` from the grep pattern:
```makefile
deps:
	@echo "Dependencies:"
	@go list -deps ./cmd/$(BINARY_NAME) | grep "github.com"
```

---

### WR-05: `TestInvalidTier` Uses OR Logic When Comment Specifies AND

**File:** `internal/server/server_test.go:157-166`
**Issue:** The comment at line 157 states "The error message must reference 'tier' **and** 'pro'", but the assertion implements OR semantics — it sets `found = true` and `break`s on the first matching keyword, so the test passes if the text contains either `"tier"` OR `"pro"`. A future regression that returns e.g. `"error: invalid_request"` (containing neither) would correctly fail, but a message containing only `"pro"` with no mention of `"tier"` (or vice versa) would incorrectly pass.

**Fix:**
```go
// The error message must reference BOTH "tier" and "pro"
if !contains(text, "tier") || !contains(text, "pro") {
    t.Errorf("error text %q must mention both 'tier' and 'pro'", text)
}
```

---

### WR-06: `DataflowTrace` Uses `[]interface{}` — Violates Project Type Convention

**File:** `internal/runner/parser.go:36`
**Issue:** `SemgrepExtra.DataflowTrace` is declared as `[]interface{}`. The project's CLAUDE.md convention explicitly states "Always use declared types, avoid using `any`." The field is only used for its length (`len(result.Extra.DataflowTrace) > 0`) to set `HasTaint`, so the actual element type is never inspected. Using `[]interface{}` (the pre-Go-1.18 spelling of `[]any`) bypasses the type system with no benefit.

**Fix:** Declare a concrete type for the dataflow trace entries, or at minimum use `json.RawMessage` to preserve the JSON without deserializing to `any`:

```go
// Option A: use json.RawMessage when element structure is not needed
DataflowTrace []json.RawMessage `json:"dataflow_trace"`

// Option B: declare a typed struct if the trace fields are eventually consumed
type DataflowStep struct {
    File    string `json:"file"`
    Line    int    `json:"line"`
    // ... additional fields as needed
}
DataflowTrace []DataflowStep `json:"dataflow_trace"`
```

---

## Info

### IN-01: Deprecated `SemgrepImage` Constant Is Dead Code

**File:** `internal/runner/runner.go:30-31`
**Issue:** The constant `SemgrepImage = "returntocorp/semgrep:1.55.0"` is marked deprecated and is not referenced anywhere in the codebase (image selection is now via `Backend.ImageRef()`). Dead code in a security-sensitive package adds maintenance surface — e.g., someone may mistakenly reference it in the future, bypassing the backend-aware image selection.

**Fix:** Remove the constant entirely, or confirm it is only kept for a documented external compatibility reason.

---

### IN-02: Custom `contains` / `stringContains` Re-implements `strings.Contains`

**File:** `internal/server/server_test.go:522-534`
**Issue:** The test file re-implements substring search from scratch rather than importing `"strings"` and calling `strings.Contains`. The custom implementation adds 12 lines that must be read and reasoned about in a security test context. The `contains` wrapper adds one conditional path (`len(s) >= len(substr)`) that is already handled correctly by the stdlib.

**Fix:** Remove `contains` and `stringContains`, import `"strings"`, and use `strings.Contains` directly at the two call sites. This is a test-only change with no behavioral impact.

---

_Reviewed: 2026-05-26T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
