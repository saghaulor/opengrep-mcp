---
phase: 04-build-opengrep-mcp-binary
plan: "01"
subsystem: mcp-server
tags: [mcp, go-sdk, stdio, tdd, tool-registration, tier-validation]
dependency_graph:
  requires: []
  provides:
    - mcp-tool-registration
    - scan_with_rule-handler
    - scan_directory-stub
    - get_ast-stub
    - stdio-transport-bootstrap
  affects:
    - internal/server/server.go
    - internal/server/server_test.go
    - cmd/opengrep-mcp/main.go
    - go.mod
tech_stack:
  added:
    - github.com/modelcontextprotocol/go-sdk v1.4.0 (MCP protocol: AddTool, StdioTransport, NewInMemoryTransports)
    - github.com/google/jsonschema-go v0.4.2 (transitive; SDK schema generation)
    - github.com/segmentio/encoding v0.5.3 (transitive; SDK JSON encoding)
    - golang.org/x/oauth2 v0.34.0 (transitive; SDK auth)
    - golang.org/x/sys v0.40.0 (transitive)
  patterns:
    - mcp.AddTool generic registration with typed input structs
    - mcp.NewInMemoryTransports for in-process MCP protocol tests
    - mcp.StdioTransport for Claude subprocess integration
    - Runner interface for testability (spy injection in tests)
key_files:
  created: []
  modified:
    - go.mod (go 1.24.0 + go-sdk v1.4.0 + transitive deps)
    - internal/server/server.go (full rewrite: MCP SDK, 3 tools, tier validation)
    - internal/server/server_test.go (full rewrite: NewInMemoryTransports protocol tests)
    - cmd/opengrep-mcp/main.go (full rewrite: stdio MCP server bootstrap)
    - internal/runner/parser.go (bug fix: non-constant fmt.Errorf format string)
decisions:
  - "Pin go-sdk at v1.4.0 not v1.6.1 to match installed Go 1.24.4 without toolchain surprises (RESEARCH Pitfall 2)"
  - "Runner interface in server.go allows test spy injection without modifying runner.go"
  - "Business-logic errors returned as CallToolResult{IsError:true} not Go error return (RESEARCH Pitfall 3)"
  - "scan_directory and get_ast stubs return not_implemented with tier gate active; full bodies deferred to plan 04-02"
  - "log.SetOutput(os.Stderr) as first statement in main to prevent any stray log output corrupting MCP wire (T-04-02)"
metrics:
  duration: "~25 minutes"
  completed: "2026-05-26"
  tasks_completed: 3
  files_modified: 5
---

# Phase 04 Plan 01: MCP SDK Integration — Real Tool Registration and Stdio Transport

**One-liner:** Official go-sdk v1.4.0 replaces the fraudulent stdlib HTTP server: three MCP tools registered via mcp.AddTool with typed inputs, tier gate before RunScan, in-process protocol tests using NewInMemoryTransports, stdio server bootstrap in main.go.

## What Was Built

Replaced the fake `net/http` server and custom `Tool` struct with a real Model Context Protocol integration. The `opengrep-mcp` binary now speaks the MCP JSON-RPC protocol over stdio, registers three tools (scan_with_rule, scan_directory, get_ast), validates tier in every handler before any downstream call, and can be tested end-to-end in-process without subprocess spawning.

### Task 0: go.mod SDK dependency (76adc84)
- Bumped go directive from `go 1.21` to `go 1.24.0` (go-sdk v1.4.0 requires go 1.24)
- Added `github.com/modelcontextprotocol/go-sdk v1.4.0` and all transitive dependencies
- go.sum gitignored per existing `.gitignore` — populated locally only

### Task 1 RED: Failing MCP protocol tests (1b328e0)
- Rewrote `server_test.go` using `mcp.NewInMemoryTransports` in-process transport
- Defined `spyRunner` test double to observe `RunScan` call behavior without Docker
- 5 tests: TestToolRegistration, TestInvalidTier, TestScanWithRuleProGate, TestTierValidationBeforeDocker, TestMCPProtocol + TestScanWithRuleResultShape
- Tests failed at compile time (old `server.go` had no `server.Runner` interface or matching `RegisterTools` signature) — confirmed RED

### Task 1 GREEN: MCP server implementation (3831e67)
- Rewrote `internal/server/server.go` entirely using `github.com/modelcontextprotocol/go-sdk/mcp`
- `Runner` interface with `RunScan` and `Config` methods — `*runner.Runner` satisfies it
- Three typed input structs: `ScanWithRuleInput`, `ScanDirectoryInput` (Rules field D-08), `GetASTInput` (Language field D-06)
- `RegisterTools(s *mcp.Server, r Runner) error` calling `mcp.AddTool` three times
- `scan_with_rule` handler: tier gate → context.WithTimeout → RunScan → JSON-marshal ScanResult as TextContent
- `scan_directory` and `get_ast`: tier gate + not_implemented stub (bodies in plan 04-02)
- Removed: net/http, custom Tool struct, NewServer, NewServerWithRunner, ListTools, ValidateTier, ErrInvalidTier
- All 6 tests pass GREEN

