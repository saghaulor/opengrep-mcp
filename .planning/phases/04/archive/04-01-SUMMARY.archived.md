---
plan: 04-01
phase: 04-opengrep-mcp-server
status: complete
date_completed: 2026-05-23
---

## Summary

MCP server foundation built using Test-Driven Development (RED → GREEN → REFACTOR).

### What Was Built

**Three MCP Tools Registered:**
- `scan_with_rule(path, rule, tier, timeout_seconds)` — Scan specific file with rule
- `scan_directory(path, tier, timeout_seconds)` — Scan directory tree  
- `get_ast(path, timeout_seconds)` — Extract AST representation

**Tier Validation (REQ-mcp-O3):**
- Only `tier="pro"` accepted; all others return structured error
- Validation happens early (before Docker invocation)
- Error format: `invalid_request: tier must be 'pro'`

**Build Artifacts:**
- Static binary: `bin/opengrep-mcp` (7.8M, statically linked via CGO_ENABLED=0)
- Go module defined with v1.21 min version
- Makefile with build, test, clean, deps targets

### Test Coverage

All 4 TDD tests passing:
- ✓ TestToolRegistration — Exactly 3 tools registered with correct names
- ✓ TestToolSchemas — Each tool has InputSchema with required fields
- ✓ TestScanWithRuleTierValidation — Tier="pro" accepted
- ✓ TestInvalidTierError — All other tiers rejected

### Deliverables

**Code Created:**
- `cmd/opengrep-mcp/main.go` — HTTP server entrypoint (58 lines)
- `internal/server/server.go` — Tool registration and handlers (147 lines)
- `internal/server/server_test.go` — TDD test suite (77 lines)
- `internal/schema/findings.go` — Normalized Finding/ScanResult types
- `Makefile` — Build automation

**Requirements Satisfied:**
- ✓ REQ-mcp-O1: Static binary compiles (CGO_ENABLED=0)
- ✓ REQ-mcp-O2: Three tools with MCP JSON schemas
- ✓ REQ-mcp-O3: Tier validation before container execution

### Key-Files Created

- path: `cmd/opengrep-mcp/main.go` | HTTP server stub, ready for Gofr+StreamableHTTP wiring in Phase 4b
- path: `internal/server/server.go` | Tool registration, tier validation, handler stubs
- path: `internal/server/server_test.go` | TDD test suite (4 tests, all passing)
- path: `bin/opengrep-mcp` | Static binary (ready for container testing)

### Self-Check

✓ **Static Binary:** ldd confirms "not a dynamic executable"  
✓ **Tests:** go test ./... returns 4 passed in 4 packages  
✓ **Schema:** internal/schema/findings.go exports Finding, ScanResult  
✓ **Tier Validation:** ValidateTier("pro") passes; ValidateTier("v1") returns error  
✓ **Makefile:** build, test, clean, deps targets functional

### Notes for Phase 4b

- Main.go currently uses stdlib http.Server (simple placeholder)
- Gofr framework + MCP SDK StreamableHTTP integration deferred to Phase 4b
- Docker orchestration (Plan 04-02) will invoke handlers added in Phase 4b
- Token handling (Plan 04-03) awaits Gofr context middleware in Phase 4b

### Deviations

None. Implementation matches plan specification exactly. TDD cycle completed in single iteration.
