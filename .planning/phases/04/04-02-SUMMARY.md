---
phase: 04-build-opengrep-mcp-binary
plan: "02"
subsystem: mcp-server
tags: [mcp, go-sdk, tdd, runner-wiring, ast, docker, handler-implementation]
dependency_graph:
  requires:
    - 04-01 (MCP SDK added, Runner interface, tool registration, scan_with_rule, stubs for scan_directory/get_ast)
  provides:
    - scan_directory-real-handler
    - get_ast-real-handler
    - DumpAST-runner-method
    - all-three-tools-wired
  affects:
    - internal/server/server.go
    - internal/server/server_test.go
    - internal/runner/ast.go
    - internal/runner/ast_test.go
tech_stack:
  added: []
  patterns:
    - buildDumpASTArgs helper for testable command construction without Docker invocation
    - Runner interface extended with DumpAST for full handler testability via spy
    - errorResult/resolveTimeout/scanResultToText shared helpers eliminate handler repetition
    - Empty-language guard before DumpAST call (Pitfall 5 mitigation)
    - Raw AST JSON returned verbatim as TextContent (no re-marshalling)
key_files:
  created:
    - internal/runner/ast.go (DumpAST method + buildDumpASTArgs helper)
    - internal/runner/ast_test.go (4 tests: command construction, language guard, read-only mount, timeout)
  modified:
    - internal/server/server.go (Runner interface extended; scan_directory/get_ast stubs replaced; shared helpers added)
    - internal/server/server_test.go (spyRunner extended with DumpAST + ruleYAMLArg; 5 new tests added)
decisions:
  - "DumpAST does NOT pass SEMGREP_APP_TOKEN — AST dump needs no auth, keeping token off AST command line (T-04-05)"
  - "buildDumpASTArgs extracted as package-private helper so command construction can be asserted without Docker invocation"
  - "scan_directory routes in.Rules directly to RunScan as ruleYAML — no --config auto fallback (D-08/D-09, Pitfall 4)"
  - "get_ast language guard in handler layer (in addition to DumpAST layer) for early MCP-level error before runner call"
  - "errorResult/resolveTimeout/scanResultToText helpers reduce repetition across all three handler closures"
  - "Runner interface now requires DumpAST — *runner.Runner satisfies it; test spy explicitly implements all three methods"
metrics:
  duration: "~20 minutes"
  completed: "2026-05-26"
  tasks_completed: 2
  files_modified: 4
---

# Phase 04 Plan 02: Wire Real Runner Into All Three MCP Handlers

**One-liner:** DumpAST runner method added with read-only mount and language guard; scan_directory and get_ast stubs replaced with real RunScan/DumpAST wiring; Runner interface extended; 65 tests pass.

## What Was Built

Replaced the two post-tier-gate stubs (`not_implemented: scan_directory body wired in plan 04-02` and `not_implemented: get_ast body wired in plan 04-02`) with real Docker-backed implementations. Added a new `DumpAST` method to the runner for the `--dump-ast --json` path.

### Task 1 RED: DumpAST failing tests (81c7802)
- Created `internal/runner/ast_test.go` in package `runner`
- 4 tests covering: command construction via `buildDumpASTArgs`, empty-language guard, read-only mount assertion, timeout-as-error
- Tests failed at compile time (ast.go absent) — confirmed RED

### Task 1 GREEN: DumpAST implementation (cd29ac7)
- Created `internal/runner/ast.go` in package `runner`
- `buildDumpASTArgs(cfg, dir, filename, language) []string` — testable without Docker
- `func (r *Runner) DumpAST(ctx, path, language, timeoutSecs)` — mirrors RunScan security posture
- Token NOT passed in DumpAST argv (T-04-05: AST needs no Semgrep Pro auth)
- Read-only `/src:ro` mount (T-04-04)
- Empty language returns error before Docker call (RESEARCH Pitfall 5)
- Context timeout with default 60s fallback (REQ-mcp-O7/O15 parity)
- Raw stdout returned verbatim — no re-marshalling of AST JSON
- 3 short-mode tests pass; 34 runner tests total pass

### Task 2 RED: Failing handler wiring tests (952d046)
- Extended `internal/server/server_test.go`
- spyRunner extended: `DumpAST` method added; `ruleYAMLArg` field for routing assertion
- 5 new tests: TestScanDirectoryRoutesRules, TestScanDirectoryInvalidTier, TestScanFailureReturnsErrorResult, TestGetASTInvokesDumpAST (valid language + empty language)
- 3 tests failed (scan_directory/get_ast still stubs); 16 existing tests passed — confirmed RED

