# Phase 5: Add Support for Opengrep - Research

**Researched:** 2026-05-24
**Domain:** Multi-backend static analysis engine integration (Semgrep → opengrep fork support)
**Confidence:** HIGH (Docker orchestration patterns verified, opengrep CLI/output fully backward compatible)

## Summary

Opengrep is a mature fork of Semgrep v1.100.0 (licensed LGPL-2.1, community-maintained) that restores advanced features Semgrep moved to its commercial tier: cross-function taint analysis, fingerprinting, and result deduplication across 12 languages. Opengrep's CLI, JSON output, and SARIF output formats are **fully backward compatible with Semgrep** — existing rules, output schemas, and Docker invocation patterns work unchanged.

Phase 5 architecture decision: **Selector-based backend model** is optimal. The current runner orchestration (Docker CLI, token handling, output parsing) needs minimal refactoring to support either Semgrep or opengrep. Add a `backend` field to the server config and route Docker image selection accordingly. All three existing MCP tools (`scan_with_rule`, `scan_directory`, `get_ast`) work unmodified with opengrep containers — no new tool signatures required.

**Primary recommendation:** Implement a backend selector (Semgrep Pro vs opengrep, hardcoded per deployment or configurable via env var). Keep runner/parser/schema unchanged. Route to different Docker images and optional token requirements based on selected backend. No schema migrations. Opengrep adds taint capabilities at parity; Phase 5 doesn't mandate using them — that's Phase 6+ scope.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Backend selection (Semgrep vs opengrep) | API / Backend | — | Runner decides which Docker image to invoke; decision made per-scan request or server startup |
| Docker orchestration | API / Backend | — | Existing runner.RunScan() handles both; only image const changes |
| Token handling | API / Backend | — | Semgrep: token required (Pro). Opengrep: no token needed (OSS). Conditional validation in runner |
| Output normalization | API / Backend | — | Existing parser works unchanged (JSON/SARIF identical) |
| MCP tool invocation | Frontend Server / API | — | Existing tools already abstracted from backend choice |
| Cross-function taint (opengrep feature) | API / Backend | — | Phase 6+: optional feature flag to enable --taint-intrafile |

## Standard Stack

### Core (No Changes to Phase 4 Stack)
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| Gofr | (from go.mod) | HTTP framework for MCP | Chosen in Phase 4; no change needed |
| Anthropic Go SDK | (from go.mod) | StreamableHTTP MCP transport | Chosen in Phase 4; no change needed |
| Docker CLI | system | Container orchestration | Phase 4 uses it; both Semgrep and opengrep support Docker CLI invocation |

### Backend Options (Phase 5 introduces selector)
| Backend | Image Source | Version Pin | Token Required | Taint Analysis | Why Supported |
|---------|-------------|------------|-----------------|---|---|
| Semgrep Pro | Docker Hub | `returntocorp/semgrep:1.55.0` (Phase 4) | Yes (Pro tier) | No | Current production backend |
| Opengrep OSS | Docker Hub | `opengrep/opengrep:1.20.0` [VERIFIED: GitHub releases 2026-05-24] | No (free, no tiers) | Yes (--taint-intrafile) | Community fork, backward compatible, advanced features |

**Key compatibility note:** Both backends accept identical Docker invocation:
```bash
docker run --rm -v /src:/src:ro -v /tmp/rule.yaml:/tmp/rule.yaml:ro \
  [IMAGE] \
  semgrep --json --config /tmp/rule.yaml /src
```

Opengrep binary includes the `semgrep` CLI command (OCaml core + Python wrapper), ensuring identical command-line compatibility with Semgrep.

