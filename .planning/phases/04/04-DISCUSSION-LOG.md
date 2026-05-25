# Phase 4: Build opengrep-mcp Binary - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-05-25
**Phase:** 04-build-opengrep-mcp-binary
**Areas discussed:** MCP transport + framework, get_ast implementation, scan_directory semantics, TDD approach for MCP

---

## MCP Transport + Framework

| Option | Description | Selected |
|--------|-------------|----------|
| stdio | Binary called by Claude via stdin/stdout. Simpler, no HTTP server needed. | ✓ (conditional) |
| StreamableHTTP | Long-running HTTP service MCP clients connect to. Needed for Docker/K8s. | Fallback if needed |
| Both | Support both transports, select via flag. | |

**User's choice:** stdio if semgrep/opengrep are confirmed self-contained binaries. Researcher decides fallback if Docker containers are still needed.

**Notes:** User originally wanted StreamableHTTP for containerized deployment (imagined MCP server + separate opengrep container). Realized stdio is simpler if the tools are self-contained. Not certain about semgrep's current packaging — research required. Mental model for container scenario: two separate containers, but wasn't sure how they'd integrate.

---

| Option | Description | Selected |
|--------|-------------|----------|
| Native binary calls Docker | opengrep-mcp runs on host, invokes Docker for scans. Natural fit for stdio. | ✓ (if self-contained) |
| All-in-Docker stack | opengrep-mcp in container with Docker socket mount. Requires HTTP transport. | Researcher decides |
| Researcher decides | If self-contained isn't viable, researcher proposes architecture. | ✓ (fallback) |

---

| Option | Description | Selected |
|--------|-------------|----------|
| Drop Gofr, use MCP SDK only | MCP SDK handles protocol. No web framework needed. | ✓ |
| Keep Gofr | Observability/performance benefits. | |

**User's choice:** Drop Gofr — if MCP SDK handles it, no need for the framework overhead.

**Notes:** User was initially attracted to Gofr's observability benefits. Agreed to drop it once it was clear the MCP SDK handles protocol concerns.

---

| Option | Description | Selected |
|--------|-------------|----------|
| github.com/modelcontextprotocol/go-sdk | Official Go SDK, maintained by MCP spec authors. | ✓ |
| Researcher evaluates alternatives | Compare community libraries (e.g., mark3labs/mcp-go). | |

**User's choice:** Official SDK — no investigation of alternatives needed.

---

## get_ast Implementation

| Option | Description | Selected |
|--------|-------------|----------|
| Researcher investigates --dump-ast | Verify semgrep/opengrep support, format, stability. | ✓ |
| Stub for now, defer to future phase | Register tool, return structured error. | |

**User's choice:** Researcher investigates.

---

| Option | Description | Selected |
|--------|-------------|----------|
| Raw JSON string in ScanResult | Return AST as JSON string in new ScanResult field. | |
| Structured AST in Finding shape | Map AST nodes to Finding — awkward fit. | |
| Researcher decides format | Based on what --dump-ast actually outputs. | ✓ |

---

| Option | Description | Selected |
|--------|-------------|----------|
| Stub is acceptable for Phase 4 | Register tool, return "not yet supported" error. | |
| Block Phase 4 until get_ast is real | Don't ship until it works. | |
| Drop get_ast if unsupported | Remove entirely, update REQ-mcp-O2 to two tools. | ✓ |

**User's choice:** Drop it entirely if --dump-ast isn't supported. The original intent was AST traversal for issue identification — a stub doesn't serve that purpose.

**Notes:** User wasn't sure of original intent for get_ast. Said "if it's not supported, then drop it." Confirmed preference: update REQ-mcp-O2 to two tools rather than replace with another tool or ship a stub.

---

## scan_directory Semantics

| Option | Description | Selected |
|--------|-------------|----------|
| --config auto | semgrep infers best ruleset automatically. | |
| --config p/default or pinned ruleset | Specific, reproducible ruleset. Researcher picks. | |
| Caller supplies ruleset | Optional rules param; fallback to --config auto if omitted. | ✓ |

**User's choice:** Caller supplies the ruleset.

---

| Option | Description | Selected |
|--------|-------------|----------|
| Required field | No default. Caller must supply. | ✓ |
| Optional with --config auto fallback | Convenient but hides what's running. | |
| Optional with pinned default | Predictable but couples server to a ruleset choice. | |

**User's choice:** Required field — explicit over magic.

---

| Option | Description | Selected |
|--------|-------------|----------|
| Reuse RunScan (path=dir, ruleYAML=caller rules) | No new runner method. | ✓ |
| New RunScanDirectory method | Cleaner interface, duplicates most of RunScan. | |
| Researcher decides | Confirm CLI flags first. | |

**User's choice:** Reuse RunScan — path carries the directory, ruleYAML carries the caller-supplied ruleset.

---

## TDD Approach for MCP

| Option | Description | Selected |
|--------|-------------|----------|
| Test handler logic, not protocol | Unit tests for business logic only. | |
| Test MCP protocol layer | SDK test helpers for tools/list and tools/call. | |
| Both layers | Unit tests + at least one protocol integration test. | ✓ |

---

| Option | Description | Selected |
|--------|-------------|----------|
| SDK's in-process test client | No network needed, if SDK provides this. | ✓ (if stdio) |
| Spin up server in test, hit with HTTP | TestMain starts server on random port. | ✓ (if HTTP) |
| Mock MCP transport layer | Fragile against SDK changes. | |

**User's choice:** Transport-dependent — in-process if SDK provides it (stdio case), real HTTP server in tests (StreamableHTTP case).

---

| Option | Description | Selected |
|--------|-------------|----------|
| Add SDK to go.mod first, then RED tests | Scaffolding first, then tests that fail, then implementation. | ✓ |
| Build tags, add SDK later | Tag tests //go:build integration. Extra ceremony. | |

**User's choice:** Add SDK to go.mod as Task 0 (scaffolding), then RED tests, then GREEN.

---

## Claude's Discretion

- Exact MCP SDK API usage (server init, tool registration signatures) — follow SDK docs
- Error type for tier validation — use MCP SDK's error model

## Deferred Ideas

- Phase 4b: Integration into /security-review slash command workflow
- Gofr observability middleware — may revisit in later phase if needed
- Scan result caching — future phase
- Multiple tier support beyond "pro" — future phase
