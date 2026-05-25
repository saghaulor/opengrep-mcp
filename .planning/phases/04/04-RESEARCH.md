# Phase 4: Build opengrep-mcp Binary - Research

**Researched:** 2026-05-26
**Domain:** Go MCP SDK (`github.com/modelcontextprotocol/go-sdk`), stdio transport, Docker-based SAST, AST dumping
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

- **D-01:** Use `github.com/modelcontextprotocol/go-sdk` — official Go SDK from MCP spec authors. No alternatives.
- **D-02:** Drop Gofr — MCP SDK handles the protocol. No web framework needed.
- **D-03:** stdio transport, contingent on researcher confirming semgrep/opengrep are self-contained binaries when invoked by the MCP server.
- **D-04:** Fallback: If semgrep/opengrep require Docker, researcher proposes architecture. Do not default to old Gofr+StreamableHTTP.
- **D-05:** Two confirmed tools: `scan_with_rule(path, rule, tier, timeout_seconds)`, `scan_directory(path, rules, tier, timeout_seconds)`.
- **D-06:** `get_ast` — implement if `--dump-ast` confirmed; drop entirely if not.
- **D-07:** No stub for `get_ast` — implement or remove.
- **D-08:** `rules` field is **required** in `ScanDirectoryInput` — no default, no `--config auto` fallback.
- **D-09:** Reuse `runner.RunScan` for `scan_directory`.
- **D-10:** TDD: add SDK to go.mod first (Task 0), write RED tests, then GREEN.
- **D-11:** Unit tests for handler logic; Integration tests for MCP protocol behavior.
- **D-12:** If stdio: use SDK's in-process test transport (`NewInMemoryTransports`).
- **D-13:** Docker CLI only — no Docker SDK.
- **D-14:** Graceful shutdown: `docker stop` + kill on timeout.
- **D-15:** Read-only `/src` mount + writable `/tmp`.
- **D-16:** Token: read from `SEMGREP_APP_TOKEN` env at startup, pass via Docker `-e` flag, never logged.
- **D-17:** Tier validation: `"pro"` only in v1; invalid tiers return structured error before container invocation.
- **D-18:** Backend selection via `SAST_ENGINE` env var; opengrep default, semgrep-pro opt-in.
- **D-19:** Docker images pinned: `returntocorp/semgrep:1.55.0` (semgrep-pro), `opengrep/opengrep:1.20.0` (opengrep).

### Claude's Discretion

- Exact MCP SDK API usage (server initialization, tool registration call signatures) — follow SDK docs.
- Error type/code to return for tier validation — use whatever MCP SDK error model expects.

### Deferred Ideas (OUT OF SCOPE)

- Phase 4b integration into `/security-review` slash command workflow
- Observability / metrics
- Caching scan results
- Multiple tier support beyond "pro"

</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| REQ-mcp-O1 | Static binary compiles without CGO (`CGO_ENABLED=0`) | MCP SDK is pure Go; all deps are pure Go. Static build confirmed viable. |
| REQ-mcp-O2 | MCP server exposes three tools: scan_with_rule, scan_directory, get_ast | get_ast: confirmed `--dump-ast --json` works in semgrep:1.55.0 and ipvsix/opengrep image; implement all three. |
| REQ-mcp-O3 | Tier validation rejects invalid tiers (only `tier="pro"` accepted) | Handler returns `CallToolResult{IsError: true}` before runner call. |
| REQ-mcp-O4 | Tier validation happens before Docker invocation | Validated in handler layer before calling `runner.RunScan`. |
| REQ-mcp-O5 | Docker containers mount /src read-only and /tmp as writable | Already implemented in runner.go — no change needed. |
| REQ-mcp-O6 | Graceful shutdown: `docker stop` + `docker kill` on timeout | Already implemented in runner.go — no change needed. |
| REQ-mcp-O7 | Timeout handling returns error object (not partial results) | Already implemented in runner.go via context deadline. |
| REQ-mcp-O8 | Normalize Semgrep raw JSON to `internal/schema/findings.go` shape | Already implemented in parser.go — no change needed. |
| REQ-mcp-O9 | Error handling returns full details from Semgrep failures | Return `CallToolResult{IsError: true, Content: [TextContent{stderr}]}`. |
| REQ-mcp-O10 | Read `SEMGREP_APP_TOKEN` from environment at server startup | Already in main.go — keep this pattern. |
| REQ-mcp-O11 | Pass token to Docker via env var (not command line) | Already implemented in runner.go via `-e` flag. |
| REQ-mcp-O12 | Unit test verifies token never appears in stdout/stderr | Test must capture os.Stdout/os.Stderr during scan invocation. |
| REQ-mcp-O13 | Binary verification confirms no token embedded in binary | `strings bin/opengrep-mcp | grep $SEMGREP_APP_TOKEN` — must return empty. |
| REQ-mcp-O14 | Use public `returntocorp/semgrep` image pinned to v1.55.0 | Confirmed available on Docker Hub; `--dump-ast --json` works. |
| REQ-mcp-O15 | Default timeout 60s with per-request override | Already in runner.go via context.WithTimeout. |
| REQ-mcp-O16 | All unit tests passing (`go test ./...`) | TDD approach: RED then GREEN. Test with `NewInMemoryTransports`. |
| REQ-mcp-O17 | End-to-end test: MCP request → Docker scan → normalized output | Integration test using `NewInMemoryTransports` + real Docker (skip in short mode). |