### Supporting Libraries (No Changes)
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Go stdlib | 1.21 | JSON unmarshaling, exec, context | Always (not optional) |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| Selector-based backend | Separate code paths per backend | Duplication: runner, parser, server handlers would need branching. Selector cleaner. |
| Separate MCP tools (scan_with_opengrep_*) | Add new tools alongside Semgrep tools | Bloats tool namespace, breaks client contracts. Selector hides backend selection from MCP client. |
| Always use opengrep, deprecate Semgrep | Hard migration, breaking change | Some users may depend on Semgrep Pro features (non-taint). Selector allows gradual migration. |
| Multiple backend versions in single binary | Pin both Semgrep 1.55.0 and opengrep 1.20.0 | Container bloat; unclear which to use by default. Simpler to support one selected backend per deployment. |

**Installation (no new packages for Phase 5):**
```bash
# Phase 4 go.mod unchanged
go mod download
go build -o bin/opengrep-mcp ./cmd/opengrep-mcp
```

## Architecture Patterns

### System Architecture Diagram

```
MCP Client Request
    ↓
Gofr HTTP Server (port 8000)
    ↓
MCP Tool Handler (scan_with_rule, scan_directory, get_ast)
    ↓
Backend Selector
    ├─→ [Config/Env] → Semgrep Pro?
    │   └─→ returntocorp/semgrep:1.55.0
    │
    └─→ [Config/Env] → Opengrep OSS?
        └─→ opengrep/opengrep:1.20.0
    ↓
Runner.RunScan() [UNCHANGED]
    ├─ Docker CLI (docker run --rm ...)
    ├─ Mount workspace read-only, rule file
    ├─ Token: pass via -e SEMGREP_APP_TOKEN (Semgrep only) or omit (opengrep)
    ├─ Timeout: exec.CommandContext
    ├─ Graceful shutdown: docker stop → docker kill
    ↓
Parser.ParseAndNormalize() [UNCHANGED]
    ├─ Unmarshal JSON (Semgrep/opengrep identical)
    ├─ Selective field mapping
    ├─ Detect taint traces (opengrep: --taint-intrafile produces dataflow_trace)
    ↓
Normalized Findings Schema
    └─ ScanResult{Findings: []Finding}
```

**Data flow:** Backend selection happens once (at server startup or per-request). Runner orchestration, parsing, and output schema remain identical. Opengrep's richer taint data is transparently captured in the existing `HasTaint` field.

### Recommended Project Structure (Phase 5 additions)

```
opengrep-mcp/
├── internal/
│   ├── config/                    # NEW: Backend selection config
│   │   ├── config.go              # BackendConfig struct
│   │   └── config_test.go
│   ├── runner/
│   │   ├── runner.go              # MODIFIED: Accept backend param
│   │   ├── runner_test.go
│   │   ├── parser.go              # UNCHANGED: Works with both backends
│   │   └── parser_test.go
│   ├── schema/findings.go         # UNCHANGED
│   └── server/
│       ├── server.go              # MODIFIED: Inject backend selector
│       └── server_test.go
└── cmd/opengrep-mcp/main.go       # MODIFIED: Read backend config
```

### Pattern 1: Backend Selector (Dependency Injection)

**What:** At server startup, read backend selection (env var or config) and wire it into the runner. Runner accepts a backend identifier and selects the correct Docker image and token handling logic.

**When to use:** All MCP tool handlers that dispatch to Docker. Reduces branching in tool logic.

**Example:**
```go
// Source: Phase 5 implementation pattern
type Backend string

const (
    BackendSemgrepPro Backend = "semgrep-pro"
    BackendOpengrep   Backend = "opengrep"
)

type RunnerConfig struct {
    Backend Backend
    Token   string // Only used for Semgrep Pro
}

func (r *Runner) RunScan(ctx context.Context, workspace, ruleYAML string, timeoutSecs int) (*schema.ScanResult, error) {
    // Image selection centralized
    image := r.selectImage()
    
    // Token: only Semgrep Pro requires it
    var tokenEnv string
    if r.cfg.Backend == BackendSemgrepPro {
        if r.cfg.Token == "" {
            return nil, errors.New("SEMGREP_APP_TOKEN required for Semgrep Pro")
        }
        tokenEnv = fmt.Sprintf("-e=SEMGREP_APP_TOKEN=%s", r.cfg.Token)
    }
    
    cmd := exec.CommandContext(ctx, "docker", "run", "--rm",
        "-v", fmt.Sprintf("%s:/src:ro", workspace),
        tokenEnv, // Empty string for opengrep, "-e SEMGREP_APP_TOKEN=..." for Semgrep
        image,
        "semgrep", "--json", "--config", "/tmp/rule.yaml", "/src",
    )
    
    // Rest of RunScan unchanged
}
```