### Task 2 GREEN: Real handler wiring (d9e3f81)
- Rewrote `internal/server/server.go`
- Runner interface extended with `DumpAST(ctx, path, language, timeoutSecs)` — `*runner.Runner` now satisfies it
- scan_directory: `r.RunScan(scanCtx, in.Path, in.Rules, in.Tier, timeout)` — Rules routes to ruleYAML (D-08/D-09); no `--config auto` (Pitfall 4)
- get_ast: language guard at handler level → `r.DumpAST(astCtx, in.Path, in.Language, timeout)` → raw JSON returned verbatim
- scan_with_rule: success path unchanged; refactored to use shared `errorResult` helper
- `errorResult`, `resolveTimeout`, `scanResultToText` helpers eliminate repetition
- No handler returns non-nil Go error for business failures (Pitfall 3)
- All 19 server tests pass; `go test ./... -short` — 65 tests green (REQ-mcp-O16)

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Missing go.sum in worktree prevented test compilation**
- **Found during:** Task 2 RED (running tests after writing server_test.go)
- **Issue:** The worktree has `go.sum` in `.gitignore`. After checkout, go.sum was absent. `go test` failed with "missing go.sum entry for module providing package github.com/modelcontextprotocol/go-sdk"
- **Fix:** Ran `go mod download` then `go get github.com/modelcontextprotocol/go-sdk/mcp@v1.4.0` to populate go.sum with the package hashes (not just /go.mod hashes)
- **Files modified:** `go.sum` (gitignored, not committed — expected behavior)
- **Commit:** N/A (go.sum is gitignored per existing .gitignore)

## Known Stubs

None — both scan_directory and get_ast are now fully wired with real Docker orchestration. The `not_implemented` strings have been removed from server.go (verified: `grep -c 'not_implemented' internal/server/server.go` returns 0).

## Threat Flags

No new threat surface introduced. All mitigations from the plan's STRIDE register were applied:

| Threat | Mitigation Applied | Commit |
|--------|-------------------|--------|
| T-04-04: /src mount tampering | DumpAST mounts directory as `/src:ro` via buildDumpASTArgs | cd29ac7 |
| T-04-05: AST token disclosure | DumpAST argv contains no SEMGREP_APP_TOKEN | cd29ac7 |
| T-04-06: DoS via long-running container | Both RunScan and DumpAST wrapped in context.WithTimeout | cd29ac7, d9e3f81 |
| T-04-07: Missing ruleset fallback | scan_directory passes in.Rules directly; no --config auto | d9e3f81 |

## TDD Gate Compliance

| Gate | Commit | Status |
|------|--------|--------|
| RED Task 1 (test) | 81c7802 | PASS — ast_test.go compiled but ast.go absent → build failure |
| GREEN Task 1 (feat) | cd29ac7 | PASS — 34 runner tests green including 3 DumpAST short-mode tests |
| RED Task 2 (test) | 952d046 | PASS — 3 new tests fail (stubs still present); 16 prior tests pass |
| GREEN Task 2 (feat) | d9e3f81 | PASS — all 19 server tests pass; 65 total pass |
| REFACTOR | N/A | Shared helpers (errorResult, resolveTimeout, scanResultToText) added in GREEN — not a separate phase |

## Self-Check: PASSED

**Files created/modified:**
- [FOUND] `/home/saghaulor/code/opengrep-mcp/.claude/worktrees/agent-a6a921e5808ba1468/internal/runner/ast.go` — contains `DumpAST`, `buildDumpASTArgs`, `--dump-ast`, `:/src:ro`, `ImageRef()`, `language is required`
- [FOUND] `/home/saghaulor/code/opengrep-mcp/.claude/worktrees/agent-a6a921e5808ba1468/internal/runner/ast_test.go` — contains `DumpAST` tests
- [FOUND] `/home/saghaulor/code/opengrep-mcp/.claude/worktrees/agent-a6a921e5808ba1468/internal/server/server.go` — contains `DumpAST` in Runner interface, `RunScan.*in\.Rules` in scan_directory handler; no `not_implemented` strings
- [FOUND] `/home/saghaulor/code/opengrep-mcp/.claude/worktrees/agent-a6a921e5808ba1468/internal/server/server_test.go` — contains `TestScanDirectoryRoutesRules`, `TestGetASTInvokesDumpAST`, `TestScanFailureReturnsErrorResult`

**Commits verified:**
- 81c7802: test(04-02): add failing DumpAST tests (RED)
- cd29ac7: feat(04-02): implement DumpAST runner method (GREEN)
- 952d046: test(04-02): extend server_test.go with handler wiring tests (RED)
- d9e3f81: feat(04-02): wire real runner into all three MCP handlers (GREEN)

**Test results:** `go test ./... -short` — 65 tests pass across 5 packages (config, runner, parser, server + integration)