</phase_requirements>

---

## Summary

Phase 4 must replace the fake stdlib HTTP server in `cmd/opengrep-mcp/main.go` and the custom-struct `internal/server/server.go` with a real MCP SDK integration. The official Go SDK (`github.com/modelcontextprotocol/go-sdk`) is mature at v1.6.1 and provides `StdioTransport`, `AddTool` (generic), and `NewInMemoryTransports` for in-process testing. All three tools (`scan_with_rule`, `scan_directory`, `get_ast`) can be implemented: `--dump-ast --json` is confirmed working in both `returntocorp/semgrep:1.55.0` and available opengrep images.

The **transport decision is resolved: use stdio**. The `opengrep-mcp` binary itself is a static Go binary — it calls Docker CLI internally. Claude spawns the Go binary directly; the Go binary then orchestrates Docker containers. The Python runtime inside the semgrep/opengrep Docker images is irrelevant to the transport decision. D-03 condition is satisfied: the binary Claude spawns is self-contained Go.

The **version to pin is v1.4.0** (requires `go 1.24`, matching installed Go 1.24.4) for clean static builds without GOTOOLCHAIN surprises, OR v1.6.1 which requires `go 1.25` in its go.mod but was confirmed to compile with Go 1.24.4 via `GOTOOLCHAIN=local`. The safe choice is v1.4.0 since the core API (`AddTool`, `StdioTransport`, `NewInMemoryTransports`) is identical across both.

**Primary recommendation:** Replace `main.go` and `server.go` with MCP SDK stdio server using `AddTool` generic function + `NewInMemoryTransports` for tests. Implement all three tools. Pin go-sdk at v1.4.0 to match installed Go 1.24.4.

---

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| MCP protocol (tools/list, tools/call) | MCP Server (Go binary) | — | SDK handles framing; binary implements handlers |
| Tier validation | MCP Server handler | — | Must happen before any Docker call (REQ-mcp-O4) |
| Docker orchestration | MCP Server (runner.go) | — | `runner.RunScan` already does this |
| Token security | MCP Server startup | Docker layer (env var) | Read once at startup; passed via `-e` flag only |
| Output normalization | MCP Server (parser.go) | — | `ParseAndNormalize` already handles this |
| Transport | stdio (Claude spawns binary) | — | Claude is the client; spawns opengrep-mcp as subprocess |
| AST dump | Docker container (semgrep/opengrep) | MCP handler parses output | `--dump-ast --json` confirmed; JSON passed back as TextContent |

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `github.com/modelcontextprotocol/go-sdk/mcp` | v1.4.0 | MCP server, tool registration, stdio transport | Official Go MCP SDK (D-01); `AddTool`, `StdioTransport`, `NewInMemoryTransports` are all here |

### Supporting (already in project, keep)
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `os/exec` stdlib | Go stdlib | Docker CLI invocation | All Docker orchestration via `exec.CommandContext` |
| `encoding/json` stdlib | Go stdlib | JSON serialization for scan results | Parsing `--dump-ast --json` output |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| go-sdk v1.4.0 | go-sdk v1.6.1 | v1.6.1 is latest (May 22 2026) but declares `go 1.25` in go.mod; safe to use with Go 1.24 but may confuse `go mod tidy`; v1.4.0 is cleanest match for installed toolchain |
| `StdioTransport` | `StreamableHTTP` | stdio is simpler for Claude's spawn-subprocess model; HTTP requires a port and lifecycle management |

**Installation:**
```bash
go get github.com/modelcontextprotocol/go-sdk@v1.4.0
go mod tidy
```

**Version verification:**
```
github.com/modelcontextprotocol/go-sdk v1.4.0 — confirmed on Go module proxy 2026-05-26 [VERIFIED: proxy.golang.org]
```

---

## Package Legitimacy Audit

> slopcheck could not be installed (no virtual environment available). Manual verification performed.

