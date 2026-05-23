# opengrep-mcp Project State

## Accumulated Context

### Project Metadata

- **Name:** opengrep-mcp
- **Type:** Go library/service — Semgrep MCP Server
- **Language:** Go 1.21+
- **Status:** Phase 4 complete, Phase 5 pending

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

### Active Blockers

None — Phase 4 complete, ready for Phase 5 planning.

### Next Steps

1. `/gsd-discuss-phase 5` — Gather context for "Add Support for opengrep" phase
2. Define scope, goals, and success criteria for Phase 5
3. Plan and execute Phase 5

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
*Last updated: 2026-05-24 after project initialization*
