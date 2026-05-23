# opengrep-mcp: Phase 4a Build

Static MCP server binary that dispatches security scans to Semgrep Pro via Docker.

## Phase 4a (This Phase)

Build the opengrep-mcp binary with:
- Gofr framework + MCP SDK StreamableHTTP transport
- Three MCP tools: `scan_with_rule`, `scan_directory`, `get_ast`
- Docker CLI orchestration (read-only /src, graceful shutdown, timeout handling)
- Semgrep Pro token handling + leak verification
- Output normalization to findings schema

## Plans

Three TDD plans in `.planning/phases/04/`:

1. **04-01-PLAN.md** (Wave 1): MCP server foundation, tool registration, tier validation
   - Tasks: RED → GREEN → REFACTOR
   - Exit: Static binary, three tools, JSON schemas

2. **04-02-PLAN.md** (Wave 2): Docker orchestration, output parsing, timeout
   - Tasks: RED → GREEN → REFACTOR
   - Exit: Container lifecycle, read-only mounts, normalized findings

3. **04-03-PLAN.md** (Wave 2): Token handling, final integration
   - Tasks: RED → GREEN → REFACTOR
   - Exit: Token env var, leak test, static binary verified

## Quick Start

```bash
cd /home/saghaulor/code/opengrep-mcp

# First-day work: verify Semgrep version
docker pull returntocorp/semgrep:1.55.0 && echo "Version OK"

# Execute Phase 4a (all three plans)
/gsd-execute-phase 4
```

## Structure

```
opengrep-mcp/
├── go.mod                      # Gofr + MCP SDK
├── Makefile                    # build, test, install, clean
├── cmd/opengrep-mcp/main.go    # Gofr HTTP server entrypoint
├── internal/
│   ├── schema/findings.go      # Normalized finding types
│   ├── server/                 # MCP tool handlers
│   │   ├── server.go           # Three tools: scan_with_rule, scan_directory, get_ast
│   │   └── server_test.go      # Tier validation + schema tests
│   └── runner/                 # Docker orchestration (Plan 02)
│       ├── runner.go           # RunScan() with timeout + graceful shutdown
│       ├── runner_test.go      # Container lifecycle tests
│       ├── parser.go           # Semgrep JSON parsing (Plan 02)
│       └── parser_test.go      # Output normalization tests
└── .planning/phases/04/
    ├── CONTEXT.md              # 23 locked decisions (D-01 through D-23)
    ├── 04-01-PLAN.md           # MCP foundation
    ├── 04-02-PLAN.md           # Docker + output
    └── 04-03-PLAN.md           # Token handling
```

## Architecture (Phase 4a)

```
Gofr HTTP Server (port 8000)
    ↓
MCP StreamableHTTP Transport
    ↓
Three MCP Tools (handlers in internal/server/)
    ├─ scan_with_rule(rule_yaml, paths, tier, timeout_seconds)
    ├─ scan_directory(path, tier, timeout_seconds)
    └─ get_ast(path, timeout_seconds)
    ↓
Docker CLI (Plan 02)
    ↓
Semgrep Pro Container (returntocorp/semgrep:1.55.0)
    ↓
JSON Parser (Plan 02)
    ↓
Normalized Findings Schema
```

## Key Decisions

- **D-21/D-22:** Gofr + MCP SDK StreamableHTTP transport (HTTP server in container)
- **D-03:** Docker CLI only (no SDK) via Bash invocation
- **D-04/D-05:** Graceful shutdown (docker stop → docker kill) + error on timeout
- **D-06:** Read-only /src mount + writable /tmp
- **D-09/D-10:** Semgrep Pro only, pinned to `semgrep:1.55.0`
- **D-11/D-12/D-13:** Token handling via env var, no logging, unit test verification

## Next Phase (4b)

After Phase 4a ships: Return to security_reviewer/ session to execute Phase 4b integration (wire opengrep-mcp into `/security-review` slash command).

---

**Phase 4a Status:** Ready for execution
**Created:** 2026-05-23
**Execute with:** `/gsd-execute-phase 4` in this directory
