# opengrep-mcp Roadmap

## Milestone 1: Build & Integrate Semgrep MCP Server

### Phase 4: Build opengrep-mcp Binary

**Goal:** Deliver a static Go binary implementing MCP for Semgrep with three tools (scan_with_rule, scan_directory, get_ast), Docker orchestration, and secure token handling.

**Status:** Complete ✓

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

**Goal:** Implement opengrep as a configurable backend for opengrep-mcp, allowing deployment with either Semgrep Pro or opengrep while maintaining backward compatibility and reusing all existing MCP tool logic.

**Status:** In Progress (1/3 plans complete)

**Requirements:**
- REQ-backend-O1: Backend selector (env var SAST_ENGINE, per D-10) for Semgrep Pro vs opengrep
- REQ-backend-O2: Token handling conditional on backend
- REQ-backend-O3: MCP tools work unmodified with either backend
- REQ-backend-O4: Docker image selection based on backend
- REQ-backend-O5: Forward-compatible default (opengrep, per D-10)
- REQ-backend-O6: Integration tests for both backends

**Success Criteria:**

1. Environment variable SAST_ENGINE=semgrep-pro|opengrep routes to correct image (per D-10: renamed for generic naming)
2. Token required for semgrep-pro, optional for opengrep
3. All three MCP tools (scan_with_rule, scan_directory, get_ast) work with both backends
4. Finding schema unchanged (backward compatible)
5. Unit tests for config/backend selection
6. Integration tests verify both backends work end-to-end
7. Semgrep Pro mode continues to work (no regression)
8. Default backend is opengrep (forward-looking, open-source, per D-10) — breaking change from Phase 4

#### Plan 05-01: Backend Configuration Infrastructure

*Status: Complete ✓*

Implement backend selector infrastructure for opengrep support via TDD.

- ✓ Backend enum (semgrep-pro, opengrep) with ImageRef() and Validate() methods
- ✓ RunnerConfig struct for backend selection and token handling
- ✓ Conditional token validation (required for Semgrep Pro, optional for opengrep)
- ✓ Environment-based backend selection (SAST_ENGINE, per D-10) at server startup
- ✓ 41 unit tests passing (12 backend config + 25 runner + 4 server)
- ✓ Backward compatible NewRunner() constructor (Phase 4 regression verified)
- ✓ All Phase 4 tests passing (regression verified)
- ✓ Code formatted, linted, documented

**Files Modified:**
- internal/config/backend.go (new) — 57 lines
- internal/config/backend_test.go (new) — 128 lines
- internal/runner/runner.go — 80 lines modified
- internal/runner/runner_test.go — 67 lines added
- cmd/opengrep-mcp/main.go — 20 lines modified

**Test Results:** 41 passing (100%)
**Build Status:** Static binary compiles successfully (7.9M)
**Regression Status:** All Phase 4 tests pass

**Known Issues:**
- opengrep Docker image (1.20.0) not available on Docker Hub (deployment concern, code-ready)

#### Plan 05-02: Integration Testing & Verification

*Status: Planned ✓*

Verify backend selection and MCP tool compatibility through integration testing.

- Integration tests with real opengrep:1.20.0 Docker container
- Output parser compatibility verification (both backends produce identical JSON schema)
- MCP tool transparency tests (all tools work with either backend)
- Docker image availability verification (both semgrep and opengrep images)
- Phase 4 regression tests (backward compatibility confirmed)
- Token requirement validation tests (conditional per backend)

**Files Modified:**
- internal/runner/opengrep_integration_test.go (new)
- internal/runner/runner_test.go
- internal/server/server_test.go

#### Plan 05-03: Documentation & Deployment

*Status: Planned ✓*

Document Phase 5 completion and multi-backend support for users.

- README.md: Updated with backend options, comparison table, quick start examples, SAST_ENGINE env var
- DEPLOYMENT.md: Complete setup guide for Semgrep Pro and opengrep backends, Phase 4 → Phase 5 upgrade section
- ROADMAP.md: Phase 5 completion status and requirements
- REQUIREMENTS.md: Phase 5 requirements (REQ-backend-O1..O6) documented

**Files Modified:**
- README.md
- DEPLOYMENT.md (new)
- .planning/ROADMAP.md
- .planning/REQUIREMENTS.md

---

## Project Structure

```
.planning/
├── PROJECT.md                    # Project context and goals
├── REQUIREMENTS.md               # Detailed requirements with REQ-IDs
├── ROADMAP.md                   # This file
├── STATE.md                     # Project memory and evolution
├── config.json                  # GSD workflow configuration
└── phases/
    ├── 04/                      # Phase 4: Build opengrep-mcp Binary
    │   ├── CONTEXT.md
    │   ├── 04-01-PLAN.md
    │   ├── 04-01-SUMMARY.md
    │   ├── 04-02-PLAN.md
    │   ├── 04-02-SUMMARY.md
    │   ├── 04-03-PLAN.md
    │   └── 04-03-SUMMARY.md
    └── 05/                      # Phase 5: Add Support for opengrep
        ├── RESEARCH.md          # Architecture and backend patterns research
        ├── 05-01-PLAN.md        # Backend Configuration Infrastructure
        ├── 05-02-PLAN.md        # Integration Testing & Verification
        └── 05-03-PLAN.md        # Documentation & Deployment
```

---

## Execution Model

**Phase 4 & 5 Architecture:** Three horizontal planes per phase, executing in waves:

- **Wave 1 (Parallel):** Infrastructure (config, frameworks, build)
- **Wave 2 (Parallel):** Implementation (handlers, runners, scanners)
- **Wave 3 (Sequential):** Testing & Verification (unit, integration, regression)
- **Wave 4 (Sequential):** Documentation (README, guides, deployment)

This allows Plan 05-01 (config setup) → Plan 05-02 (testing) → Plan 05-03 (docs) execution in 3 waves.

---

## Next Steps

1. **Execute Phase 5:**
   - Run `gsd-execute-phase 05` to execute Plan 05-01 (TDD backend configuration with SAST_ENGINE env var)
   - Verify all 8+ unit tests pass
   - Run `gsd-execute-phase 05` to execute Plan 05-02 (integration testing)
   - Verify Phase 4 regression tests still pass
   - Run `gsd-execute-phase 05` to execute Plan 05-03 (documentation with breaking change notes)

2. **Verification:**
   - Both Docker images (Semgrep Pro 1.55.0, opengrep 1.20.0) verified available
   - All MCP tools work with both backends
   - Backward compatibility confirmed (NewRunner() still works)
   - Default backend is opengrep (breaking change, per D-10)

3. **Release:**
   - Commit all Phase 5 changes
   - Tag release with Phase 5 completion
   - Deploy to production with multi-backend support
   - Note breaking change: SAST_ENGINE env var (was OPENGREP_BACKEND), default is opengrep (was semgrep-pro)

---

*Roadmap created: 2026-05-24*
*Phase 4 complete: 2026-05-24*
*Phase 5 planned: 2026-05-24*
*Phase 5 plans updated with user decisions (D-10): SAST_ENGINE env var, opengrep default*
*Phase 5 Plan 05-01 complete: 2026-05-24*
*Last updated: 2026-05-24*
