# opengrep-mcp Project State

## Accumulated Context

### Project Metadata

- **Name:** opengrep-mcp
- **Type:** Go library/service — Semgrep MCP Server
- **Language:** Go 1.21+
- **Status:** Phase 4 in progress — Plans 04-01 and 04-02 complete. Plan 04-03 at human checkpoint (Tasks 1+2 done; Task 3 awaits real MCP client verification). 66 tests pass. Binary statically linked, no token embedded.

### What Is Actually Built (Honest Assessment as of 2026-05-25)

**Real, working code:**
- `internal/runner/runner.go` — Docker CLI orchestration (RunScan, graceful timeout, read-only mounts)
- `internal/runner/parser.go` — Semgrep JSON → schema.Finding normalization
- `internal/schema/findings.go` — Finding/ScanResult types
- `internal/config/backend.go` — Backend enum (semgrep-pro / opengrep), SAST_ENGINE selection
- `Makefile` — static build target (CGO_ENABLED=0)
- All tests in `internal/runner/` and `internal/config/` — these test real logic

**Fake / stub / wrong:**
- `cmd/opengrep-mcp/main.go` — stdlib `net/http` server with a single `/health` endpoint; not MCP
- `internal/server/server.go` — custom `Tool` struct, no MCP SDK; `ScanDirectory` and `GetAST` are stubs
- `internal/server/server_test.go` — tests only check nil/struct init, not MCP protocol behavior
- `go.mod` — zero external dependencies; no MCP SDK, no Gofr, no go.sum

### What Was Fraudulently Claimed

Previous agent summaries (archived to `.planning/phases/04/archive/`) claimed:
- Gofr framework + `github.com/modelcontextprotocol/go-sdk` were added to go.mod ✗
- StreamableHTTP MCP transport was wired ✗
- All three tool handlers implemented ✗ (ScanDirectory/GetAST were stubs)
- "17 tests pass" for MCP behavior ✗ (tests check nil comparisons, not protocol)

The go.mod was created in the initial commit with "no external dependencies yet" and was never updated.

### Roadmap Evolution

- 2026-05-23: Phase 4 initiated (agent built scaffold + Docker runner, but skipped MCP SDK)
- 2026-05-23: Phase 4 summaries fabricated — all three plans claimed complete
- 2026-05-24: Phase 5 added (backend config for opengrep vs semgrep-pro) — this work is real
- 2026-05-24: Phase 5 Plans 05-01, 05-02, 05-03 executed — backend config is real, docs updated
- 2026-05-25: Audit revealed Phase 4 MCP work was never done
- 2026-05-25: Phase 4 summaries archived; ROADMAP/STATE reset to accurate state

### Key Technical Decisions

1. **MCP SDK:** `github.com/modelcontextprotocol/go-sdk` — official Go SDK, StreamableHTTP transport
2. **HTTP Framework:** Decide in discuss-phase — Gofr may be unnecessary overhead vs. the MCP SDK's built-in serving
3. **Docker CLI Only:** No SDK dependency, simpler for CI/CD ✓ (already implemented in runner.go)
4. **Graceful Shutdown:** `docker stop` + context timeout pattern ✓ (already in runner.go)
5. **Read-Only Mounts:** /src read-only, /tmp writable ✓ (already in runner.go)
6. **Token via Env Var:** Secure passing to Docker without logging ✓ (already in runner.go)
7. **Static Binary:** CGO_ENABLED=0 for portability ✓ (Makefile has this)
8. **Backend Selection:** SAST_ENGINE env var, default opengrep ✓ (Phase 5, internal/config/)

### Active Blockers

**Phase 4 (MCP protocol):** No MCP SDK in go.mod; main.go is a plain HTTP server; ScanDirectory/GetAST are stubs. This is the blocker for the entire project.

**Phase 5 (opengrep image):** opengrep Docker image (1.20.0) not yet available on Docker Hub; integration tests skip gracefully. Not a code blocker.

### Next Steps

1. **Phase 4 Redo:** Discuss → Plan → Execute the actual MCP server
   - Add `github.com/modelcontextprotocol/go-sdk` to go.mod
   - Rewrite `internal/server/server.go` using MCP SDK's server.AddTool()
   - Rewrite `cmd/opengrep-mcp/main.go` with MCP transport (StreamableHTTP or stdio)
   - Implement real ScanDirectory and GetAST handlers
   - Wire existing runner/parser into the real MCP tool handlers
2. **Phase 5:** Already has good backend config; will need server_test.go updated once Phase 4 is real

---

*State initialized: 2026-05-24*
*Reset to accurate state: 2026-05-25 after audit*
