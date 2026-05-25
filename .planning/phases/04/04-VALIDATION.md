---
phase: 4
slug: 04-build-opengrep-mcp-binary
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-05-26
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go stdlib `testing` |
| **Config file** | none (go test flags) |
| **Quick run command** | `go test ./... -short` |
| **Full suite command** | `go test ./... -v` |
| **Estimated runtime** | ~10 seconds (unit); ~60s (integration with Docker) |

---

## Sampling Rate

- **After every task commit:** Run `go test ./... -short`
- **After every plan wave:** Run `go test ./... -v`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 10 seconds (short mode)

---

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 4-01-01 | 01 | 1 | REQ-mcp-O1 | — | N/A | build | `CGO_ENABLED=0 go build ./cmd/opengrep-mcp` | ❌ Wave 0 | ⬜ pending |
| 4-01-02 | 01 | 1 | REQ-mcp-O2 | — | N/A | unit | `go test ./internal/server/ -run TestToolRegistration -short` | ❌ Wave 0 | ⬜ pending |
| 4-01-03 | 01 | 1 | REQ-mcp-O3 | T-4-03 | Invalid tier rejected before Docker | unit | `go test ./internal/server/ -run TestInvalidTier -short` | ❌ Wave 0 | ⬜ pending |
| 4-01-04 | 01 | 1 | REQ-mcp-O4 | T-4-03 | Tier checked before RunScan called | unit | `go test ./internal/server/ -run TestTierValidationBeforeDocker -short` | ❌ Wave 0 | ⬜ pending |
| 4-02-01 | 02 | 2 | REQ-mcp-O5 | — | N/A | unit | `go test ./internal/runner/ -run TestReadOnlyMount -short` | ✅ runner_test.go | ⬜ pending |
| 4-02-02 | 02 | 2 | REQ-mcp-O6 | — | N/A | unit | `go test ./internal/runner/ -run TestGracefulShutdown -short` | ✅ runner_test.go | ⬜ pending |
| 4-02-03 | 02 | 2 | REQ-mcp-O7 | — | N/A | unit | `go test ./internal/runner/ -run TestTimeoutReturnsError -short` | ✅ runner_test.go | ⬜ pending |
| 4-02-04 | 02 | 2 | REQ-mcp-O8 | — | N/A | unit | `go test ./internal/runner/ -run TestParseAndNormalize -short` | ✅ parser_test.go | ⬜ pending |
| 4-02-05 | 02 | 2 | REQ-mcp-O9 | — | N/A | unit | `go test ./internal/runner/ -run TestSemgrepErrors -short` | ✅ parser_test.go | ⬜ pending |
| 4-03-01 | 03 | 2 | REQ-mcp-O11 | T-4-02 | Token in env var, not CLI args | unit | `go test ./internal/runner/ -run TestTokenNotInCommandLine -short` | ✅ runner_test.go | ⬜ pending |
| 4-03-02 | 03 | 2 | REQ-mcp-O12 | T-4-01 | Token absent from stdout/stderr | unit | `go test ./internal/runner/ -run TestTokenNotInOutput -short` | ❌ Wave 0 | ⬜ pending |
| 4-03-03 | 03 | 2 | REQ-mcp-O16 | — | N/A | unit | `go test ./... -short` | ✅ (growing) | ⬜ pending |
| 4-03-04 | 03 | 2 | REQ-mcp-O17 | — | N/A | integration | `go test ./internal/server/ -run TestMCPProtocol` | ❌ Wave 0 | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `internal/server/server_test.go` — REWRITE for REQ-mcp-O2, O3, O4, O12, O17 using `mcp.NewInMemoryTransports`
- [ ] `TestTierValidationBeforeDocker` — verifies runner.RunScan is never called on invalid tier (mock runner)
- [ ] `TestTokenNotInOutput` — captures os.Stderr/os.Stdout, scans for token string absence
- [ ] `TestMCPProtocol` — uses `mcp.NewInMemoryTransports()` for tools/list + tools/call protocol validation

*Existing infrastructure: runner_test.go (25 tests), parser_test.go, config tests — all survive Phase 4 rewrites.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Token not embedded in binary | REQ-mcp-O13 | Can't automate binary inspection in test suite | `strings bin/opengrep-mcp \| grep -i "token\|semgrep_app"` |
| tools/list response from Claude | REQ-mcp-O17 | Requires Claude MCP client | Configure claude_desktop_config.json, confirm tool list shows 3 tools |
| Full end-to-end scan via MCP | REQ-mcp-O17 | Requires Docker + Claude client | `SEMGREP_APP_TOKEN=<token> ./bin/opengrep-mcp` in Claude config, scan a test file |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 10s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
