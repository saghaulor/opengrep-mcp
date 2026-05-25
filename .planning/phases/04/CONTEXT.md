# Phase 4: Build opengrep-mcp Binary - Context

**Gathered:** 2026-05-25
**Status:** Ready for planning

<domain>
## Phase Boundary

A static `opengrep-mcp` Go binary implementing the Model Context Protocol (MCP) using `github.com/modelcontextprotocol/go-sdk`. Exposes two MCP tools (`scan_with_rule`, `scan_directory`) — and a third (`get_ast`) only if researcher confirms `--dump-ast` support. Tools wire to the existing `runner.RunScan` for Docker-based scan orchestration. Transport is **stdio** if semgrep/opengrep are confirmed self-contained binaries; researcher proposes architecture otherwise.

**What's good from prior work (keep):**
- `internal/runner/runner.go` — Docker CLI orchestration, graceful shutdown, r/o mounts, token handling
- `internal/runner/parser.go` — Semgrep JSON → schema.Finding normalization
- `internal/schema/findings.go` — Finding/ScanResult types
- `internal/config/backend.go` — Backend enum (semgrep-pro/opengrep), SAST_ENGINE, ImageRef()
- `Makefile` — static build target (CGO_ENABLED=0)

**What needs replacing (rewrite):**
- `cmd/opengrep-mcp/main.go` — currently stdlib net/http with /health only; must use MCP SDK
- `internal/server/server.go` — custom Tool struct, no SDK, stubs; must use MCP SDK tool registration
- `internal/server/server_test.go` — nil checks, not protocol behavior; must test real handler logic
- `go.mod` — zero external deps; must declare github.com/modelcontextprotocol/go-sdk

**In scope:**
- Replace main.go and server.go with real MCP SDK integration
- Two confirmed tools: `scan_with_rule`, `scan_directory`
- Third tool `get_ast`: implement if `--dump-ast` confirmed; drop entirely if not (update REQ-mcp-O2)
- TDD: add SDK to go.mod first, write RED tests, then implement GREEN

**Out of scope:**
- Caching (v1: fresh scan every request)
- Multiple tiers in v1 (pro only)
- Phase 4b integration into /security-review workflow (separate phase)

</domain>

<decisions>
## Implementation Decisions

### MCP Library & Framework
- **D-01:** Use `github.com/modelcontextprotocol/go-sdk` — official Go SDK from MCP spec authors. No alternatives.
- **D-02:** Drop Gofr — MCP SDK handles the protocol. No web framework needed for either transport.

### Transport
- **D-03:** **Primary:** stdio transport, contingent on researcher confirming semgrep and opengrep are self-contained binaries (no Python runtime or separate container required).
- **D-04:** **Fallback:** If semgrep/opengrep require Docker containers, researcher proposes the deployment architecture (e.g., StreamableHTTP with Docker socket mount, or host-native binary calling Docker). Do not default to the old Gofr+StreamableHTTP decision — that was never implemented and may not be the right fit.

### Tool Set
- **D-05:** Two confirmed tools: `scan_with_rule(path, rule, tier, timeout_seconds)`, `scan_directory(path, rules, tier, timeout_seconds)`.
- **D-06:** `get_ast` — researcher investigates `--dump-ast` support in both semgrep and opengrep.
  - If supported: implement; researcher determines output schema format.
  - If not supported: drop entirely. Update REQ-mcp-O2 to "two MCP tools registered."
- **D-07:** No stub for `get_ast` — either implement it properly or remove it from scope.

### scan_directory Semantics
- **D-08:** `rules` field is **required** in ScanDirectoryInput JSON schema — caller must supply a ruleset (e.g., `"p/owasp-top-ten"`, a local YAML path). No default, no `--config auto` fallback.
- **D-09:** Reuse `runner.RunScan` for scan_directory — `path` = directory path, `ruleYAML` = caller-supplied `rules` value. No new runner method needed.

### TDD Approach
- **D-10:** Add `github.com/modelcontextprotocol/go-sdk` to `go.mod` as Task 0 (scaffolding, not implementation). Then write RED tests that import the SDK and fail. Then implement GREEN.
- **D-11:** Test both layers:
  - **Unit:** tool handler logic (ValidateTier, ScanWithRule, ScanDirectory business logic, runner integration)
  - **Integration:** MCP protocol behavior (tools/list, tools/call)
- **D-12:** Integration test approach is transport-dependent:
  - If stdio: use SDK's in-process test client/transport if available (researcher confirms pattern)
  - If StreamableHTTP: TestMain spins up server on random port; tests send real HTTP requests

