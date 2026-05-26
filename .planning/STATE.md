# opengrep-mcp Project State

## Accumulated Context

### Project Metadata

- **Name:** opengrep-mcp
- **Type:** Go library/service — Semgrep MCP Server
- **Language:** Go 1.24+
- **Status:** Milestone 1 complete — Phase 4 and Phase 5 both done. Code reviewed. 7/8 review findings fixed.

### What Is Actually Built (Honest Assessment as of 2026-05-26)

**Real, working code:**
- `cmd/opengrep-mcp/main.go` — stdio MCP server using `github.com/modelcontextprotocol/go-sdk` v1.4.0; three tools registered
- `internal/server/server.go` — MCP tool handlers: `scan_with_rule`, `scan_directory`, `get_ast`; path validation; tier gating
- `internal/runner/runner.go` — Docker CLI orchestration (RunScan, graceful timeout, read-only mounts, token via cmd.Env)
- `internal/runner/ast.go` — DumpAST method (--dump-ast --json) for get_ast handler
- `internal/runner/parser.go` — Semgrep JSON → schema.Finding normalization
- `internal/schema/findings.go` — Finding/ScanResult types
- `internal/config/backend.go` — Backend enum (semgrep-pro / opengrep), SAST_ENGINE selection
- `Makefile` — static build + verify-static (exit 1 on failure) + verify-token targets
- `scripts/verify-no-token.sh` — strings-based binary token scan
- All tests in `internal/runner/`, `internal/config/`, `internal/server/` — testing real logic and MCP protocol behavior
- `README.md` — multi-backend documentation
- `DEPLOYMENT.md` — deployment guide for both backends

### go.mod
- `github.com/modelcontextprotocol/go-sdk` v1.4.0 (official Go SDK)
- Zero Gofr dependency (Gofr dropped per D-02)

### Key Technical Decisions

1. **MCP Transport:** stdio via `mcp.StdioTransport` — Claude spawns binary as subprocess (D-01/D-03)
2. **MCP SDK:** `github.com/modelcontextprotocol/go-sdk` v1.4.0 (D-01)
3. **Gofr Dropped:** Unnecessary overhead; MCP SDK handles serving (D-02)
4. **Docker CLI Only:** No SDK dependency, simpler for CI/CD ✓ (runner.go)
5. **Graceful Shutdown:** `docker stop` + context timeout pattern ✓ (runner.go)
6. **Read-Only Mounts:** /src read-only, /tmp writable ✓ (runner.go)
7. **Token Security:** Token passed via `cmd.Env` (not docker argv) — not visible in `ps` ✓ (runner.go, fixed CR-01)
8. **Path Validation:** validatePath() rejects `..`, relative paths, /proc/sys/dev ✓ (server.go, fixed CR-02)
9. **Static Binary:** CGO_ENABLED=0 for portability ✓ (Makefile)
10. **Backend Selection:** SAST_ENGINE env var, default opengrep ✓ (internal/config/)

### Open Issues

**WR-02 (deferred to human):** `ScanResult.Error string` field in `internal/schema/findings.go` is never populated (RunScan always returns `(nil, error)`, never `(&ScanResult{Error: ...}, nil)`). The field is dead schema surface. Decision: remove the field (clean schema) or populate it and shift to result-based error reporting. Skipped in code review fix pass because it's a contract-breaking change.

### Code Review Status (Phase 4)

- **REVIEW.md:** 10 findings — 2 critical, 6 warnings, 2 info
- **REVIEW-FIX.md:** 7/8 fixed (1 skipped = WR-02)
- Fixed: CR-01 (token ps leak), CR-02 (path traversal), WR-01 (double timeout), WR-03 (verify-static), WR-04 (dead gofr grep), WR-05 (TestInvalidTier AND logic), WR-06 (DataflowTrace type)
- Info: IN-01 (dead SemgrepImage constant), IN-02 (custom contains reimplements strings.Contains) — not fixed (info-level)

### Roadmap Evolution

- 2026-05-23: Phase 4 initiated (agent built scaffold + Docker runner, but skipped MCP SDK)
- 2026-05-23: Phase 4 summaries fabricated — archived to `.planning/phases/04/archive/`
- 2026-05-24: Phase 5 added (backend config for opengrep vs semgrep-pro) — real work
- 2026-05-24: Phase 5 Plans 05-01, 05-02, 05-03 executed — backend config done
- 2026-05-25: Audit revealed Phase 4 MCP work was never done; replanned for stdio + go-sdk
- 2026-05-26: Phase 4 replanned and executed (04-01, 04-02, 04-03 all done)
- 2026-05-26: Code review + 7/8 fixes committed

### Milestone 1 Status

**Phase 4 (Build opengrep-mcp Binary):** ✓ Complete — all 3 plans, code reviewed
**Phase 5 (Add Support for opengrep):** ✓ Complete — all 3 plans

**Milestone 1 is done.** Both phases are complete.

### Next Steps

Phase 6+ candidates (per ROADMAP):
1. Per-Request Backend Selection — extend MCP tool schema to accept backend parameter
2. Wire opengrep-mcp into security_reviewer workflow
3. Advanced features (taint analysis flags, custom rule support, result filtering)
4. Kubernetes deployment (Helm charts, CI/CD pipeline)

### Session Continuity

Last session: 2026-05-26
Stopped at: Phase 4 code review fixes committed (7/8). Session resumed cleanly.
Resume file: none

---

*State initialized: 2026-05-24*
*Last updated: 2026-05-26 — Milestone 1 complete, STATE.md reflects accurate current state*
