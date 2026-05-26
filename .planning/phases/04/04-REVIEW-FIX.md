---
phase: "04"
status: partial
iteration: 1
findings_in_scope: 8
fixed: 7
skipped: 1
fix_scope: critical_warning
---

# Code Review Fix Report — Phase 04

## Summary

7 of 8 in-scope findings fixed. 1 skipped (requires human judgment).
All 66 tests pass after fixes (`go test ./... -short`).

## Fixed

### CR-01 — Token no longer in Docker argv (ps-safe)
**Commit:** `53c100b`  
**Files:** `internal/runner/runner.go`  
Removed `-e SEMGREP_APP_TOKEN=<value>` from the docker argv. Token now set via `cmd.Env` on the `exec.Cmd` struct. Docker receives only `-e SEMGREP_APP_TOKEN` (no value) and reads it from the calling process's environment. Token no longer visible in `ps aux`.

### CR-02 — Path validation before Docker volume mount
**Commit:** `21c14ef`  
**Files:** `internal/server/server.go`, `internal/runner/ast.go`  
Added `validatePath()` to `server.go`, called in all three handlers before any runner dispatch. Rejects paths containing `..`, non-absolute paths, and `/proc`/`/sys`/`/dev` prefixes. `ast.go` now uses `filepath.Clean` before `Dir`/`Base` and guards against degenerate `.` filename (when path ends with `/`).

### WR-01 — Removed double context timeout in DumpAST
**Commit:** `0c6253f`  
**Files:** `internal/runner/ast.go`  
Removed the inner `context.WithTimeout` from `DumpAST`. The server handler owns the deadline; `DumpAST` now uses the passed `ctx` directly. Removed now-unused `time` import from `ast.go`.

### WR-03 + WR-04 — Fixed Makefile verify-static + removed dead gofr grep
**Commit:** `579ec11`  
**Files:** `Makefile`  
`verify-static` now calls `exit 1` via an explicit `if/else` block instead of the broken `||`-subshell pattern that always exited 0. `deps` target grep drops the dead `gofr` arm (Gofr was dropped in Phase 4 replan).

### WR-05 — TestInvalidTier uses AND logic (requires both "tier" AND "pro")
**Commit:** `66ed4ad`  
**Files:** `internal/server/server_test.go`  
`TestInvalidTier` now uses AND logic — both `"tier"` and `"pro"` must appear in the error text. Previously the test used OR (broke on first match), which could pass on a message containing only one keyword.

### WR-06 — DataflowTrace type changed from []interface{} to []json.RawMessage
**Commit:** `bfd5b38`  
**Files:** `internal/runner/parser.go`  
`DataflowTrace` field type changed from `[]interface{}` to `[]json.RawMessage` per project CLAUDE.md convention (no `any`/`interface{}`).

## Skipped

### WR-02 — ScanResult.Error dead field
**Reason:** Skipped — this is an intentional design decision requiring human judgment. The `Error string` field in `schema.ScanResult` is part of the public JSON schema surface. Removing or repurposing it is a contract change, not a mechanical fix. Kept as-is.