### Existing Decisions (carried forward, unchanged)
- **D-13:** Docker CLI only — no Docker SDK. (runner.go)
- **D-14:** Graceful shutdown: docker stop → kill on timeout. (runner.go)
- **D-15:** Read-only /src mount + writable /tmp. (runner.go)
- **D-16:** Token: read from `SEMGREP_APP_TOKEN` env at startup, pass via Docker `-e` flag, never logged. (runner.go)
- **D-17:** Tier validation: `"pro"` only in v1; invalid tiers return structured error before container invocation. (REQ-mcp-O3)
- **D-18:** Backend selection via `SAST_ENGINE` env var; opengrep default, semgrep-pro opt-in. (internal/config/)
- **D-19:** Docker images pinned: `returntocorp/semgrep:1.55.0` (semgrep-pro), `opengrep/opengrep:1.20.0` (opengrep). (internal/config/backend.go ImageRef())

### Claude's Discretion
- Exact MCP SDK API usage (server initialization, tool registration call signatures) — follow SDK docs, no user preference.
- Error type/code to return for tier validation — use whatever the MCP SDK's error model expects.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### MCP SDK
- `go.mod` — module declaration; researcher must add `github.com/modelcontextprotocol/go-sdk` here
- https://github.com/modelcontextprotocol/go-sdk — official Go MCP SDK; researcher must read current API docs, confirm stdio and StreamableHTTP transport initialization patterns, and check for in-process test helpers

### Existing Code (MUST read before touching anything)
- `internal/runner/runner.go` — RunScan signature, error handling, Docker invocation; server.go must call this
- `internal/runner/parser.go` — ParseAndNormalize; understand what it already handles
- `internal/schema/findings.go` — Finding and ScanResult types; all tool handlers return these
- `internal/config/backend.go` — Backend enum and ImageRef(); runner depends on this
- `cmd/opengrep-mcp/main.go` — REPLACE this file; current content is wrong
- `internal/server/server.go` — REPLACE this file; current content is wrong

### Requirements
- `.planning/ROADMAP.md` §Phase 4 — REQ-mcp-O1 through O8; note REQ-mcp-O2 may be updated to "two tools" if get_ast is dropped
- `.planning/PROJECT.md` — validated vs. active requirements

### Research Questions for Researcher
1. Is `semgrep` (returntocorp/semgrep) now a self-contained binary, or does it still require Python?
2. Is `opengrep` (opengrep/opengrep) a self-contained binary?
3. Does semgrep support `--dump-ast`? Does opengrep? What format does it output?
4. What is the correct go-sdk API for registering tools and starting an MCP server with stdio transport?
5. Does go-sdk provide in-process test helpers for unit-testing MCP handlers?

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `internal/runner/runner.go` — `RunScan(ctx, workspace, ruleYAML, tier, timeoutSecs)` is the main entry point; both scan_with_rule and scan_directory call this with different args
- `internal/runner/parser.go` — `ParseAndNormalize(rawJSON string)` converts Semgrep output to `[]schema.Finding`; already handles taint detection, position mapping, error reporting
- `internal/schema/findings.go` — `Finding` and `ScanResult` types; these are the canonical output shape; do not change them
- `internal/config/backend.go` — `RunnerConfig` struct, `Backend.ImageRef()` method; runner is constructed with this at startup

### Established Patterns
- Docker invocation: `exec.CommandContext` with timeout context — no Docker SDK, no third-party runner
- Token security: read once at startup, stored in RunnerConfig, passed via Docker `-e` flag only
- Backend selection: env var at process startup, immutable for the lifetime of the server
- Error handling: errors are returned in `ScanResult.Error` field (not panics, not HTTP status codes)

### Integration Points
- New `main.go` initializes: (1) read env vars, (2) construct RunnerConfig, (3) construct Runner, (4) register MCP tools with handlers that call runner methods, (5) start MCP transport
- New `server.go` (or equivalent): tool handlers are thin wrappers — validate input, call `runner.RunScan`, return `*schema.ScanResult`
- `internal/mcp/` directory exists but is empty — can be used for MCP-specific types if needed

</code_context>

<specifics>
## Specific Ideas

- The previous CONTEXT.md (2026-05-23) locked Gofr + StreamableHTTP — **that decision is reversed**. Gofr is dropped. Transport is research-gated.
- The user's mental model for containerized deployment: two containers (MCP server + semgrep/opengrep). If research confirms this is needed, the researcher should propose how the two containers communicate and how Docker-in-Docker (or socket mounting) is avoided.
- "go ahead with stdio if semgrep/opengrep are self-contained" — user is explicitly comfortable with this simpler design.

</specifics>

<deferred>
## Deferred Ideas

- Phase 4b: Integrate opengrep-mcp into `/security-review` slash command workflow — explicitly out of scope for this phase
- Observability / metrics (Gofr benefit) — deferred; MCP SDK lacks Gofr's middleware, but that's acceptable for v1
- Caching scan results — deferred to future phase
- Multiple tier support beyond "pro" — deferred

</deferred>

---

*Phase: 04-build-opengrep-mcp-binary*
*Context gathered: 2026-05-25*
*Supersedes: prior CONTEXT.md from 2026-05-23 (Gofr+StreamableHTTP decision reversed)*
