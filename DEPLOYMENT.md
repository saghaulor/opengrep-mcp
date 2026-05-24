# opengrep-mcp Deployment Guide

This guide covers deploying the opengrep-mcp MCP server with your choice of SAST backend: Semgrep Pro or opengrep.

## Prerequisites

### System Requirements

- **Docker:** 20.10+ (for container orchestration)
- **Go:** 1.21+ (only if building from source)
- **Memory:** 512MB minimum (1GB+ recommended for large scans)
- **Disk:** 2GB for Docker images

### Backend-Specific Requirements

#### Semgrep Pro
- **Docker:** Docker daemon with pull access to `returntocorp/semgrep:1.55.0`
- **Token:** `SEMGREP_APP_TOKEN` environment variable (obtain from [Semgrep Dashboard](https://semgrep.dev/manage/settings/tokens))
- **Network:** HTTPS access to Semgrep cloud (for license validation, if configured)

#### opengrep
- **Docker:** Docker daemon with pull access to `opengrep/opengrep:1.20.0`
- **Token:** None required
- **Network:** None required (fully offline-capable)

## Backend Selection

### Environment Variable: SAST_ENGINE

The `SAST_ENGINE` environment variable selects which SAST backend to use:

```bash
# Use opengrep (open-source, no token required)
export SAST_ENGINE=opengrep

# Use Semgrep Pro (advanced features, requires token)
export SAST_ENGINE=semgrep-pro

# If unset, defaults to opengrep (forward-looking default per Phase 5)
```

**Valid values:**
- `semgrep-pro` — Semgrep Pro with token-based auth
- `opengrep` — opengrep open-source engine

**Invalid values cause immediate startup failure** with error message: "invalid SAST_ENGINE value: [value]"

### Image Selection

The backend enum automatically selects the correct Docker image:

| Backend | Image | Version | Token |
|---------|-------|---------|-------|
| semgrep-pro | returntocorp/semgrep | 1.55.0 | Required |
| opengrep | opengrep/opengrep | 1.20.0 | Not needed |

Images are pinned to specific versions (never `latest`) for reproducibility and security.

---

## Deployment 1: Semgrep Pro (Advanced)

Use Semgrep Pro for advanced security analysis with commercial support and frequent rule updates.

### Step 1: Obtain Token

1. Visit [Semgrep Dashboard](https://semgrep.dev/manage/settings/tokens)
2. Sign in with your Semgrep account
3. Click "Create API Token"
4. Copy the token value

### Step 2: Set Environment Variables

```bash
# Token from Semgrep Dashboard
export SEMGREP_APP_TOKEN=your_token_here

# Backend selector
export SAST_ENGINE=semgrep-pro
```

**Security:** Never commit tokens to version control. Use secret management systems in production.

### Step 3: Build the Binary

```bash
cd /home/saghaulor/code/opengrep-mcp

# Build static binary
make build

# Output: ./bin/opengrep-mcp
```

### Step 4: Run the Server

```bash
# Start MCP server on port 8000
./bin/opengrep-mcp

# Expected output:
# Backend: semgrep-pro
# Listening on port 8000...
```

The server is now ready to handle MCP requests. Test with:

```bash
# In another terminal
curl -X POST http://localhost:8000/mcp/tools/scan_with_rule \
  -H "Content-Type: application/json" \
  -d '{
    "rule_yaml": "rules:\n  - id: test\n    pattern: print(...)\n    message: Found print\n    languages: [python]\n    severity: INFO",
    "paths": ["app.py"],
    "tier": "pro",
    "timeout_seconds": 30
  }'
```

### Step 5: Production Considerations

#### Token Management
- **Secret storage:** Use Docker secrets or environment variable injection from a secret manager
- **Rotation:** Rotate tokens every 90 days
- **Monitoring:** Log all scans (never the token itself) for audit trails
- **No logging:** Token never appears in stdout, stderr, or logs

#### Reverse Proxy
Deploy behind a reverse proxy (nginx, HAProxy) for:
- TLS/HTTPS termination
- Load balancing
- Rate limiting
- Access control

```nginx
server {
    listen 443 ssl;
    server_name sast.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location /mcp {
        proxy_pass http://localhost:8000/mcp;
        proxy_set_header X-Forwarded-For $remote_addr;
        
        # Rate limiting
        limit_req zone=api burst=10 nodelay;
    }
}
```

#### Monitoring & Logging
```bash
# Monitor scan execution (without exposing token)
./bin/opengrep-mcp 2>&1 | grep -v SEMGREP_APP_TOKEN

# Health check endpoint
curl http://localhost:8000/health  # Not implemented yet; add in Phase 6
```

### Docker Compose Example (Semgrep Pro)

```yaml
version: '3.8'

services:
  opengrep-mcp:
    build: .
    ports:
      - "8000:8000"
    environment:
      SAST_ENGINE: semgrep-pro
      SEMGREP_APP_TOKEN: ${SEMGREP_APP_TOKEN}  # From .env or secret
    secrets:
      - semgrep_token
    volumes:
      - /tmp:/tmp  # Writable temp directory
    security_opt:
      - no-new-privileges:true
    read_only_root_filesystem: true
    cap_drop:
      - ALL
    cap_add:
      - NET_BIND_SERVICE

secrets:
  semgrep_token:
    external: true
```

Deploy with:
```bash
# Load token from environment (never commit to git)
export SEMGREP_APP_TOKEN=your_token_from_secret_manager
docker compose up -d
```

---

## Deployment 2: opengrep (Open-Source, Recommended)

Use opengrep for open-source SAST without commercial dependencies or token management.

### Step 1: No Setup Required

opengrep requires no API token or authentication. It works offline and is self-contained.

### Step 2: Set Environment Variable

```bash
# Backend selector (or leave unset for default)
export SAST_ENGINE=opengrep
```

### Step 3: Build the Binary

```bash
cd /home/saghaulor/code/opengrep-mcp

# Build static binary
make build

# Output: ./bin/opengrep-mcp
```

### Step 4: Run the Server

```bash
# Start MCP server on port 8000
./bin/opengrep-mcp

# Expected output:
# Backend: opengrep
# Listening on port 8000...
```

The server is now ready. Test with:

```bash
# In another terminal
curl -X POST http://localhost:8000/mcp/tools/scan_directory \
  -H "Content-Type: application/json" \
  -d '{
    "path": "src",
    "tier": "pro",
    "timeout_seconds": 30
  }'
```

### Step 5: Production Considerations

#### No Token Management Required
- No secrets to rotate
- No token storage needed
- Simplified deployment pipeline
- Suitable for air-gapped/offline environments

#### Reverse Proxy
Same as Semgrep Pro:

```nginx
server {
    listen 443 ssl;
    server_name sast.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location /mcp {
        proxy_pass http://localhost:8000/mcp;
    }
}
```

#### Monitoring & Logging
```bash
# Monitor scan execution (no secrets to hide)
./bin/opengrep-mcp 2>&1 | tee scan.log

# Health check
curl http://localhost:8000/health
```

### Docker Compose Example (opengrep)

```yaml
version: '3.8'

services:
  opengrep-mcp:
    build: .
    ports:
      - "8000:8000"
    environment:
      SAST_ENGINE: opengrep
    volumes:
      - /tmp:/tmp  # Writable temp directory
    security_opt:
      - no-new-privileges:true
    read_only_root_filesystem: true
    cap_drop:
      - ALL
    cap_add:
      - NET_BIND_SERVICE
```

Deploy with:
```bash
docker compose up -d
```

No environment variable file needed. Simpler, more secure pipeline.

---

## Upgrading from Phase 4 → Phase 5

**This is a breaking change.** Phase 4 defaulted to Semgrep Pro; Phase 5 defaults to opengrep.

### Migration Path

#### Option 1: Keep Semgrep Pro (No changes to deployment)

If you want to maintain Phase 4 behavior, explicitly set `SAST_ENGINE=semgrep-pro`:

```bash
# In existing deployment, add:
export SAST_ENGINE=semgrep-pro
export SEMGREP_APP_TOKEN=your_existing_token

# Restart service
./bin/opengrep-mcp
```

No code changes needed. Your existing deployment continues to work.

#### Option 2: Adopt opengrep (Forward-looking)

Recommended for new deployments:

```bash
# Remove all token configuration
# unset SEMGREP_APP_TOKEN (if set)

# Explicitly set new default
export SAST_ENGINE=opengrep

# Rebuild and restart
make clean && make build
./bin/opengrep-mcp
```

Benefits of opengrep:
- ✓ No token management
- ✓ Open-source (LGPL-2.1)
- ✓ Community-driven
- ✓ Advanced taint analysis
- ✓ Offline-capable
- ✓ Cost-free

#### Option 3: Run Both (During Transition)

Deploy two separate instances:

```bash
# Instance 1: opengrep (port 8000)
export SAST_ENGINE=opengrep
./bin/opengrep-mcp &

# Instance 2: Semgrep Pro (port 8001, different binary)
export SAST_ENGINE=semgrep-pro
export SEMGREP_APP_TOKEN=token
/path/to/opengrep-mcp-semgrep &
```

Route requests by backend using a proxy:
```nginx
location /mcp/opengrep { proxy_pass http://localhost:8000/mcp; }
location /mcp/semgrep { proxy_pass http://localhost:8001/mcp; }
```

### Breaking Change Details

| Aspect | Phase 4 | Phase 5 |
|--------|---------|---------|
| Default backend | semgrep-pro | **opengrep** |
| Environment var | OPENGREP_BACKEND (old name) | **SAST_ENGINE** (new name, generic) |
| Token required | Always | Only for semgrep-pro |
| Image | returntocorp/semgrep:1.55.0 | opengrep/opengrep:1.20.0 (by default) |
| Cost | Commercial | Free (opengrep) |

**Why this change?** Opengrep is forward-looking: open-source, no commercial dependency, advanced features. Semgrep Pro remains fully supported by setting `SAST_ENGINE=semgrep-pro`.

---

## Switching Backends

You can switch backends at runtime without recompiling or code changes:

```bash
# Currently running opengrep (port 8000)
docker exec opengrep-mcp-container \
  bash -c "export SAST_ENGINE=semgrep-pro && ./bin/opengrep-mcp"

# Or stop/restart with new env var:
docker stop opengrep-mcp-container
export SAST_ENGINE=semgrep-pro
docker compose up -d
```

**Output is identical:** Both backends produce the same Finding schema, so no client changes needed.

---

## Troubleshooting

### Error: "invalid SAST_ENGINE value: xyz"

**Cause:** `SAST_ENGINE` environment variable contains invalid value.

**Solution:**
```bash
# Check current value
echo $SAST_ENGINE

# Set to valid value
export SAST_ENGINE=opengrep     # or semgrep-pro
./bin/opengrep-mcp
```

**Valid values:** `semgrep-pro`, `opengrep` only.

### Error: "missing SEMGREP_APP_TOKEN for semgrep-pro backend"

**Cause:** Using `SAST_ENGINE=semgrep-pro` without token.

**Solution:**
```bash
# Set token from Semgrep Dashboard
export SEMGREP_APP_TOKEN=your_token_here
./bin/opengrep-mcp
```

Or switch to opengrep (no token needed):
```bash
export SAST_ENGINE=opengrep
./bin/opengrep-mcp
```

### Error: "Unable to find image 'returntocorp/semgrep:1.55.0'"

**Cause:** Semgrep Pro image not available on Docker Hub or network unreachable.

**Solution:**
```bash
# Pull the image explicitly
docker pull returntocorp/semgrep:1.55.0

# Verify availability
docker images | grep semgrep
```

If pull fails, check:
- Docker daemon is running: `docker ps`
- Network connectivity: `curl -I https://registry.hub.docker.com`
- Docker credentials: `docker login` (if using private registry)

### Error: "Unable to find image 'opengrep/opengrep:1.20.0'"

**Cause:** opengrep image not available on Docker Hub (may not be released yet).

**Current status:** As of 2026-05-24, opengrep:1.20.0 is not available on Docker Hub. Integration tests skip gracefully.

**Workaround (if available):**
```bash
# Check alternative registries
docker pull ghcr.io/opengrep/opengrep:1.20.0

# Update ImageRef() in internal/config/backend.go if using different image
```

**Resolution:** Wait for opengrep:1.20.0 release on Docker Hub, or contact opengrep developers for availability.

### Scan Results Differ Between Backends

**Expected:** Both backends should produce identical Finding objects (same schema).

**If different:**
1. Check Semgrep/opengrep version compatibility (1.55.0 vs 1.20.0)
2. Verify identical rule input (YAML must match)
3. Check for backend-specific features (opengrep taint analysis vs Semgrep Pro)
4. File issue with [Semgrep](https://github.com/returntocorp/semgrep/issues) or [opengrep](https://github.com/opengrep/opengrep/issues)

See [REQUIREMENTS.md](/.planning/REQUIREMENTS.md) for expected parity.

---

## Security Hardening

### Token Management

**Semgrep Pro only:**

```bash
# NEVER log the token
./bin/opengrep-mcp 2>&1 | grep -v SEMGREP_APP_TOKEN

# NEVER commit to version control
echo "SEMGREP_APP_TOKEN=*" >> .gitignore

# Use secret managers in production
# Docker Secrets:
echo "token_value" | docker secret create semgrep_token -
# Kubernetes:
kubectl create secret generic semgrep-token --from-literal=token=token_value
# AWS Secrets Manager:
aws secretsmanager create-secret --name semgrep-token --secret-string token_value
```

### Docker Security

Apply principle of least privilege:

```yaml
# In docker-compose.yml or pod spec
security_context:
  runAsNonRoot: true
  runAsUser: 1000
  readOnlyRootFilesystem: true
  allowPrivilegeEscalation: false
  capabilities:
    drop:
      - ALL
    add:
      - NET_BIND_SERVICE  # Only if not using reverse proxy
```

### Network Security

```nginx
# TLS only (no HTTP)
server {
    listen 443 ssl http2;
    listen [::]:443 ssl http2;
    server_name sast.example.com;
    
    ssl_protocols TLSv1.2 TLSv1.3;
    ssl_ciphers HIGH:!aNULL:!MD5;
    ssl_prefer_server_ciphers on;
    
    # HSTS
    add_header Strict-Transport-Security "max-age=31536000; includeSubDomains" always;
}
```

### Scanning Untrusted Code

```bash
# Use separate container/machine if scanning untrusted code
# The scanner has filesystem access to the entire /src volume

docker run --rm \
  -v /untrusted/code:/src:ro \
  -v /tmp:/tmp \
  --network none \
  opengrep/opengrep:1.20.0 \
  semgrep --json /src
```

---

## References

### Architecture & Design
- [ROADMAP.md](/.planning/ROADMAP.md) — Phase 4 & 5 roadmap
- [REQUIREMENTS.md](/.planning/REQUIREMENTS.md) — Requirements with REQ-IDs
- [.planning/phases/05/RESEARCH.md](/.planning/phases/05/RESEARCH.md) — Backend architecture research

### Backend Documentation
- [Semgrep Pro](https://semgrep.dev/) — Rule library, documentation
- [opengrep GitHub](https://github.com/opengrep/opengrep) — Source code, issues
- [Semgrep Rules](https://semgrep.dev/r) — Available rule library

### MCP & Integration
- [Model Context Protocol](https://modelcontextprotocol.io/) — MCP specification
- [Anthropic Go SDK](https://github.com/anthropics/anthropic-sdk-go) — SDK documentation

### Previous Phases
- [Phase 4 Summary](/.planning/phases/04/04-03-SUMMARY.md) — MCP Foundation completion

---

## Support

For issues with:
- **opengrep-mcp:** File issues in the project repository
- **Semgrep Pro:** Contact Semgrep.dev or file issues in [returntocorp/semgrep](https://github.com/returntocorp/semgrep/issues)
- **opengrep:** File issues in [opengrep/opengrep](https://github.com/opengrep/opengrep/issues)

---

*DEPLOYMENT.md created: 2026-05-24 (Phase 5 Plan 3)*
*Updated: Includes Phase 4 → Phase 5 upgrade guide and breaking change documentation*