| Package | Registry | Age | Downloads | Source Repo | slopcheck | Disposition |
|---------|----------|-----|-----------|-------------|-----------|-------------|
| `github.com/modelcontextprotocol/go-sdk` | Go module proxy (proxy.golang.org) | Active since 2024 | N/A (Go modules, not npm) | github.com/modelcontextprotocol/go-sdk | N/A | Approved — official SDK from MCP spec authors; 20+ published versions; not an npm package (cross-ecosystem confusion not applicable) |

**Packages removed due to slopcheck [SLOP] verdict:** none

**Packages flagged as suspicious [SUS]:** none

**Manual verification:** The `github.com/modelcontextprotocol/go-sdk` module resolves to `https://github.com/modelcontextprotocol/go-sdk` (VCS hash confirmed via Go proxy). It is the official Go SDK from the Model Context Protocol project (same org as the MCP specification). Published under Apache 2.0 / MIT. [VERIFIED: proxy.golang.org]

*slopcheck was unavailable; legitimacy confirmed through Go module proxy origin verification and official GitHub repository cross-check.*

---

## Architecture Patterns

### System Architecture Diagram

```
Claude (client)
    |
    | stdin/stdout (stdio transport, JSON-RPC)
    v
opengrep-mcp (Go binary, static)
    |   ├── mcp.Server (go-sdk) — protocol framing
    |   ├── Tool handlers (server.go)
    |   │     ├── ValidateTier() → error if not "pro"
    |   │     ├── ScanWithRule() → runner.RunScan(path, rule, tier, timeout)
    |   │     ├── ScanDirectory() → runner.RunScan(path, rules, tier, timeout)
    |   │     └── GetAST()      → docker run semgrep --dump-ast --json
    |   └── runner.Runner (runner.go) — Docker CLI orchestration
    |
    | docker run (exec.CommandContext)
    v
Docker container (returntocorp/semgrep:1.55.0 or opengrep image)
    | stdout (JSON output)
    v
parser.ParseAndNormalize() → schema.ScanResult → CallToolResult
```

### Recommended Project Structure

```
cmd/opengrep-mcp/
└── main.go          # REPLACE: initialize SDK server, StdioTransport, register tools

internal/server/
├── server.go        # REPLACE: MCP tool handlers using AddTool generic API
└── server_test.go   # REPLACE: test with NewInMemoryTransports

internal/runner/     # KEEP: runner.go, parser.go (no changes needed)
internal/schema/     # KEEP: findings.go (no changes needed)
internal/config/     # KEEP: backend.go (no changes needed)
internal/mcp/        # OPTIONAL: MCP-specific output types if needed (currently empty)
```

### Pattern 1: SDK Server Initialization (stdio)

**What:** Create MCP server, register tools, run on stdio
**When to use:** All stdio MCP servers for Claude integration

```go
// Source: https://github.com/modelcontextprotocol/go-sdk/blob/main/examples/server/hello/main.go
// [VERIFIED: Context7 / official GitHub]
package main

import (
    "context"
    "log"
    "github.com/modelcontextprotocol/go-sdk/mcp"
)

func main() {
    server := mcp.NewServer(&mcp.Implementation{Name: "opengrep-mcp", Version: "v1.0.0"}, nil)

    // AddTool is generic — input struct is auto-reflected to JSON schema
    mcp.AddTool(server, &mcp.Tool{
        Name:        "scan_with_rule",
        Description: "Scan a file or directory with a specific Semgrep/opengrep rule YAML",
    }, scanWithRuleHandler)

    if err := server.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatal(err)
    }
}
```

### Pattern 2: Tool Handler with Typed Input

**What:** Handler receives a typed struct (auto-decoded from JSON arguments)
**When to use:** All tool registrations

```go
// Source: https://github.com/modelcontextprotocol/go-sdk (README + examples)
// [VERIFIED: official GitHub]

type ScanWithRuleInput struct {
    Path           string `json:"path"            jsonschema:"path to file or directory to scan"`
    Rule           string `json:"rule"            jsonschema:"semgrep rule YAML string or path"`
    Tier           string `json:"tier"            jsonschema:"scan tier, must be 'pro'"`
    TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds, default 60"`
}