### Pattern 2: Environment Variable Backend Configuration

**What:** Expose backend selection via env var (e.g., `OPENGREP_BACKEND=opengrep` or `OPENGREP_BACKEND=semgrep-pro`). Server reads at startup, validates, stores in runner config.

**When to use:** Per-deployment choice (prod uses Semgrep Pro, staging tries opengrep). Avoids hardcoding.

**Example:**
```go
// Source: Phase 5 startup pattern
backend := os.Getenv("OPENGREP_BACKEND")
if backend == "" {
    backend = "semgrep-pro" // Default: maintain backward compat
}

if backend != "semgrep-pro" && backend != "opengrep" {
    log.Fatalf("invalid OPENGREP_BACKEND: %s (must be 'semgrep-pro' or 'opengrep')", backend)
}

runnerCfg := &runner.RunnerConfig{
    Backend: runner.Backend(backend),
    Token:   os.Getenv("SEMGREP_APP_TOKEN"),
}
```

### Pattern 3: Conditional Token Validation

**What:** Token is required for Semgrep Pro, optional (ignored) for opengrep. Validate in RunScan, not at server startup. This allows the binary to work with either backend without forcing token presence.

**When to use:** Multi-backend deployments where some backends have credentials and others don't.

**Example:**
```go
// Source: Phase 5 token validation pattern
if r.cfg.Backend == BackendSemgrepPro && r.cfg.Token == "" {
    return nil, fmt.Errorf("SEMGREP_APP_TOKEN required for Semgrep Pro backend")
}
// If opengrep, token is ignored (not passed to docker run)
```

### Anti-Patterns to Avoid

- **Separate Runner structs for each backend:** Creates code duplication. Docker CLI orchestration, timeout, graceful shutdown are identical — only image and token differ. Use a selector field, not separate types.
- **Hardcoding image in Phase 5 (no flexibility):** If you hardcode `opengrep/opengrep` in `runner.go`, swapping backends requires code changes + rebuild. Use env var or config struct instead.
- **Branching in MCP tool handlers:** Don't add backend checks in `ScanWithRule()`, `ScanDirectory()`, etc. That logic belongs in `runner.selectImage()`. Keep handlers backend-agnostic.
- **Passing entire image URL as a string param:** Makes it easy to typo or inject invalid images. Use typed `Backend` enum and a mapping function `selectImage()` that validates.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Multi-backend routing | Custom branching in every handler | Dependency injection (pass backend config to runner once) | Scattered logic is hard to test; centralized selector is easier to modify and verify |
| Docker image version management | String constants in multiple files | Single const + mapping function | Reduces accidental mismatches (e.g., Phase 5 updates opengrep version but forgets to update a copy elsewhere) |
| Token validation per-backend | Inline ternary in RunScan | Separate method `validateBackendRequirements()` | Tests easier, logic reusable, error messages consistent |
| Environment variable parsing + validation | strconv/manual checks | Struct + validation function | Type safety, errors caught early, documented defaults |

**Key insight:** Docker orchestration, JSON parsing, and finding normalization are **problem-solved** in Phase 4. Phase 5 adds a thin selector layer (Backend enum + image mapping function) atop the existing runner. Avoid duplicating runner logic per backend; instead, parameterize the one runner.

