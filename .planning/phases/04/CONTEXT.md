# Phase 4a: opengrep-mcp server + Semgrep Pro container - Context

**Gathered:** 2026-05-23
**Status:** Ready for execution

<domain>
## Phase Boundary

A static `opengrep-mcp` binary (built with Gofr framework + Anthropic go-sdk for StreamableHTTP transport) that exposes a single MCP server with three tools (`scan_with_rule`, `scan_directory`, `get_ast`). The server dispatches scans to a containerized Semgrep Pro engine via the Docker CLI, mounts workspaces read-only, kills containers on timeout, returns normalized findings in the `internal/schema/findings.go` shape, and never logs the `SEMGREP_APP_TOKEN`.

**Critical change from ROADMAP:** opengrep-mcp source code lives in a **separate directory outside this repo** (not a two-module monorepo as originally scoped). Phase 4 splits into two sub-phases:
- **Phase 4a (THIS PHASE):** Build opengrep-mcp binary with Gofr + MCP SDK for StreamableHTTP transport, three tools, Docker orchestration, Semgrep Pro integration.
- **Phase 4b (in security_reviewer session):** Integrate opengrep-mcp into the `/security-review` slash command workflow (wiring to Phase 3 agents and Phase 2 hooks).

**In scope (Phase 4a):**
- Gofr web framework + Anthropic go-sdk for StreamableHTTP MCP transport
- Three MCP tools: `scan_with_rule(path, rule, tier, timeout_seconds)`, `scan_directory(path, tier, timeout_seconds)`, `get_ast(path, timeout_seconds)`
- Common core inputs (path, tier, timeout) with tool-specific extras
- Docker CLI orchestration: graceful shutdown (docker stop + kill), read-only /src, writable /tmp, lazy cleanup (rm only on success)
- Tier validation: v1 only supports `tier: "pro"`; invalid tiers return structured error immediately
- Semgrep Pro token handling: read `SEMGREP_APP_TOKEN` from environment at server startup; pass via Docker env var; unit test verifies token never in stdout/stderr
- Output schema: normalize Semgrep raw JSON to `internal/schema/findings.go` shape (selective mapping: known fields only)
- Error handling: timeout returns error object (not partial results); container failures return full error details from Semgrep
- Timeout strategy: default timeout (e.g., 60s) + per-request override via MPC input
- Container image: use public `returntocorp/semgrep` image, pinned to specific version (e.g., `semgrep:1.55.0`)
- No caching in v1 (every request runs fresh scan)
- Path handling: relative to workspace root (matches cartographer output format)

</domain>

<decisions_summary>
## Key Implementation Decisions (23 locked)

See canonical references below for full decision catalog. Highlights:

- **D-01/D-02:** Architecture and phase split (build 4a, integrate 4b)
- **D-03:** Docker CLI only (no SDK)
- **D-04/D-05:** Graceful shutdown + timeout error handling
- **D-06:** Read-only /src + writable /tmp
- **D-09/D-10:** Semgrep Pro only, pinned version `semgrep:1.55.0`
- **D-11/D-12/D-13:** Token handling: env var source, Docker env passing, unit test verification
- **D-21/D-22:** Gofr framework + MCP SDK StreamableHTTP transport

</decisions_summary>

<canonical_refs>
## Canonical References

**MUST READ before execution:**

- Phase 4 ROADMAP: https://github.com/security_reviewer ROADMAP.md §Phase 4
- Requirements REQ-mcp-O1 through O8
- HAND_OFF.md §3.8 (opengrep-mcp contract)
- https://github.com/modelcontextprotocol/go-sdk — MCP SDK with StreamableHTTP
- https://github.com/gofr-dev/gofr — Gofr web framework

</canonical_refs>

<success_criteria>
## Phase 4a Exit Criteria

All three plans (04-01, 04-02, 04-03) must pass:

1. **Plan 04-01 (MCP foundation):** Static binary, three tools, tier validation, JSON schemas
2. **Plan 04-02 (Docker + output normalization):** Container orchestration, read-only mounts, timeout, parsed findings
3. **Plan 04-03 (Token handling):** Token env var, Docker env passing, token leak test passes

Then: All tests pass (`go test ./...`), binary builds static (`file bin/opengrep-mcp` shows "statically linked"), ready for Phase 4b integration.

</success_criteria>

---

*Phase: 04a-opengrep-mcp (BUILD)*
*Context bootstrap: 2026-05-23*
*Execute with: `/gsd-execute-phase 4` (will run all three plans in sequence)*