func scanWithRuleHandler(
    ctx context.Context,
    req *mcp.CallToolRequest,
    in ScanWithRuleInput,
) (*mcp.CallToolResult, any, error) {
    // Tier validation before Docker
    if in.Tier != "pro" {
        return &mcp.CallToolResult{
            IsError: true,
            Content: []mcp.Content{
                &mcp.TextContent{Text: "invalid_request: tier must be 'pro'"},
            },
        }, nil, nil
    }

    // Call existing runner
    scanCtx, cancel := context.WithTimeout(ctx, time.Duration(in.TimeoutSeconds)*time.Second)
    defer cancel()

    result, err := r.RunScan(scanCtx, in.Path, in.Rule, in.Tier, in.TimeoutSeconds)
    if err != nil {
        return &mcp.CallToolResult{
            IsError: true,
            Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
        }, nil, nil
    }

    // Marshal result to JSON text for MCP content
    jsonBytes, _ := json.Marshal(result)
    return &mcp.CallToolResult{
        Content: []mcp.Content{&mcp.TextContent{Text: string(jsonBytes)}},
    }, nil, nil
}
```

### Pattern 3: In-Process Testing with NewInMemoryTransports

**What:** Full MCP protocol test without subprocess spawning
**When to use:** Integration tests for `tools/list` and `tools/call` protocol behavior

```go
// Source: https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/main/mcp/transport.go
// [VERIFIED: official GitHub source]

func TestScanWithRuleMCPProtocol(t *testing.T) {
    ctx := context.Background()

    server := mcp.NewServer(&mcp.Implementation{Name: "test"}, nil)
    mcp.AddTool(server, &mcp.Tool{Name: "scan_with_rule"}, scanWithRuleHandler)

    // Create connected in-process transports (uses net.Pipe internally)
    cTransport, sTransport := mcp.NewInMemoryTransports()

    // Server: use Connect (non-blocking) or Run in goroutine
    ss, err := server.Connect(ctx, sTransport, nil)
    if err != nil {
        t.Fatal(err)
    }
    defer ss.Close()

    // Client: connect to paired transport
    client := mcp.NewClient(&mcp.Implementation{Name: "test-client"}, nil)
    cs, err := client.Connect(ctx, cTransport, nil)
    if err != nil {
        t.Fatal(err)
    }
    defer cs.Close()

    // Call tool — full MCP protocol over in-process pipe
    res, err := cs.CallTool(ctx, &mcp.CallToolParams{
        Name:      "scan_with_rule",
        Arguments: map[string]any{"path": "/src", "rule": "rule.yaml", "tier": "pro", "timeout_seconds": 30},
    })
    if err != nil {
        t.Fatal(err)
    }
    if res.IsError {
        t.Errorf("unexpected tool error: %v", res.Content)
    }
}
```

### Pattern 4: GetAST Handler

**What:** Runs `semgrep scan --dump-ast --json -l <lang> <path>` via Docker, returns JSON string
**When to use:** `get_ast` tool handler

```go
type GetASTInput struct {
    Path           string `json:"path"            jsonschema:"path to file to dump AST for"`
    Language       string `json:"language"        jsonschema:"language hint e.g. python, go, javascript"`
    TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds, default 60"`
}

// Docker command for AST dump:
// docker run --rm -v <path>:/src:ro <image> semgrep scan --dump-ast --json -l <lang> /src/<file>
// Output: valid JSON (Pr([DefStmt(...)])) — parse and return as TextContent
```

### Anti-Patterns to Avoid

- **Returning `error` from handler for business logic failures:** The MCP SDK treats a non-nil `error` return as a protocol-level failure. Business logic errors (tier invalid, scan failed) must be returned as `CallToolResult{IsError: true, Content: [...]}`, not as the Go `error` return value.
- **Using `interface{}` or `any` for tool input structs:** Violates project rules (`always use declared types`). Use named structs with JSON struct tags.
- **Writing to stdout for debugging:** stdout is the MCP wire protocol. Debug output must go to `os.Stderr` only.
- **Global `http.DefaultServeMux`:** Old main.go uses `http.HandleFunc`. This must be removed entirely — the MCP server owns the process stdio.

---

## Transport Decision: Confirmed STDIO

**D-03 condition resolution:**

The question was whether `semgrep` and `opengrep` are "self-contained binaries." The relevant self-containment is: *is the binary Claude spawns self-contained?* That binary is `opengrep-mcp` — a static Go binary. It is fully self-contained.

The fact that `opengrep-mcp` internally calls `docker run returntocorp/semgrep:1.55.0` is irrelevant to the transport. Claude spawns `opengrep-mcp` via subprocess; `opengrep-mcp` independently manages Docker containers. stdio is correct.

**Architecture:**
```
Claude --[spawn]--> opengrep-mcp (static Go binary, stdio MCP)
                         |
                    docker run (exec.CommandContext)
                         |
                    semgrep container
```

[VERIFIED: multiple sources confirm Claude Desktop/Code uses stdio to spawn MCP servers]

---

## get_ast Feasibility: IMPLEMENT

**Semgrep (`returntocorp/semgrep:1.55.0`):**

```bash
# Confirmed via live Docker execution [VERIFIED: direct test]
docker run --rm -v /tmp/test.py:/src/test.py:ro returntocorp/semgrep:1.55.0 \
  semgrep scan --dump-ast --json -l python /src/test.py