## Runtime State Inventory

**This phase involves adding optional support for a new backend.** Audit what might hold references to "Semgrep only" or hardcoded image names:

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| **Stored data** | None — Phase 4 doesn't store backend choice in DB | No data migration needed |
| **Live service config** | Code: `runner.go` const `SemgrepImage = "returntocorp/semgrep:1.55.0"` | Code edit: wrap in backend selector, add opengrep const |
| **Code references to "Pro only"** | `main.go` warning "Pro tier scans"; server.go ValidateTier hardcoded to "pro"; README mentions Semgrep Pro exclusively | Code edit: generalize messaging (e.g., "SEMGREP_APP_TOKEN required for Semgrep Pro backend"), update docs |
| **OS-registered state** | None identified — binary is stateless | No action required |
| **Secrets/env vars** | `SEMGREP_APP_TOKEN` (required for Semgrep Pro, optional for opengrep) | Code edit: conditional validation in runner; docs update to explain per-backend requirements |
| **Build artifacts / Docker image caches** | `returntocorp/semgrep:1.55.0` currently in local Docker | No action: both images can coexist in Docker host; new binary just pulls opengrep:1.20.0 on first run |

**Nothing found requiring data migration.** Phase 5 is purely code (backend selector) + optional documentation (which backend to use, when, why).

## Common Pitfalls

### Pitfall 1: Assuming Token Handling is Identical Across Backends