### Task 2: stdio MCP server main.go (5a9aaf1)
- Rewrote `cmd/opengrep-mcp/main.go` — no net/http, no fmt.Print*
- `log.SetOutput(os.Stderr)` as first statement (T-04-02 stdout is MCP wire)
- SAST_ENGINE env → backend validation, SEMGREP_APP_TOKEN env warning (D-18, REQ-mcp-O10)
- `mcp.NewServer` → `server.RegisterTools` → `mcpServer.Run(ctx, &mcp.StdioTransport{})`
- `CGO_ENABLED=0 go build ./cmd/opengrep-mcp` produces statically linked ELF64 binary (confirmed via ldd: "not a dynamic executable")
- `go test ./... -short` passes: config, runner, server all green

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Fixed non-constant format string in parser.go**
- **Found during:** Task 2 (running `go test ./... -short` acceptance criterion)
- **Issue:** `internal/runner/parser.go:73` had `fmt.Errorf(errMsg)` with a non-constant format string — a `go vet` error that caused build failure for the entire `internal/runner` package
- **Fix:** Changed to `fmt.Errorf("%s", errMsg)`
- **Files modified:** `internal/runner/parser.go`
- **Commit:** `5a9aaf1` (included in Task 2 commit)

**2. [Rule 3 - Blocking] Transitive SDK dependencies required explicit resolution**
- **Found during:** Task 1 RED (running tests after writing server_test.go)
- **Issue:** `go mod tidy` stripped go-sdk from go.mod since no source file imported it yet; re-adding it required explicit `go get github.com/modelcontextprotocol/go-sdk/mcp@v1.4.0` to pull transitive deps (google/jsonschema-go, segmentio/encoding, etc.) into go.sum
- **Fix:** Ran `go get github.com/modelcontextprotocol/go-sdk/mcp@v1.4.0` to resolve all transitive deps into go.mod and go.sum before writing server_test.go imports
- **Files modified:** `go.mod`
- **Commit:** `1b328e0` (go.mod updated with full require block)

## Known Stubs

| Stub | File | Line | Reason |
|------|------|------|--------|
| `scan_directory` body | `internal/server/server.go` | ~148 | Returns `not_implemented: scan_directory body wired in plan 04-02`; tier gate is final and correct; Docker invocation deferred |
| `get_ast` body | `internal/server/server.go` | ~172 | Returns `not_implemented: get_ast body wired in plan 04-02`; tier gate is final and correct; Docker invocation deferred |

These stubs are intentional per plan design: "handler bodies for scan_directory and get_ast are placeholder stubs until plan 04-02." The stubs correctly enforce tier validation and return MCP tool errors (not transport errors). They do not prevent this plan's goal of establishing the MCP protocol surface.

## Threat Flags

No new threat surface introduced beyond what is documented in the plan's `<threat_model>`. All mitigations from the STRIDE register were applied:

| Threat | Mitigation Applied | Commit |
|--------|-------------------|--------|
| T-04-01: Tier tampering | Tier validated against literal "pro" before any downstream call in all three handlers | 3831e67 |
| T-04-02: stdout leakage | `log.SetOutput(os.Stderr)` first in main; no `fmt.Print*` in main.go or handlers | 5a9aaf1 |
| T-04-03: DoS via hung scan | `context.WithTimeout` in scan_with_rule handler; default 60s per REQ-mcp-O15 | 3831e67 |
| T-04-SC: SDK supply chain | go-sdk v1.4.0 audited in RESEARCH — official MCP org, Apache/MIT, 20+ versions | 76adc84 |

## TDD Gate Compliance

| Gate | Commit | Status |
|------|--------|--------|
| RED (test) | 1b328e0 | PASS — tests failed at compile time against old server.go |
| GREEN (feat) | 3831e67 | PASS — all 6 tests pass |
| REFACTOR | N/A | No structural cleanup required |

## Self-Check: PASSED

**Files created/modified:**
- [FOUND] `/home/saghaulor/code/opengrep-mcp/go.mod` — contains `github.com/modelcontextprotocol/go-sdk v1.4.0`
- [FOUND] `/home/saghaulor/code/opengrep-mcp/internal/server/server.go` — contains `mcp.AddTool` (3 calls)
- [FOUND] `/home/saghaulor/code/opengrep-mcp/internal/server/server_test.go` — contains `NewInMemoryTransports`
- [FOUND] `/home/saghaulor/code/opengrep-mcp/cmd/opengrep-mcp/main.go` — contains `StdioTransport`
- [FOUND] `/home/saghaulor/code/opengrep-mcp/internal/runner/parser.go` — bug fix applied

**Commits verified:**
- 76adc84: chore(04-01): add MCP SDK dependency
- 1b328e0: test(04-01): add failing MCP protocol tests (RED)
- 3831e67: feat(04-01): implement MCP server (GREEN)
- 5a9aaf1: feat(04-01): rewrite main.go as stdio MCP server + fix parser.go format bug

**Static binary:** Confirmed via `ldd /tmp/opengrep-mcp-build` — "not a dynamic executable"
**Tests:** `go test ./... -short` passes: config OK, runner OK, server OK