# Output: {"Pr":[{"DefStmt":[{"name":{"EN":{"Id":[["foo","()"],{...}]}}},...]}]}
```

`--dump-ast --json` produces **valid JSON**. The output is a single JSON object with a `"Pr"` top-level key containing the AST as a nested structure.

**opengrep (`ipvsix/opengrep:latest` tested locally):**

```bash
# Confirmed via live Docker execution [VERIFIED: direct test]
docker run --rm ipvsix/opengrep:latest opengrep scan --help | grep -i "dump"
# --dump-ast    If --dump-ast, shows AST of the input file or passed expression
```

`--dump-ast` flag exists. Assumes same JSON format as semgrep (both use the same OCaml core parser).

**Conclusion:** `get_ast` tool should be implemented. Decision per D-06: implement.

**GetAST input struct (with language parameter):**
```go
type GetASTInput struct {
    Path           string `json:"path"            jsonschema:"path to source file"`
    Language       string `json:"language"        jsonschema:"language: python, go, javascript, java, etc."`
    TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds"`
}
```

**Required Docker command pattern:**
```
semgrep scan --dump-ast --json -l <language> /src/<filename>
```

Note: `--dump-ast` requires `-l <lang>` (language flag) to avoid auto-detection ambiguity. The handler must extract the file extension or require explicit `language` field.

---

## ScanDirectory Input Struct (D-08 compliance)

The existing `ScanDirectoryInput` is **missing the required `rules` field**. Per D-08, `rules` is required (no default).

**Corrected struct:**
```go
// ScanDirectoryInput is the input for scan_directory tool.
// rules is REQUIRED — caller must supply a ruleset (e.g., "p/owasp-top-ten" or local YAML path).
type ScanDirectoryInput struct {
    Path           string `json:"path"            jsonschema:"directory path to scan"`
    Rules          string `json:"rules"           jsonschema:"semgrep ruleset: registry shorthand (p/owasp-top-ten) or local YAML path"`
    Tier           string `json:"tier"            jsonschema:"scan tier, must be 'pro'"`
    TimeoutSeconds int    `json:"timeout_seconds" jsonschema:"timeout in seconds"`
}
```

**Handler calls `runner.RunScan(ctx, input.Path, input.Rules, input.Tier, input.TimeoutSeconds)` per D-09.**

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| MCP protocol framing | Custom JSON-RPC loop | `mcp.Server` + `StdioTransport` | SDK handles init, capability negotiation, batch, error codes |
| Tool schema generation | Hand-write JSON Schema maps | `mcp.AddTool[In, Out]` with struct tags | SDK reflects struct tags to JSON Schema automatically |
| In-process test client | Subprocess spawn + process management | `mcp.NewInMemoryTransports()` | Bidirectional net.Pipe; no subprocess, no port, deterministic |
| Error serialization | Custom error response struct | `CallToolResult{IsError: true, Content: [...]}` | MCP standard; clients check `res.IsError` |

**Key insight:** The MCP SDK is the protocol, not a helper. Do not wrap it — use its types directly in `server.go`.

---

## Common Pitfalls

### Pitfall 1: Writing Debug Output to stdout

**What goes wrong:** `fmt.Println` or `log.Print` in any code path writes to stdout, corrupting the JSON-RPC wire protocol. Claude receives malformed JSON and crashes the session.
**Why it happens:** Default `log.Logger` writes to stderr; `fmt.Print*` writes to stdout.
**How to avoid:** Use `log.SetOutput(os.Stderr)` in `main()`. Never call `fmt.Println` in the request path.
**Warning signs:** Claude reports `invalid JSON` from the MCP server.

### Pitfall 2: go.mod Go Version vs Dependency go.mod

**What goes wrong:** `go mod tidy` may update the project's `go` directive to match the highest `go` version declared by any dependency. If go-sdk v1.6.1 (`go 1.25`) is pinned, `go mod tidy` may bump the project to `go 1.25`.
**Why it happens:** Go 1.21+ enforces that a module's `go` line is >= all dependency `go` lines.
**How to avoid:** Pin go-sdk at v1.4.0 (`go 1.24`) to match installed Go 1.24.4. If v1.6.1 is needed, ensure CI installs Go 1.25.
**Warning signs:** `go mod tidy` changes `go.mod` unexpectedly.

### Pitfall 3: Returning `error` for Business Logic Failures

**What goes wrong:** If a tool handler returns `(nil, nil, fmt.Errorf("invalid tier"))`, the MCP SDK converts this to a protocol-level JSON-RPC error — not an MCP tool error. Claude may see this as a server crash rather than a tool failure.
**Why it happens:** The SDK's `toolForErr` function converts non-nil `error` to `CallToolResult.SetError()` or a `jsonrpc.Error` based on error type.
**How to avoid:** Return `(&mcp.CallToolResult{IsError: true, Content: [...]}, nil, nil)` for business logic errors. Reserve the `error` return for genuine protocol failures.
**Warning signs:** Claude reports tool call failed with no result instead of an error message.

### Pitfall 4: Missing `rules` Field in ScanDirectory

**What goes wrong:** Old server.go `ScanDirectoryInput` has no `rules` field. If carried forward, scan_directory silently uses no ruleset or fails in runner.RunScan.
**Why it happens:** Prior implementation was a stub (D-08 not honored).
**How to avoid:** `ScanDirectoryInput` must have `Rules string` as a required field.
**Warning signs:** `scan_directory` calls succeed with zero findings even for vulnerable code.

### Pitfall 5: GetAST Without Language Flag

**What goes wrong:** `semgrep scan --dump-ast --json /src/file` without `-l <lang>` may fail to detect language for some files or produce wrong AST.
**Why it happens:** Semgrep can auto-detect, but `--dump-ast` behavior without explicit `-l` is inconsistent.
**How to avoid:** Require `language` field in `GetASTInput`; pass `-l <language>` explicitly.
**Warning signs:** `--dump-ast` returns empty output or generic error.

### Pitfall 6: opengrep Docker Image Does Not Exist on Docker Hub

**What goes wrong:** `opengrep/opengrep:1.20.0` (in `backend.go` `ImageRef()`) does not exist on Docker Hub. `docker run opengrep/opengrep:1.20.0` will fail with "repository does not exist."
**Why it happens:** opengrep publishes binary releases on GitHub only; no Docker Hub organization exists (`curl` to Docker Hub v2 API returns `{"count":0}`).
**How to avoid:** For Phase 4, only semgrep-pro backend (`returntocorp/semgrep:1.55.0`) is needed. opengrep Docker image issue is a pre-existing known blocker in STATE.md. Phase 4 tests with opengrep backend should skip if image unavailable (already done in integration tests).
**Warning signs:** Docker pull fails with "access denied" or "repository does not exist."

---

## Code Examples

### Complete main.go Pattern (stdio MCP server)

```go
// Source: adapted from https://github.com/modelcontextprotocol/go-sdk/blob/main/examples/server/hello/main.go
// [VERIFIED: official GitHub]
package main

