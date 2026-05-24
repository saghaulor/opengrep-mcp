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

- [ ] **REQ-backend-O1**: Backend selector (env var OPENGREP_BACKEND)
  - Accepts: "semgrep-pro", "opengrep"
  - Default: "opengrep" (forward-compatible: defaults to opengrep)
  - Validated at server startup (fail fast on invalid values)

- [ ] **REQ-backend-O2**: Token handling conditional on backend
  - Semgrep Pro: Token required (SEMGREP_APP_TOKEN)
  - opengrep: Token optional (ignored if set)
  - Validation in RunScan(), not at startup (allows opengrep without token)

- [ ] **REQ-backend-O3**: MCP tools work unmodified with either backend
  - scan_with_rule: No changes to signature or behavior
  - scan_directory: No changes to signature or behavior
  - get_ast: No changes to signature or behavior
  - Output schema identical (backward compatible)

- [ ] **REQ-backend-O4**: Docker image selection based on backend
  - Semgrep Pro: returntocorp/semgrep:1.55.0
  - opengrep: opengrep/opengrep:1.20.0
  - Image selection via Backend.ImageRef() method
  - No "latest" tags (versions pinned for reproducibility)

- [ ] **REQ-backend-O5**: Forward-compatible (defaults to opengrep, supports Semgrep Pro)
  - NewRunner(token) constructor still works
  - Defaults to opengrep backend if OPENGREP_BACKEND unset
  - Phase 4 tests pass without modification

- [ ] **REQ-backend-O6**: Integration tests for both backends
  - Unit tests: Backend enum validation, image selection, token requirements
  - Integration tests: Real Docker containers (both Semgrep Pro and opengrep)
  - Regression tests: All Phase 4 tests pass with Phase 5 changes
  - Parity tests: Verify both backends produce compatible JSON schema

### Success Criteria

1. Backend enum (BackendSemgrepPro, BackendOpengrep) with validation
2. RunnerConfig struct with Backend and Token fields
3. Backend.Validate() and Backend.ImageRef() methods
4. Token validation conditional in RunScan() method
5. Main.go reads OPENGREP_BACKEND from environment
6. Default backend is opengrep (open-source, forward-looking)
7. All unit tests pass (8+ backend tests)
8. All integration tests pass (6+ docker/parity tests)
9. Phase 4 regression tests pass (backward compatibility verified)
10. Docker images verified available (both semgrep and opengrep)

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

## Traceability Matrix

| Phase | Goal | Requirements | Status |
|-------|------|--------------|--------|
| 4 | Build opengrep-mcp Binary | REQ-mcp-O1–O17 | Complete ✓ |
| 5 | Add Support for opengrep | REQ-backend-O1–O6 | Planned ✓ |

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
*Last updated: 2026-05-24*
