# opengrep-mcp Project State

## Accumulated Context

### Project Metadata

- **Name:** opengrep-mcp
- **Type:** Go library/service — Semgrep MCP Server
- **Language:** Go 1.21+
- **Status:** Phase 4 complete, Phase 5 Wave 1 in progress

### Roadmap Evolution

- 2026-05-23: Phase 4 (opengrep-mcp-mcp server) initiated with three sub-plans
- 2026-05-23: Plan 04-01 (MCP Foundation) completed
- 2026-05-23: Plan 04-02 (Docker Orchestration & Output Normalization) completed
- 2026-05-23: Plan 04-03 (Secure Token Handling) completed
- 2026-05-24: Project initialized with ROADMAP.md, PROJECT.md, REQUIREMENTS.md
- 2026-05-24: Phase 5 (Add Support for opengrep) added to roadmap

### Key Technical Decisions

1. **Gofr + Anthropic Go SDK:** StreamableHTTP MCP transport, lightweight HTTP framework
2. **Docker CLI Only:** No SDK dependency, simpler for CI/CD
3. **Graceful Shutdown:** `docker stop` + `docker kill` pattern for clean container cleanup
4. **Read-Only Mounts:** /src read-only, /tmp writable for security posture
5. **Semgrep Pro Only (v1):** Single tier simplifies validation, v2 can add more
6. **Token via Env Var:** Secure passing to Docker without logging concerns
7. **Static Binary:** CGO_ENABLED=0 for portability

### Phase 5 Progress

- 2026-05-24: Plan 05-01 (Backend Configuration Infrastructure) initiated and completed
  - Backend selector enum with Semgrep Pro and opengrep support
  - Runner refactored for backend-aware configuration
  - Main.go updated with SAST_ENGINE env var selection
  - 41 tests passing (12 backend + 25 runner + 4 server)
  - Phase 4 regression verified (100% backward compatible)

### Active Blockers

**Code-level:** None — Plan 05-01 complete with all tests passing  
**Deployment-level:** opengrep Docker image availability (code assumes 1.20.0 exists; requires verification)

### Next Steps

1. Phase 5 Wave 1: Verify opengrep Docker image availability or confirm alternate version/registry
2. Phase 5 Wave 1: Add integration tests with real Docker for opengrep backend
3. Phase 5 Wave 1: Smoke test both backends with sample code + rules
4. Phase 5 Wave 2+: Per-request backend selection (extend MCP schema)

### Phase 5 Plan 1 Completion Evidence

**Completed Plan:**
- ✓ 05-01: Backend Configuration Infrastructure (TDD, 41 tests passing)

**Test Coverage:**
- ✓ 12 backend configuration tests (enum, validation, image routing)
- ✓ 6 backend-aware runner tests (conditional token, image selection)
- ✓ 6 startup configuration tests (env var parsing, defaults, validation)
- ✓ 13 Phase 4 regression tests (backward compatibility verified)

**Code Deliverables:**
- ✓ `internal/config/backend.go` — Backend enum with ImageRef() and Validate()
- ✓ `internal/config/backend_test.go` — 12 unit tests
- ✓ `internal/runner/runner.go` — Refactored with RunnerConfig support
- ✓ `internal/runner/runner_test.go` — Extended with 12 new tests
- ✓ `cmd/opengrep-mcp/main.go` — Backend selection from SAST_ENGINE env var
- ✓ `.planning/phases/05/05-01-SUMMARY.md` — Execution summary

**Known Issues:**
- ⚠ opengrep Docker image (1.20.0) not yet available; deployment concern only

### Phase 4 Completion Evidence

**Completed Plans:**
- ✓ 04-01: MCP Foundation (3 tools, tier validation, static binary)
- ✓ 04-02: Docker Orchestration (graceful shutdown, mount strategy, normalized output)
- ✓ 04-03: Token Handling (env var source, Docker env passing, leak detection)

**Test Coverage:**
- ✓ Tool registration tests
- ✓ Schema validation tests
- ✓ Tier validation tests
- ✓ Token leak detection tests

**Deliverables:**
- ✓ Static binary: `bin/opengrep-mcp`
- ✓ Source code: cmd/, internal/
- ✓ Dockerfile: Container for deployment
- ✓ Makefile: Build automation
- ✓ Test suite: 4+ passing tests

---

*State initialized: 2026-05-24*
*Last updated: 2026-05-24 after Phase 5 Plan 1 completion*