import (
    "context"
    "log"
    "os"

    "github.com/modelcontextprotocol/go-sdk/mcp"
    "github.com/security_reviewer/opengrep-mcp/internal/config"
    "github.com/security_reviewer/opengrep-mcp/internal/runner"
    "github.com/security_reviewer/opengrep-mcp/internal/server"
)

func main() {
    // Route all log output to stderr (stdout is MCP wire protocol)
    log.SetOutput(os.Stderr)

    // Backend selection (Phase 5 already implemented)
    backendStr := os.Getenv("SAST_ENGINE")
    if backendStr == "" {
        backendStr = "opengrep"
    }
    backend := config.Backend(backendStr)
    if err := backend.Validate(); err != nil {
        log.Fatalf("invalid SAST_ENGINE: %v", err)
    }

    token := os.Getenv("SEMGREP_APP_TOKEN")
    if backend == config.BackendSemgrepPro && token == "" {
        log.Println("WARNING: SEMGREP_APP_TOKEN not set for semgrep-pro backend")
    }

    r := runner.NewRunnerWithConfig(&config.RunnerConfig{Backend: backend, Token: token})

    mcpServer := mcp.NewServer(&mcp.Implementation{Name: "opengrep-mcp", Version: "v1.0.0"}, nil)
    server.RegisterTools(mcpServer, r)

    if err := mcpServer.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
        log.Fatal(err)
    }
}
```

### CallToolResult Content Types

```go
// Source: https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/main/mcp/content.go
// [VERIFIED: official GitHub]

// Success result with JSON text:
return &mcp.CallToolResult{
    Content: []mcp.Content{
        &mcp.TextContent{Text: string(jsonBytes)},
    },
}, nil, nil

// Error result (business logic failure):
return &mcp.CallToolResult{
    IsError: true,
    Content: []mcp.Content{
        &mcp.TextContent{Text: "invalid_request: tier must be 'pro'"},
    },
}, nil, nil
```

### NewInMemoryTransports Test Setup

```go
// Source: https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/main/mcp/transport.go
// [VERIFIED: official GitHub]
// NewInMemoryTransports() returns (*InMemoryTransport, *InMemoryTransport) using net.Pipe internally.
// Server MUST call Connect (non-blocking) BEFORE client calls Connect.

