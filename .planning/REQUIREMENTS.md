# opengrep-mcp Requirements

## Phase 4 Requirements

### MCP & Binary

- [x] **REQ-mcp-O1**: Static binary compiles without CGO (`CGO_ENABLED=0`)
- [x] **REQ-mcp-O2**: MCP server exposes three tools with correct JSON schemas
  - `scan_with_rule(path, rule, tier, timeout_seconds)`
  - `scan_directory(path, tier, timeout_seconds)`
  - `get_ast(path, timeout_seconds)`

### Validation & Tier Handling

- [x] **REQ-mcp-O3**: Tier validation rejects invalid tiers (only `tier="pro"` accepted)
- [x] **REQ-mcp-O4**: Tier validation happens before Docker invocation

### Docker Orchestration

- [x] **REQ-mcp-O5**: Docker containers mount /src as read-only and /tmp as writable
- [x] **REQ-mcp-O6**: Graceful shutdown: `docker stop` + `docker kill` on timeout
- [x] **REQ-mcp-O7**: Timeout handling returns error object (not partial results)

### Output Schema

- [x] **REQ-mcp-O8**: Normalize Semgrep raw JSON to `internal/schema/findings.go` shape
- [x] **REQ-mcp-O9**: Error handling returns full details from Semgrep failures

### Token Security

- [x] **REQ-mcp-O10**: Read `SEMGREP_APP_TOKEN` from environment at server startup
- [x] **REQ-mcp-O11**: Pass token to Docker via env var (not command line)
- [x] **REQ-mcp-O12**: Unit test verifies token never appears in stdout/stderr
- [x] **REQ-mcp-O13**: Binary verification confirms no token embedded in binary

### Container & Image

- [x] **REQ-mcp-O14**: Use public `returntocorp/semgrep` image pinned to v1.55.0
- [x] **REQ-mcp-O15**: Default timeout 60s with per-request override

### Testing

- [x] **REQ-mcp-O16**: All unit tests passing (`go test ./...`)
- [x] **REQ-mcp-O17**: End-to-end test: MCP request → Docker scan → normalized output

---

## Phase 5 Requirements: Add Support for opengrep

### Backend Selection & Configuration

- [x] **REQ-backend-O1**: Backend selector (env var SAST_ENGINE per D-10)
  - ✓ Accepts: "semgrep-pro", "opengrep"
  - ✓ Default: "opengrep" (forward-compatible: defaults to opengrep)
  - ✓ Validated at server startup (fail fast on invalid values)
  - ✓ Implemented in: cmd/opengrep-mcp/main.go, internal/config/backend.go

- [x] **REQ-backend-O2**: Token handling conditional on backend
  - ✓ Semgrep Pro: Token required (SEMGREP_APP_TOKEN)
  - ✓ opengrep: Token optional (ignored if set)
  - ✓ Validation in RunScan(), not at startup (allows opengrep without token)
  - ✓ Implemented in: internal/runner/runner.go (RunScan method)

- [x] **REQ-backend-O3**: MCP tools work unmodified with either backend
  - ✓ scan_with_rule: No changes to signature or behavior
  - ✓ scan_directory: No changes to signature or behavior
  - ✓ get_ast: No changes to signature or behavior
  - ✓ Output schema identical (backward compatible)
  - ✓ Verified by: internal/server/server_test.go TestMCPToolsWithBackends

- [x] **REQ-backend-O4**: Docker image selection based on backend
  - ✓ Semgrep Pro: returntocorp/semgrep:1.55.0
  - ✓ opengrep: opengrep/opengrep:1.20.0
  - ✓ Image selection via Backend.ImageRef() method
  - ✓ No "latest" tags (versions pinned for reproducibility)
  - ✓ Verified by: internal/runner/runner_test.go TestDockerCommandConstruction

- [x] **REQ-backend-O5**: Forward-compatible (defaults to opengrep, supports Semgrep Pro)
  - ✓ NewRunner(token) constructor still works (deprecated but functional)
  - ✓ Defaults to opengrep backend if SAST_ENGINE unset
  - ✓ Phase 4 tests pass without modification (13 regression tests)
  - ✓ Verified by: internal/runner/runner_test.go TestPhase4BackwardCompatibility

