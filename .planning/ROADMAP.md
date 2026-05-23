# opengrep-mcp Roadmap

## Milestone 1: Build & Integrate Semgrep MCP Server

### Phase 4: Build opengrep-mcp Binary

**Goal:** Deliver a static Go binary implementing MCP for Semgrep with three tools (scan_with_rule, scan_directory, get_ast), Docker orchestration, and secure token handling.

**Status:** In Progress (3 plans completed)

**Requirements:**
- REQ-mcp-O1: Static binary compiles
- REQ-mcp-O2: Three MCP tools registered  
- REQ-mcp-O3: Tier validation (pro only)
- REQ-mcp-O4: Docker orchestration
- REQ-mcp-O5: Graceful shutdown
- REQ-mcp-O6: Read-only mounts
- REQ-mcp-O7: Normalized output schema
- REQ-mcp-O8: Secure token handling

**Success Criteria:**

1. MCP server compiles to static binary (`file bin/opengrep-mcp` shows "statically linked")
2. All three MCP tools registered with correct JSON schemas
3. Tier validation rejects invalid tiers immediately
4. Docker containers mount /src read-only and /tmp writable
5. Timeout handling returns error (not partial results)
6. Token never appears in stdout/stderr logs
7. All unit tests passing (`go test ./...`)
8. Binary works end-to-end: receives MCP request → runs Docker → normalizes output

#### Plan 04-01: MCP Foundation

*Status: Complete ✓*

Build the MCP server foundation with three tools and tier validation.

- Static binary with Gofr + Anthropic Go SDK
- Tool registration: scan_with_rule, scan_directory, get_ast
- Tier validation (pro only)
- JSON schemas for all tools

#### Plan 04-02: Docker Orchestration & Output Normalization

*Status: Complete ✓*

Implement Docker integration and output normalization.

- Docker CLI orchestration (graceful shutdown, timeout)
- Read-only /src, writable /tmp mount strategy
- Normalize Semgrep JSON to findings.go schema
- Error handling for timeouts and container failures

#### Plan 04-03: Secure Token Handling

*Status: Complete ✓*

Implement secure SEMGREP_APP_TOKEN handling.

- Read token from environment at startup
- Pass token via Docker env var (not command line)
- Token leak detection tests
- Binary verification (no token in binary)

---

### Phase 5: Add Support for opengrep

**Goal:** [To be detailed after /gsd-discuss-phase 5]

**Status:** Pending

**Requirements:**
- [To be gathered]

**Success Criteria:**
- [To be defined]

---

## Project Structure

```
.planning/
├── PROJECT.md                    # Project context and goals
├── REQUIREMENTS.md               # Detailed requirements with REQ-IDs
├── ROADMAP.md                   # This file
├── STATE.md                     # Project memory and evolution
├── config.json                  # GSD workflow configuration
├── research/                    # Domain and technical research
└── phases/
    ├── 04/                      # Phase 4: Build opengrep-mcp
    │   ├── CONTEXT.md
    │   ├── 04-01-PLAN.md
    │   ├── 04-01-SUMMARY.md
    │   ├── 04-02-PLAN.md
    │   ├── 04-02-SUMMARY.md
    │   ├── 04-03-PLAN.md
    │   └── 04-03-SUMMARY.md
    └── 05/                      # Phase 5: Add support for opengrep
        └── [Plans to be created]
```

---

*Roadmap created: 2026-05-24*
*Next: `/gsd-discuss-phase 5` to gather context for Phase 5*