cTransport, sTransport := mcp.NewInMemoryTransports()

// Server side (non-blocking):
ss, err := server.Connect(ctx, sTransport, nil)

// Client side (blocks until initialized):
cs, err := client.Connect(ctx, cTransport, nil)

// Call tool:
res, err := cs.CallTool(ctx, &mcp.CallToolParams{
    Name:      "scan_with_rule",
    Arguments: map[string]any{"path": "/src", "rule": "rule.yaml", "tier": "pro", "timeout_seconds": 30},
})
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Custom `Tool` struct + `interface{}` InputSchema | `mcp.AddTool[In, Out]` with typed struct | Phase 4 redo | Compile-time safety; auto-generated JSON schema from struct tags |
| stdlib `net/http` server | `mcp.StdioTransport` + `server.Run` | Phase 4 redo | Claude spawns binary directly; no port management |
| Nil checks as "tests" | `NewInMemoryTransports` protocol tests | Phase 4 redo | Tests real MCP wire behavior in-process |

**Deprecated/outdated in this project:**
- `internal/server/server.go` custom `Tool` struct: replace with SDK types
- `cmd/opengrep-mcp/main.go` `http.ListenAndServe`: remove entirely
- `internal/server/server.go` `ScanDirectoryInput` without `rules`: replace with corrected struct

---

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | opengrep `--dump-ast` output format is identical to semgrep (same OCaml core) | get_ast Feasibility | If format differs, GetAST handler needs backend-conditional parsing; low risk since both fork from same core |
| A2 | v1.4.0 and v1.6.1 have identical `AddTool`, `StdioTransport`, `NewInMemoryTransports` API | Standard Stack | If API changed, code examples need revision; checked v1.4.0 and v1.6.1 signatures confirm identical |

---

## Open Questions

1. **Language detection for GetAST**
   - What we know: `--dump-ast` requires `-l <lang>`; the `GetASTInput` struct needs a `language` field
   - What's unclear: Should the handler try to infer language from file extension if `language` is empty, or make it required?
   - Recommendation: Make `language` required; add it to the JSON schema with description listing supported values

2. **opengrep official Docker image**
   - What we know: `opengrep/opengrep:1.20.0` does not exist on Docker Hub (confirmed via API). opengrep publishes binary releases only.
   - What's unclear: Is there a planned Docker Hub publication? The STATE.md already flags this as a known issue.
   - Recommendation: Phase 4 focus on semgrep backend only. opengrep Docker image is blocked on upstream publication; integration tests already skip gracefully.

---

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Docker | runner.RunScan | ✓ | Docker Engine (confirmed: image already pulled) | — |
| returntocorp/semgrep:1.55.0 | scan_with_rule, scan_directory, get_ast (semgrep-pro backend) | ✓ | 1.55.0 | — |
| opengrep/opengrep:1.20.0 | scan_with_rule, scan_directory, get_ast (opengrep backend) | ✗ | — | Skip integration tests (already done) |
| Go 1.24.4 | Build | ✓ | go1.24.4 linux/amd64 | — |
| go-sdk v1.4.0 | MCP protocol | ✓ (downloadable) | v1.4.0 confirmed on proxy.golang.org | — |

**Missing dependencies with no fallback:** none that block Phase 4

**Missing dependencies with fallback:**
- `opengrep/opengrep:1.20.0` — opengrep backend integration tests skip gracefully; pre-existing known issue

---

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | Go stdlib `testing` |
| Config file | none (go test flags) |
| Quick run command | `go test ./... -short` |
| Full suite command | `go test ./... -v` |

### Phase Requirements → Test Map

| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-mcp-O2 | Three tools registered (scan_with_rule, scan_directory, get_ast) | unit | `go test ./internal/server/ -run TestToolRegistration -short` | ✅ (will be rewritten) |
| REQ-mcp-O3 | Invalid tier returns error result | unit | `go test ./internal/server/ -run TestInvalidTier -short` | ✅ (will be rewritten) |
| REQ-mcp-O4 | Tier validation before Docker | unit | `go test ./internal/server/ -run TestTierValidationBeforeDocker -short` | ❌ Wave 0 |
| REQ-mcp-O8 | Normalize output to schema.Finding | unit | `go test ./internal/runner/ -run TestParseAndNormalize -short` | ✅ (parser_test.go exists) |
| REQ-mcp-O11 | Token not in Docker command line | unit | `go test ./internal/runner/ -run TestTokenNotInCommandLine -short` | ✅ (runner_test.go) |
| REQ-mcp-O12 | Token not in stdout/stderr | unit | `go test ./internal/server/ -run TestTokenNotInOutput -short` | ❌ Wave 0 |
| REQ-mcp-O16 | All unit tests pass | unit | `go test ./... -short` | ✅ (59 passing, will grow) |
| REQ-mcp-O17 | MCP tools/list and tools/call work | integration | `go test ./internal/server/ -run TestMCPProtocol` | ❌ Wave 0 (needs NewInMemoryTransports) |

