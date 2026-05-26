---
phase: 04-build-opengrep-mcp-binary
plan: "03"
subsystem: token-security
tags: [token-security, tdd, binary-inspection, mcp-verification, checkpoint]
dependency_graph:
  requires: ["04-01"]
  provides:
    - token-leak-capture-test
    - binary-inspection-script
    - makefile-verify-token-target
  affects:
    - internal/runner/token_leak_test.go
    - scripts/verify-no-token.sh
    - Makefile
tech_stack:
  added: []
  patterns:
    - os.Pipe capture of stdout/stderr around RunScan for token-leak detection
    - strings(1) binary inspection to verify no embedded secrets (REQ-mcp-O13)
    - Makefile verify-token target wiring inspection into build flow
key_files:
  created:
    - internal/runner/token_leak_test.go
    - scripts/verify-no-token.sh
  modified:
    - Makefile (verify-token target added)
    - go.mod (go-sdk promoted from indirect to direct dependency)
decisions:
  - "Use os.Pipe() not t.Log captures to intercept actual os.Stdout/os.Stderr during RunScan — the only way to catch C-library or exec writes that bypass Go's log package"
  - "Sentinel SENTINEL-TOKEN-DO-NOT-LEAK-04 used in both test and script for consistent needle across layers"
  - "set -euo pipefail in verify-no-token.sh prevents silent failure from missing binutils"
  - "go mod tidy promoted go-sdk to direct dependency — cosmetic only, no behavioral change"
metrics:
  duration: "~8 minutes"
  completed: "2026-05-26"
  tasks_completed: 2
  files_modified: 4
  status: CHECKPOINT_REACHED
---

# Phase 04 Plan 03: Token-Leak Capture Test and Binary Inspection

**One-liner:** Token-security verification layer: os.Pipe capture test proves the sentinel never reaches stdout/stderr/error; strings(1) binary inspection and Makefile verify-token target prove no embedded token in the artifact.

**Status: CHECKPOINT REACHED at Task 3 — awaiting human verification.**

## What Was Built

### Task 1: RED+GREEN token-leak capture test (c751277)

Created `internal/runner/token_leak_test.go` in package `runner`:

- `TestTokenNotInOutput`: sets up a `RunnerConfig` with `Token = "SENTINEL-TOKEN-DO-NOT-LEAK-04"` and `Backend = BackendSemgrepPro`, creates temp workspace, redirects `os.Stdout` and `os.Stderr` to `os.Pipe()` write ends, defers restoration, calls `RunScan(ctx, workspace, "rules: []", "pro", 5)` (Docker may fail — that is fine), closes write ends, reads captured bytes from both read ends, then asserts with `strings.Contains` that:
  1. Captured stdout does NOT contain the sentinel
  2. Captured stderr does NOT contain the sentinel  
  3. The returned error (if any) does NOT contain the sentinel

The test reached GREEN immediately because `runner.go` already passes the token exclusively via Docker `-e` flag and never writes it to stdout, stderr, or error strings. This confirms the runner.go implementation is correct — the test stands as a regression guard.

Verified the pipe-capture mechanism genuinely detects leaks: a standalone Go program that prints the sentinel to a captured stdout was confirmed to trigger detection.

All 32 runner tests pass (runner_test.go untouched).

### Task 2: Binary inspection script + Makefile verify-token target (4ea3383)

Created `scripts/verify-no-token.sh` (executable, 644 → 755):
- Uses `set -euo pipefail` for fail-fast behavior
- Builds the binary if missing (`CGO_ENABLED=0 go build -o bin/opengrep-mcp ./cmd/opengrep-mcp`)
- Checks `strings` utility is available (errors if not)
- Searches the binary for sentinel "SENTINEL-TOKEN-DO-NOT-LEAK-04" via `strings | grep -qF`
- Searches for `$SEMGREP_APP_TOKEN` value if the env var is non-empty
- Any match: prints "TOKEN LEAK: ..." to stderr and exits 1
- All clear: prints "OK: no token embedded in bin/opengrep-mcp" and exits 0

Added `verify-token` target to `Makefile` (depends on `build`, runs `bash scripts/verify-no-token.sh`). Updated `.PHONY` list.

`make verify-token` runs clean against the freshly built binary.

## Verification Results

```
go test ./internal/runner/ -run TestTokenNotInOutput -short  → PASS
go test ./internal/runner/ -short                           → 32/32 PASS
go test ./... -short                                        → 57/57 PASS
CGO_ENABLED=0 go build -o bin/opengrep-mcp ./cmd/opengrep-mcp → success
bash scripts/verify-no-token.sh                             → OK: no token embedded in bin/opengrep-mcp
make verify-token                                           → OK: no token embedded in bin/opengrep-mcp
```

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] go mod tidy required in fresh worktree**
- **Found during:** Task 2 build step (`CGO_ENABLED=0 go build ./cmd/opengrep-mcp`)
- **Issue:** Worktree was created without go.sum (gitignored). Build failed with "missing go.sum entry for module providing package github.com/modelcontextprotocol/go-sdk"
- **Fix:** Ran `go mod tidy` to regenerate go.sum. This also promoted go-sdk from `// indirect` to a direct dependency in go.mod (cosmetic cleanup — no behavior change)
- **Files modified:** `go.mod` (indirect → direct for go-sdk)
- **Commit:** `4ea3383`

## Checkpoint Reached: Task 3 — Human Verification Required

Task 3 is a `type="checkpoint:human-verify"` gate that cannot be automated. The human must verify:
1. The binary builds statically linked (`file bin/opengrep-mcp`)
2. `make verify-token` reports "no token embedded"
3. `go test ./... -v` passes (all unit tests including TestMCPProtocol)
4. A real Claude MCP client configured to spawn `./bin/opengrep-mcp` lists exactly three tools: `scan_with_rule`, `scan_directory`, `get_ast`
5. No token text appears in server logs during a scan invocation

## Known Stubs

None introduced by this plan.

## Threat Surface Scan

No new network endpoints, auth paths, file access patterns, or schema changes introduced. This plan adds read-only test artifacts and a shell inspection script. Threat mitigations from the STRIDE register that were addressed:

| Threat | Mitigation Applied | Commit |
|--------|-------------------|--------|
| T-04-08: stdout/stderr disclosure | TestTokenNotInOutput captures both streams and asserts sentinel absent | c751277 |
| T-04-09: compiled binary disclosure | scripts/verify-no-token.sh runs strings+grep; exits 1 on any token match | 4ea3383 |

## Self-Check: PASSED

**Files created/modified:**
- [FOUND] `internal/runner/token_leak_test.go` — contains `TestTokenNotInOutput`, `os.Pipe`, `SENTINEL-TOKEN-DO-NOT-LEAK-04`
- [FOUND] `scripts/verify-no-token.sh` — executable, contains `strings`, `SENTINEL-TOKEN-DO-NOT-LEAK-04`
- [FOUND] `Makefile` — contains `verify-token` target

**Commits verified:**
- c751277: test(04-03): add token-leak capture test (REQ-mcp-O12)
- 4ea3383: feat(04-03): binary inspection script + Makefile verify-token target (REQ-mcp-O13)

**Tests:** `go test ./... -short` → 57/57 pass
**Script:** `bash scripts/verify-no-token.sh` → exit 0, "OK: no token embedded"
