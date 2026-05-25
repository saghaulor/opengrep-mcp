# opengrep-mcp: Semgrep MCP Server

## What This Is

A static Go binary that implements the Model Context Protocol (MCP) for Semgrep, exposing three tools (`scan_with_rule`, `scan_directory`, `get_ast`) that dispatch scans to a containerized Semgrep Pro engine via Docker. Built with the Gofr framework and Anthropic Go SDK for StreamableHTTP transport.

**Core Value:** Enable AI agents to perform code analysis via MCP without managing Semgrep Pro directly.

## Context

**Project Type:** Go library/service  
**Team:** Security  
**GitHub:** opengrep-mcp  

## Requirements

### Validated

- ✓ Static binary compiles (CGO_ENABLED=0) — Makefile has this
- ✓ Docker orchestration with graceful shutdown — internal/runner/runner.go
- ✓ Token handling (SEMGREP_APP_TOKEN env var, Docker env passing) — runner.go
- ✓ Normalized output schema (findings.go shape) — internal/schema/findings.go + parser.go
- ✓ Backend selection (SAST_ENGINE: semgrep-pro / opengrep) — Phase 5, internal/config/

### Active (not yet built)

- [ ] Actual MCP server using `github.com/modelcontextprotocol/go-sdk`
- [ ] MCP tool handlers: scan_with_rule (wired), scan_directory (stub), get_ast (stub)
- [ ] MCP protocol endpoint responding to tools/list and tools/call
- [ ] Integration into security_reviewer workflow

### Out of Scope

- Caching (v1: fresh scan every request)
- Multiple Semgrep tiers in v1 (pro only)

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| MCP SDK transport | Need actual MCP protocol — decide Gofr+SDK vs SDK-only in discuss-phase | ⬜ To be built |
| Docker CLI only (no SDK) | Simpler, fewer dependencies, better for CI/CD | ✓ runner.go |
| Graceful shutdown + timeout error handling | Safe container cleanup, clear error reporting | ✓ runner.go |
| Read-only /src + writable /tmp | Security posture: no data exfiltration via container | ✓ runner.go |
| Semgrep Pro only, pinned version (1.55.0) | Simplifies tier handling, ensures consistency | ✓ runner.go |
| Token handling: env var → Docker env | Secure token passing without logging | ✓ runner.go |
| Backend selection (SAST_ENGINE) | opengrep default, semgrep-pro opt-in | ✓ internal/config/ |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---

*Last updated: 2026-05-24 after initialization*