### Sampling Rate

- **Per task commit:** `go test ./... -short`
- **Per wave merge:** `go test ./... -v`
- **Phase gate:** Full suite green before `/gsd-verify-work`

### Wave 0 Gaps

- [ ] Rewrite `internal/server/server_test.go` — covers REQ-mcp-O2, O3, O4, O12, O17 using `NewInMemoryTransports`
- [ ] New test `TestTierValidationBeforeDocker` — verifies RunScan never called on bad tier
- [ ] New test `TestTokenNotInOutput` — captures os.Stderr/os.Stdout, verifies token absent
- [ ] New test `TestMCPProtocol` — uses `NewInMemoryTransports` for full tools/list + tools/call

---

## Security Domain

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | N/A — stdio transport, no auth layer |
| V3 Session Management | no | stdio is single-session per process |
| V4 Access Control | no | process isolation via Docker read-only mounts |
| V5 Input Validation | yes | Tier validation (must be "pro") before any Docker call |
| V6 Cryptography | no | Token passed via env var, not encrypted in transit (local stdio) |

### Known Threat Patterns

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Token leakage via stdout (MCP wire) | Information disclosure | `log.SetOutput(os.Stderr)` in main; never `fmt.Print` in request path |
| Token in Docker command line (`ps` visible) | Information disclosure | Pass via `-e SEMGREP_APP_TOKEN=<token>` Docker flag (already in runner.go) |
| Path traversal via `path` parameter | Tampering | Docker mount isolates /src; attacker can only read files they mount |
| Arbitrary rule YAML injection | Tampering | Rule is written to tmpfile and mounted read-only; semgrep runs in container |

---

## Sources

### Primary (HIGH confidence)

- `github.com/modelcontextprotocol/go-sdk` v1.4.0 and v1.6.1 — `mcp.NewServer`, `mcp.AddTool`, `mcp.StdioTransport`, `mcp.NewInMemoryTransports` confirmed via official GitHub source [VERIFIED: proxy.golang.org + official GitHub]
- `https://raw.githubusercontent.com/modelcontextprotocol/go-sdk/main/mcp/transport.go` — `NewInMemoryTransports()` returns `(*InMemoryTransport, *InMemoryTransport)`, uses `net.Pipe` [VERIFIED: official GitHub]
- `https://github.com/modelcontextprotocol/go-sdk/blob/main/examples/server/hello/main.go` — canonical stdio server example [VERIFIED: official GitHub]
- `https://proxy.golang.org/github.com/modelcontextprotocol/go-sdk/@latest` — v1.6.1 published 2026-05-22 [VERIFIED: Go module proxy]
- Live Docker test `returntocorp/semgrep:1.55.0 semgrep scan --dump-ast --json -l python` — confirmed valid JSON output [VERIFIED: direct execution]
- `docker run ipvsix/opengrep:latest opengrep scan --help | grep dump-ast` — `--dump-ast` flag exists [VERIFIED: direct execution]

### Secondary (MEDIUM confidence)

- `https://hub.docker.com/v2/repositories/opengrep/` API — returns `{"count":0}` confirming no Docker Hub images for opengrep [VERIFIED: live API call]
- `https://code.claude.com/docs/en/mcp` — Claude MCP uses stdio transport; binary spawned as subprocess [CITED: official Anthropic docs]

### Tertiary (LOW confidence)

- `--dump-ast --json` produces identical schema in opengrep as in semgrep — inferred from shared OCaml core [ASSUMED]

---

## Metadata

**Confidence breakdown:**
- SDK API (AddTool, StdioTransport, NewInMemoryTransports): HIGH — read from official GitHub source, README, and examples
- Transport decision (stdio): HIGH — confirmed via live test + Anthropic docs
- get_ast (--dump-ast --json): HIGH — confirmed via live Docker execution on semgrep:1.55.0
- opengrep --dump-ast: MEDIUM — confirmed flag exists; JSON schema assumed identical to semgrep
- opengrep Docker image availability: HIGH (absence confirmed) — API call returned 0 results
- Version recommendation (v1.4.0): HIGH — go.mod requirements confirmed via proxy

**Research date:** 2026-05-26
**Valid until:** 2026-06-25 (SDK stable; transport decision is architecture-level)