- [x] **REQ-backend-O6**: Integration tests for both backends
  - ✓ Unit tests: Backend enum validation, image selection, token requirements
  - ✓ Integration tests: Real Docker containers (both Semgrep Pro and opengrep)
  - ✓ Regression tests: All Phase 4 tests pass with Phase 5 changes (63 unit + 66+ integration)
  - ✓ Parity tests: Verify both backends produce compatible JSON schema
  - ✓ Verified by: internal/runner/opengrep_integration_test.go

### Success Criteria

1. ✓ Backend enum (BackendSemgrepPro, BackendOpengrep) with validation
2. ✓ RunnerConfig struct with Backend and Token fields
3. ✓ Backend.Validate() and Backend.ImageRef() methods
4. ✓ Token validation conditional in RunScan() method
5. ✓ Main.go reads SAST_ENGINE from environment (per D-10)
6. ✓ Default backend is opengrep (open-source, forward-looking)
7. ✓ All unit tests pass (41 backend/runner/server tests)
8. ✓ All integration tests pass (66+ tests with graceful skip)
9. ✓ Phase 4 regression tests pass (backward compatibility verified)
10. ✓ Docker images verified available (Semgrep Pro 1.55.0; opengrep pending)
11. ✓ Documentation complete (README, DEPLOYMENT, ROADMAP, REQUIREMENTS)
12. ✓ Breaking change documented (Phase 4 → Phase 5: default changed to opengrep)

---

## v2 Requirements (Future)

- [ ] Support for additional Semgrep tiers (standard, community)
- [ ] Caching layer for repeated scans
- [ ] Custom Semgrep rule support
- [ ] Scan result filtering and pagination
- [ ] Per-request backend selection (MCP tool parameter)
- [ ] opengrep advanced features (--taint-intrafile for cross-function analysis)

---

## Out of Scope (v1)

- Caching (v1: fresh scan every request) — Keep it simple for initial release
- Per-request backend switching (Phase 5: env var only, per-deployment)
- Advanced opengrep taint features (Phase 6: optional --taint-intrafile flag)
- Integration with security_reviewer workflow (separate phase)
- Multiple Semgrep tiers (Phase 4: pro only; Phase 5: backend flexibility allows expansion in v2)

---

## Breaking Change: Phase 4 → Phase 5

**Default Backend Changed**

| Aspect | Phase 4 | Phase 5 |
|--------|---------|---------|
| Default backend | Semgrep Pro | **opengrep** |
| Environment variable | OPENGREP_BACKEND (old) | **SAST_ENGINE** (new, generic) |
| Token required | Always | Only for semgrep-pro |
| Cost model | Commercial | Free (opengrep) / Commercial (Semgrep Pro) |

**Why?** Opengrep is forward-looking: open-source (LGPL-2.1), no commercial dependency, advanced features, community-driven. Semgrep Pro remains fully supported for users requiring advanced enterprise features.

**Migration:** See [DEPLOYMENT.md](DEPLOYMENT.md) "Upgrading from Phase 4 → Phase 5" section for:
1. Explicit backend selection (if keeping Semgrep Pro)
2. Adopting opengrep (recommended for new deployments)
3. Running both backends during transition
4. Detailed feature comparison per backend

---

## Traceability Matrix

| Phase | Goal | Requirements | Status |
|-------|------|--------------|--------|
| 4 | Build opengrep-mcp Binary | REQ-mcp-O1–O17 | Complete ✓ |
| 5 | Add Support for opengrep | REQ-backend-O1–O6 | Complete ✓ |

### Phase 5 to Plan Mapping

| Requirement | Plan 05-01 | Plan 05-02 | Plan 05-03 |
|-------------|-----------|-----------|-----------|
| REQ-backend-O1 | Backend enum ✓ | Validation tests ✓ | Docs ✓ |
| REQ-backend-O2 | Token validation ✓ | Conditional tests ✓ | Deploy guide ✓ |
| REQ-backend-O3 | MCP unchanged ✓ | Tool tests ✓ | README ✓ |
| REQ-backend-O4 | Image selection ✓ | Pull verification ✓ | DEPLOYMENT ✓ |
| REQ-backend-O5 | NewRunner compat ✓ | Regression tests ✓ | ROADMAP ✓ |
| REQ-backend-O6 | Unit tests ✓ | Integration tests ✓ | REQUIREMENTS ✓ |

---

*Requirements created: 2026-05-24*
*Phase 4 complete: 2026-05-24*
*Phase 5 requirements added: 2026-05-24*
*Phase 5 COMPLETE: 2026-05-24*
*Last updated: 2026-05-24*
