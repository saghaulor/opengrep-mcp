# opengrep-mcp: Multi-Backend SAST Engine

Static MCP server binary that dispatches security scans via Docker to multiple configurable backends:
**Semgrep Pro** (proprietary, token-based) or **opengrep** (open-source, no token required).

## What is opengrep-mcp?

opengrep-mcp is a Model Context Protocol (MCP) server that integrates Static Application Security Testing (SAST) into Claude and other AI assistants. It exposes three MCP tools that run security scans against source code using your choice of backend:

- **Semgrep Pro**: Advanced rule detection with commercial support
- **opengrep**: Open-source alternative with community features

Both backends produce identical Finding output, so your code and clients remain unchanged when switching.

## Supported Backends

| Aspect | Semgrep Pro | opengrep |
|--------|-------------|----------|
| Image | `returntocorp/semgrep:1.55.0` | `opengrep/opengrep:1.20.0` |
| License | Proprietary | LGPL-2.1 (Open Source) |
| Token Required | Yes (SEMGREP_APP_TOKEN) | No |
| Rule Detection | Advanced (taint, data flow) | Advanced (taint, data flow) |
| Cost | Commercial | Free |
| Community | Semgrep.dev | GitHub/Community |
| Default | Semgrep Pro (Phase 4) | **opengrep (Phase 5+)** |

**Phase 5 Breaking Change:** Default backend changed from Semgrep Pro to opengrep for forward-looking deployment without commercial dependencies. See [DEPLOYMENT.md](DEPLOYMENT.md) "Upgrading from Phase 4 → Phase 5" section.

## Quick Start

### Default: opengrep (no token needed)

```bash
# Set backend (defaults to opengrep if unset)
export SAST_ENGINE=opengrep

# Build and run
cd /home/saghaulor/code/opengrep-mcp
make build
./bin/opengrep-mcp
```

### Alternative: Semgrep Pro (with token)

```bash
# Set backend and token
export SAST_ENGINE=semgrep-pro
export SEMGREP_APP_TOKEN=your_token_here

# Build and run
cd /home/saghaulor/code/opengrep-mcp
make build
./bin/opengrep-mcp
```

For complete deployment instructions, see [DEPLOYMENT.md](DEPLOYMENT.md).

## Quick Start

```bash
cd /home/saghaulor/code/opengrep-mcp

# First-day work: verify Semgrep version
docker pull returntocorp/semgrep:1.55.0 && echo "Version OK"

# Execute Phase 4a (all three plans)
/gsd-execute-phase 4
```

## Project Structure

```
opengrep-mcp/
├── go.mod                              # Gofr + MCP SDK dependencies
├── go.sum                              # Dependency checksums
├── Makefile                            # build, test, install, clean
├── Dockerfile                          # Container image (Phase 4)
├── README.md                           # This file
├── DEPLOYMENT.md                       # Deployment & setup guide (Phase 5)
├── cmd/opengrep-mcp/main.go            # Gofr HTTP server entrypoint
├── internal/
│   ├── config/
│   │   ├── backend.go                  # Backend enum (semgrep-pro, opengrep) + routing
│   │   └── backend_test.go             # 12 unit tests for backend selection
│   ├── schema/findings.go              # Normalized finding types
│   ├── server/
│   │   ├── server.go                   # Three tools: scan_with_rule, scan_directory, get_ast
│   │   └── server_test.go              # Tier validation + schema tests
│   └── runner/
│       ├── runner.go                   # Backend-aware RunScan() with graceful shutdown
│       ├── runner_test.go              # Unit + Phase 4 regression tests
│       ├── opengrep_integration_test.go # Integration tests for both backends
│       ├── parser.go                   # Output normalization (Semgrep/opengrep JSON → Finding)
│       └── parser_test.go              # Parser tests
└── .planning/
    ├── PROJECT.md
    ├── ROADMAP.md                      # Phase 4-5 roadmap
    ├── REQUIREMENTS.md                 # REQ-backend-O1..O6
    ├── STATE.md                        # Project execution history
    ├── phases/04/                      # Phase 4: MCP Foundation
    │   ├── CONTEXT.md
    │   ├── 04-01-PLAN.md
    │   ├── 04-01-SUMMARY.md
    │   ├── 04-02-PLAN.md
    │   ├── 04-02-SUMMARY.md
    │   ├── 04-03-PLAN.md
    │   └── 04-03-SUMMARY.md
    └── phases/05/                      # Phase 5: Multi-Backend Support
        ├── RESEARCH.md                 # Backend architecture research
        ├── 05-01-PLAN.md
        ├── 05-01-SUMMARY.md
        ├── 05-02-PLAN.md
        ├── 05-02-SUMMARY.md
        ├── 05-03-PLAN.md
        └── 05-03-SUMMARY.md
```

