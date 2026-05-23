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

- ✓ Static binary compiles (CGO_ENABLED=0) — Phase 4a
- ✓ MCP server with three tools (scan_with_rule, scan_directory, get_ast) — Phase 4a  
- ✓ Tier validation (only pro tier accepted) — Phase 4a
- ✓ Docker orchestration with graceful shutdown — Phase 4b
- ✓ Token handling (SEMGREP_APP_TOKEN env var, Docker env passing) — Phase 4c
- ✓ Normalized output schema (findings.go shape) — Phase 4b

### Active

- [ ] Integration into security_reviewer workflow
- [ ] Support for additional scanning modes

### Out of Scope

- Caching (v1: fresh scan every request)
- Multiple Semgrep tiers in v1 (pro only)

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Gofr + Anthropic Go SDK | StreamableHTTP MCP support, lightweight HTTP framework | ✓ Implemented |
| Docker CLI only (no SDK) | Simpler, fewer dependencies, better for CI/CD | ✓ Implemented |
| Graceful shutdown + timeout error handling | Safe container cleanup, clear error reporting | ✓ Implemented |
| Read-only /src + writable /tmp | Security posture: no data exfiltration via container | ✓ Implemented |
| Semgrep Pro only, pinned version (1.55.0) | Simplifies tier handling, ensures consistency | ✓ Implemented |
| Token handling: env var → Docker env | Secure token passing without logging | ✓ Implemented |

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