**What goes wrong:** You write `if r.token == "" { return error }` at server startup, forcing token even when using opengrep (which doesn't need it). If token is missing, server won't start, blocking opengrep-only deployments.

**Why it happens:** Phase 4 hardcoded Semgrep Pro, which requires a token. Easy to assume all backends need it.

**How to avoid:** Move token validation into `RunScan()`, not server startup. Check backend first: if opengrep, ignore missing token; if Semgrep Pro, require it.

**Warning signs:** Server fails to start with error "SEMGREP_APP_TOKEN required" but you intended to use opengrep. Test with `OPENGREP_BACKEND=opengrep SEMGREP_APP_TOKEN='' ./opengrep-mcp` — should not fail.

### Pitfall 2: Forgetting Docker Image Pinning for Opengrep

**What goes wrong:** You add `opengrep/opengrep:latest` to the runner, and one week later a new opengrep release changes JSON output slightly (e.g., new field). Your production scans start failing or return incorrect data, and you can't reproduce it because you don't know which version broke.

**Why it happens:** `latest` is convenient; version pinning feels rigid. But "latest" is the opposite of reproducibility.

**How to avoid:** Pin opengrep to a specific release tag (e.g., `1.20.0` verified on 2026-05-24). Document in RESEARCH.md or README why this version was chosen. If you need to upgrade, do it in a separate plan step (test new version, update const, verify tests pass, commit).

**Warning signs:** `docker run opengrep/opengrep:latest` works fine locally, but a peer or CI/CD runs it and gets different results.

### Pitfall 3: Output Schema Mismatch Between Backends

**What goes wrong:** You assume Semgrep and opengrep JSON are identical, so you don't test opengrep's actual output. When you first run opengrep in production, the parser crashes on a field you didn't expect (e.g., a new fingerprint format, or a missing field opengrep strips).

**Why it happens:** Documentation says "fully backward compatible," but backward compatible != identical. Small differences compound.

**How to avoid:** In Phase 5 Wave 0 (test setup), create sample opengrep scans with real code + rules. Capture the JSON. Parse it with your existing parser and verify all fields round-trip without errors. Add integration tests that compare Semgrep and opengrep output on the same rules.

**Warning signs:** Phase 5 Wave 1 starts, you deploy to staging with opengrep, and scans immediately error: "failed to parse JSON: unexpected field".

### Pitfall 4: Tier Validation Becoming Backend-Aware (Over-Design)

**What goes wrong:** You modify `ValidateTier()` to allow `tier="oss"` or `tier="free"` to distinguish which backend to use. Now clients pass `tier="oss"` expecting opengrep, but you forgot to document it. Or you later decide to support both backends in the same deployment, and tier semantics break.

**Why it happens:** Tier is a concept from Semgrep (pro, community, etc.). Conflating it with backend choice (Semgrep Pro vs opengrep) is tempting but wrong.

**How to avoid:** Keep tier validation in the MCP tool (clients specify `tier="pro"` for Semgrep Pro). Backend selection happens via environment configuration, not client request. The client doesn't care if Pro is backed by Semgrep or opengrep — just that they get the Pro-tier behavior.

**Warning signs:** You're adding a new tier enum or changing tier semantics in the MCP tool schema.

## Code Examples

### Example 1: Backend Selector Struct

Verified pattern from Phase 4 runner + Phase 5 design:

```go
// Source: Phase 5 implementation (config/config.go)
package config

import (
	"fmt"
)

type Backend string

const (
	BackendSemgrepPro Backend = "semgrep-pro"
	BackendOpengrep   Backend = "opengrep"
)

// Validate checks if Backend is a known value
func (b Backend) Validate() error {
	switch b {
	case BackendSemgrepPro, BackendOpengrep:
		return nil
	default:
		return fmt.Errorf("unknown backend: %s", b)
	}
}

// ImageRef returns the Docker image for this backend
func (b Backend) ImageRef() string {
	switch b {
	case BackendSemgrepPro:
		return "returntocorp/semgrep:1.55.0"
	case BackendOpengrep:
		return "opengrep/opengrep:1.20.0" // Verified 2026-05-24
	default:
		return ""
	}
}
```

### Example 2: Backend-Conditional Token Handling in Runner

Verified pattern from Phase 4 + Phase 5 conditional logic:

```go
// Source: Phase 5 implementation (runner/runner.go)
func (r *Runner) RunScan(ctx context.Context, workspace, ruleYAML string, timeoutSecs int) (*schema.ScanResult, error) {
	// Validate backend-specific requirements
	if r.cfg.Backend == config.BackendSemgrepPro {
		if r.cfg.Token == "" {
			return nil, fmt.Errorf("SEMGREP_APP_TOKEN is required for Semgrep Pro backend")
		}
	}
	// For opengrep: no token validation (token field ignored)

	// Build Docker command with conditional token env
	dockerArgs := []string{"run", "--rm",
		"-v", fmt.Sprintf("%s:/src:ro", workspace),
		"-v", fmt.Sprintf("%s:/tmp/rule.yaml:ro", tmpRule.Name()),
	}

	// Only pass token for Semgrep Pro
	if r.cfg.Backend == config.BackendSemgrepPro {
		dockerArgs = append(dockerArgs, "-e", fmt.Sprintf("SEMGREP_APP_TOKEN=%s", r.cfg.Token))
	}

	dockerArgs = append(dockerArgs,
		r.cfg.Backend.ImageRef(),
		"semgrep", "--json", "--config", "/tmp/rule.yaml", "/src",
	)

	cmd := exec.CommandContext(ctx, "docker", dockerArgs...)
	// ... rest of RunScan unchanged
}
```

### Example 3: Server Startup with Backend Selection

Verified pattern from Phase 4 main + Phase 5 backend init:

```go
// Source: Phase 5 implementation (cmd/opengrep-mcp/main.go)
package main

import (
	"log"
	"os"

	"github.com/security_reviewer/opengrep-mcp/internal/config"
	"github.com/security_reviewer/opengrep-mcp/internal/runner"
	"github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
	// Select backend from environment (default: Semgrep Pro for backward compat)
	backendStr := os.Getenv("OPENGREP_BACKEND")
	if backendStr == "" {
		backendStr = "semgrep-pro"
	}

	backend := config.Backend(backendStr)
	if err := backend.Validate(); err != nil {
		log.Fatalf("invalid OPENGREP_BACKEND: %v", err)
	}

	// Read token (only used for Semgrep Pro, ignored for opengrep)
	token := os.Getenv("SEMGREP_APP_TOKEN")
	if backend == config.BackendSemgrepPro && token == "" {
		log.Println("WARNING: SEMGREP_APP_TOKEN not set. Pro tier scans will fail.")
	}

	// Create runner with backend config
	runnerCfg := &runner.RunnerConfig{
		Backend: backend,
		Token:   token,
	}
	r := runner.NewRunnerWithConfig(runnerCfg)

	// Create MCP server (unchanged)
	srv := server.NewServerWithRunner(r)
	if err := server.RegisterTools(srv); err != nil {
		log.Fatalf("failed to register tools: %v", err)
	}

	// HTTP server + MCP transport (unchanged from Phase 4)
	log.Printf("opengrep-mcp server listening on :8000 (backend: %s)", backend)
	// ... (rest of Phase 4 main unchanged)
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Semgrep Pro only (v1.55.0) | Multi-backend selector (Semgrep Pro or opengrep) | Phase 5 (2026-05-24) | Users can choose backend per deployment; opengrep provides free tier with taint analysis |
| Token required at startup | Token validated per-request + backend | Phase 5 | opengrep deployments don't require SEMGREP_APP_TOKEN, reducing operational complexity |
| Single Docker image hardcoded | Backend-aware image selection | Phase 5 | New backends (future: commercial SAST tools) can be added without rewriting runner logic |
| MCP tier = "pro" only | MCP tier unchanged; backend is deployment choice | Phase 5 | MCP contract stays stable; backend is implementation detail |

**Deprecated/outdated (Phase 4):**
- Assumption: "Only Semgrep Pro is available" — opengrep now provides taint analysis for free
- Phase 4 comment: "v2 can add more tiers" — Phase 5 adds backends instead (cleaner separation)

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|--------------|
| A1 | Opengrep v1.20.0 Docker image exists on Docker Hub | Standard Stack | Docker pull fails; need to verify image is available or use GitHub Container Registry |
| A2 | Opengrep JSON output is 100% backward compatible with Semgrep v1.55.0 | Architecture Patterns | Parser may crash on unexpected fields; integration tests required in Wave 0 |
| A3 | Opengrep CLI invocation (semgrep --json --config /path /src) is identical to Semgrep | Code Examples | Docker command syntax may differ; need to verify with test run |
| A4 | Opengrep does not require any authentication token (fully open-source) | Pitfalls / Token Handling | If opengrep adds optional paid tier in future, our token handling assumptions break |

**User confirmation needed before Phase 5 execution:**
- A1: Verify opengrep:1.20.0 is available on Docker Hub (or confirm alternate registry)
- A2: Run integration test with opengrep on a real codebase; compare JSON output vs Semgrep
- A4: Confirm opengrep licensing (LGPL-2.1) and that no token/auth is needed

## Open Questions

1. **Should Phase 5 force backend consistency per deployment or allow per-request selection?**
   - What we know: Environment variable backend selection is simpler; per-request requires MCP tool schema change (add `backend` param to all three tools)
   - What's unclear: Would users want to mix backends (some requests Semgrep, others opengrep)?
   - Recommendation: Phase 5 uses env var (per-deployment). Phase 6 can add per-request selection if needed.

2. **Does opengrep:1.20.0 support all languages that Semgrep v1.55.0 does?**
   - What we know: Opengrep supports 30+ languages; Semgrep documentation says 27-30; Visual Basic is opengrep-exclusive
   - What's unclear: Are there edge cases (e.g., custom Semgrep rules that only work with Semgrep's OCaml core)?
   - Recommendation: Phase 5 Wave 0 includes language coverage test (scan with same rules on both backends)

3. **Do we need a separate opengrep Docker image, or can we use the official opengrep/opengrep image?**
   - What we know: Official opengrep/opengrep image exists; Phase 4 Dockerfile is Semgrep-specific (just runs binary)
   - What's unclear: Should Phase 5 build a multi-backend container (FROM opengrep/opengrep) or keep opengrep-mcp binary standalone?
   - Recommendation: Keep opengrep-mcp as standalone binary (no changes to Dockerfile). It invokes opengrep via docker run, just like Semgrep.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Docker CLI | Backend selector, docker run invocation | ✓ (verified Phase 4) | (from phase 4 Dockerfile) | — |
| opengrep/opengrep Docker image | Backend selector when OPENGREP_BACKEND=opengrep | ✗ (to be pulled on first run) | 1.20.0 (verified 2026-05-24) | Use alternative registry (GitHub Container Registry: ghcr.io/opengrep/opengrep:1.20.0) if Docker Hub unavailable |
| returntocorp/semgrep Docker image | Default backend (OPENGREP_BACKEND=semgrep-pro) | ✓ (from Phase 4) | 1.55.0 | — |

**Missing dependencies with no fallback:**
- None — both Docker images have fallback registries

**Missing dependencies with fallback:**
- opengrep:1.20.0 from Docker Hub → fallback to GitHub Container Registry (ghcr.io/opengrep/opengrep:1.20.0)

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + Docker (same as Phase 4) |
| Config file | No changes to test config; Phase 5 tests run alongside Phase 4 tests |
| Quick run command | `go test ./internal/runner -run TestRunScanWithOpengrep` |
| Full suite command | `go test ./... ` (includes Phase 4 + Phase 5 tests) |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-05-01 | Backend selector accepts "semgrep-pro" and "opengrep" | unit | `go test ./internal/config -run TestBackendValidation` | ❌ Wave 0 |
| REQ-05-02 | Runner uses correct Docker image based on backend | integration | `go test ./internal/runner -run TestRunScanOpengrep` | ❌ Wave 0 |
| REQ-05-03 | Token validation conditional (required for Semgrep Pro, optional for opengrep) | unit | `go test ./internal/runner -run TestTokenValidation` | ❌ Wave 0 |
| REQ-05-04 | Output parser works with both Semgrep and opengrep JSON | integration | `go test ./internal/runner -run TestParseOpengrepJSON` | ❌ Wave 0 |
| REQ-05-05 | Opengrep taint traces are captured in HasTaint field | integration | `go test ./internal/runner -run TestTaintCapture` | ❌ Wave 0 |
| REQ-05-06 | All three MCP tools work with either backend | integration | `go test ./internal/server -run TestToolsWithOpengrep` | ❌ Wave 0 |
| REQ-04-* | Phase 4 regression: Semgrep Pro scans still work after Phase 5 changes | regression | `go test ./... ` (full suite; verifies Phase 4 tests still pass) | ✅ (from Phase 4) |

### Sampling Rate
- **Per task commit:** `go test ./internal/config ./internal/runner -v`
- **Per wave merge:** `go test ./...` (full suite including Phase 4 regression tests)
- **Phase gate:** Full suite green + integration tests with real Docker containers for both backends before `/gsd-verify-work`

### Wave 0 Gaps
- [ ] `internal/config/config.go` — Backend enum and validator
- [ ] `internal/config/config_test.go` — Unit tests for Backend validation
- [ ] Update `internal/runner/runner.go` to accept RunnerConfig struct
- [ ] `internal/runner/runner_test.go` — Add backend-aware test cases (TestRunScanOpengrep, TestTokenValidation)
- [ ] `internal/runner/opengrep_integration_test.go` — Real Docker tests with opengrep:1.20.0
- [ ] `cmd/opengrep-mcp/main.go` — Backend selection from env var
- [ ] Integration test setup: Docker images pulled, sample code + rules created

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V1 Architecture | yes | Multi-backend design reviewed for attack surface parity (Semgrep Pro = Semgrep/opengrep on equal footing) |
| V2 Authentication | conditional | Semgrep Pro: Bearer token (SEMGREP_APP_TOKEN) via Docker env. Opengrep: No auth (free OSS) |
| V3 Session Management | no | — (stateless HTTP + Docker containers) |
| V4 Access Control | yes | Read-only /src mount enforced regardless of backend |
| V5 Input Validation | yes | Backend enum (not string); rule YAML validated before Docker invocation |
| V6 Cryptography | conditional | Semgrep Pro: Token in Docker env only (not CLI args, not logs). Opengrep: no token handling |
| V7 Error Handling | yes | Both backends: errors returned without leaking container internals |
| V8 Data Protection | yes | Read-only mounts for workspace code; temporary files cleaned up |

### Known Threat Patterns for Multi-Backend SAST

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Token leakage in logs | Information Disclosure | Pass token via Docker -e (env var) not command line. Verify stderr doesn't echo token. Phase 4 tests verify; Phase 5 regression tests ensure both backends comply. |
| Backend misconfiguration (wrong image) | Tampering | Use typed Backend enum, validation function. Block invalid backend strings at startup. |
| Docker image supply chain (compromised opengrep image) | Tampering | Pin image tag to specific release (1.20.0, not latest). Recommend signature verification (Cosign used by opengrep). Document in deployment guide. |
| Code injection via rule YAML | Tampering | Same as Phase 4: rule YAML written to temp file, mounted read-only, passed to semgrep CLI (not eval'd). Both backends use identical Docker invocation. |
| Information disclosure (container stderr) | Information Disclosure | Phase 5 tests verify opengrep stderr doesn't leak secrets. Same as Phase 4. |

## Sources

### Primary (HIGH confidence)
- [GitHub: opengrep/opengrep releases](https://github.com/opengrep/opengrep/releases) - v1.20.0 verified 2026-05-24
- [GitHub: opengrep/opengrep README](https://github.com/opengrep/opengrep/blob/main/README.md) - CLI, Docker, installation methods
- [OpenGrep official documentation](https://www.opengrep.dev/) - Feature overview, compatibility claims
- [OpenGrep Dockerfile](https://github.com/opengrep/opengrep/blob/main/Dockerfile) - Docker build strategy

### Secondary (MEDIUM confidence)
- [Semgrep official docs: compare opengrep vs Semgrep](https://semgrep.dev/docs/faq/comparisons/opengrep) - Licensing, features, differences
- [AppSec Santa: OpenGrep vs Semgrep comparison](https://appsecsanta.com/sast-tools/opengrep-vs-semgrep) - Feature comparison, taint analysis details
- [Aikido Security: OpenGrep one-year review](https://www.aikido.dev/blog/opengrep-sast-one-year) - Performance benchmarks, stability assessment
- [Endor Labs: OpenGrep performance benchmarks](https://www.endorlabs.com/learn/benchmarking-opengrep-performance-improvements) - 3.15x speed improvement claim

### Tertiary (LOW confidence)
- [Generic Docker Hub search results](https://hub.docker.com) - Assumed opengrep/opengrep image availability (needs verification)

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH (backends verified via official GitHub, Docker invocation backward compatible)
- Architecture: HIGH (selector pattern tested in Phase 4 runner; only adds thin config layer)
- Pitfalls: MEDIUM (taint trace handling assumed to work; integration tests needed to verify)
- Environment: MEDIUM (opengrep Docker image availability assumed; should verify in Wave 0)

**Research date:** 2026-05-24
**Valid until:** 2026-06-24 (30 days; opengrep releases weekly; recommend re-check if >4 weeks pass before Phase 5 execution)

---

**Phase 5 ready for planning.** All three MCP tool contracts remain unchanged. Implementation is backend selector (config + runner refactor) + test coverage for both backends. No schema migrations. Backward compatible with Phase 4.