## Architecture: Backend Selector Pattern

```
MCP Client Request (Claude, etc.)
    ↓
Gofr HTTP Server (port 8000, StreamableHTTP transport)
    ↓
Three MCP Tools (all support both backends)
├─ scan_with_rule(rule_yaml, paths, tier, timeout_seconds)
├─ scan_directory(path, tier, timeout_seconds)
└─ get_ast(path, timeout_seconds)
    ↓
Backend Selector (SAST_ENGINE env var)
├─ semgrep-pro  → returntocorp/semgrep:1.55.0 + SEMGREP_APP_TOKEN
└─ opengrep     → opengrep/opengrep:1.20.0 (no token needed)
    ↓
Docker CLI Orchestration
├─ Mount /src as read-only
├─ Mount /tmp as writable
└─ 60s timeout with graceful shutdown
    ↓
Scanner Container (Docker)
    ↓
JSON Output Parser
    ↓
Normalized Finding Schema
    ↓
MCP Response
```

**Key Design:** The MCP tool implementations are unchanged between backends—the backend selector runs at the Runner level. This means you can switch backends by changing a single environment variable without modifying client code.

## MCP Tools

All three tools are compatible with both Semgrep Pro and opengrep:

### `scan_with_rule`

Scan code using a custom Semgrep rule (YAML format).

**Input:**
- `rule_yaml`: Semgrep rule definition (YAML string)
- `paths`: Relative paths to scan (array)
- `tier`: Access tier (`pro` only in v1)
- `timeout_seconds`: Scan timeout (default 60)

**Output:**
- Array of `Finding` objects (see schema section)

### `scan_directory`

Scan a directory using Semgrep's built-in rule library.

**Input:**
- `path`: Directory to scan (relative to project root)
- `tier`: Access tier (`pro` only in v1)
- `timeout_seconds`: Scan timeout (default 60)

**Output:**
- Array of `Finding` objects

### `get_ast`

Retrieve Abstract Syntax Tree (AST) for a source file.

**Input:**
- `path`: File path (relative)
- `timeout_seconds`: Parse timeout (default 60)

**Output:**
- `ast_json`: Raw AST as JSON string

## Building

```bash
# Build the static binary
cd /home/saghaulor/code/opengrep-mcp
make build

# Output: ./bin/opengrep-mcp (statically linked, no CGO dependency)

# Run tests
make test              # Unit tests only
make test-integration  # Unit + integration tests (requires Docker)

# Clean
make clean
```

## Testing

The project includes comprehensive test coverage:

- **Unit tests:** Backend selection, runner configuration, schema validation
- **Integration tests:** Real Docker containers for both backends (skip gracefully if unavailable)
- **Regression tests:** Phase 4 backward compatibility verified

```bash
# Run all tests
go test ./...

# Run with integration tests (requires Docker)
go test -tags=integration ./...

# Run specific test
go test -v -run TestRunScanWithOpengrep ./internal/runner
```

## Key Decisions (Phase 4 & 5)

- **D-10:** Backend selector via `SAST_ENGINE` environment variable (semgrep-pro | opengrep), not OPENGREP_BACKEND (user feedback: generic naming)
- **D-10:** Default backend is **opengrep** (forward-looking, open-source, no commercial dependency)
- **D-05:** Graceful shutdown: `docker stop` + `docker kill` on timeout
- **D-06:** Read-only /src mount + writable /tmp for security
- **D-21/D-22:** Gofr + MCP SDK StreamableHTTP (lightweight HTTP server)
- **D-03:** Docker CLI only (no Docker SDK) for portability

## For Operators: Deployment & Troubleshooting

See [DEPLOYMENT.md](DEPLOYMENT.md) for complete setup instructions including:

- Backend selection and token management
- Docker Compose examples (both backends)
- Upgrading from Phase 4 → Phase 5 (breaking change notes)
- Switching backends at runtime
- Troubleshooting common issues
- Security hardening best practices

## Contributing

This project follows Go best practices:

- `go fmt` for formatting
- `go vet` for analysis
- TDD for feature development (see `.planning/phases/05/`)
- Comprehensive unit + integration tests
- No external dependencies beyond Gofr + MCP SDK

## Status

**Phase 5 Complete ✓**

- ✓ Backend enum and selection infrastructure (05-01)
- ✓ Integration tests for both backends (05-02)
- ✓ Documentation and deployment guides (05-03)
- ✓ Phase 4 backward compatibility verified
- ✓ Default backend: opengrep (no token needed)

**Next:** Integration with security_reviewer workflow

---

**Created:** 2026-05-23 (Phase 4)
**Updated:** 2026-05-24 (Phase 5)
**Status:** Production-ready with multi-backend support
