# opengrep-mcp Requirements

## v1 Requirements

### MCP & Binary

- [ ] **REQ-mcp-O1**: Static binary compiles without CGO (`CGO_ENABLED=0`)
- [ ] **REQ-mcp-O2**: MCP server exposes three tools with correct JSON schemas
  - `scan_with_rule(path, rule, tier, timeout_seconds)`
  - `scan_directory(path, tier, timeout_seconds)`
  - `get_ast(path, timeout_seconds)`

### Validation & Tier Handling

- [ ] **REQ-mcp-O3**: Tier validation rejects invalid tiers (only `tier="pro"` accepted)
- [ ] **REQ-mcp-O4**: Tier validation happens before Docker invocation

### Docker Orchestration

- [ ] **REQ-mcp-O5**: Docker containers mount /src as read-only and /tmp as writable
- [ ] **REQ-mcp-O6**: Graceful shutdown: `docker stop` + `docker kill` on timeout
- [ ] **REQ-mcp-O7**: Timeout handling returns error object (not partial results)

### Output Schema

- [ ] **REQ-mcp-O8**: Normalize Semgrep raw JSON to `internal/schema/findings.go` shape
- [ ] **REQ-mcp-O9**: Error handling returns full details from Semgrep failures

### Token Security

- [ ] **REQ-mcp-O10**: Read `SEMGREP_APP_TOKEN` from environment at server startup
- [ ] **REQ-mcp-O11**: Pass token to Docker via env var (not command line)
- [ ] **REQ-mcp-O12**: Unit test verifies token never appears in stdout/stderr
- [ ] **REQ-mcp-O13**: Binary verification confirms no token embedded in binary

### Container & Image

- [ ] **REQ-mcp-O14**: Use public `returntocorp/semgrep` image pinned to v1.55.0
- [ ] **REQ-mcp-O15**: Default timeout 60s with per-request override

### Testing

- [ ] **REQ-mcp-O16**: All unit tests passing (`go test ./...`)
- [ ] **REQ-mcp-O17**: End-to-end test: MCP request → Docker scan → normalized output

## v2 Requirements

- [ ] Support for additional Semgrep tiers (standard, community)
- [ ] Caching layer for repeated scans
- [ ] Custom Semgrep rule support
- [ ] Scan result filtering and pagination

## Out of Scope

- Caching (v1: fresh scan every request) — Keep it simple for initial release
- Multiple Semgrep tiers (pro only) — Simplifies tier validation, can be added in v2
- Integration with security_reviewer workflow (Phase 5 in separate issue)

## Traceability

| Phase | Goal | Requirements |
|-------|------|--------------|
| 4 | Build opengrep-mcp Binary | REQ-mcp-O1–O17 |
| 5 | Add Support for opengrep | [To be determined] |

---

*Requirements created: 2026-05-24*
*Status: Ready for Phase 5 discussion*
