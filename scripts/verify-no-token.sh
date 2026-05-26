#!/usr/bin/env bash
# scripts/verify-no-token.sh — Binary token-leak inspection (REQ-mcp-O13)
#
# Purpose: Verify that no secret token is embedded in the compiled binary.
#
# Token is read from SEMGREP_APP_TOKEN at runtime and passed to Docker via
# the -e flag only. It is never compiled into the binary. This script proves
# that invariant by running `strings` over the ELF binary and grepping for
# each needle.
#
# Negative case: A needle embedded in the binary causes `strings | grep` to
# return exit 0 (match found). This script treats any match as a hard
# failure and exits 1 immediately. Only when all needles produce no match
# does the script exit 0 with "no token embedded".
#
# Usage:
#   bash scripts/verify-no-token.sh
#   make verify-token   (builds first, then runs this script)

set -euo pipefail

BINARY="bin/opengrep-mcp"
SENTINEL="SENTINEL-TOKEN-DO-NOT-LEAK-04"

# Build the binary if it is missing.
if [ ! -f "$BINARY" ]; then
    echo "Binary $BINARY not found. Building..."
    CGO_ENABLED=0 go build -o "$BINARY" ./cmd/opengrep-mcp
fi

# Verify strings(1) is available.
if ! command -v strings > /dev/null 2>&1; then
    echo "ERROR: 'strings' utility not found. Install binutils." >&2
    exit 1
fi

LEAK_FOUND=0

# --- Check sentinel (test token used in automated tests) ---
if strings "$BINARY" | grep -qF "$SENTINEL"; then
    echo "TOKEN LEAK: sentinel '$SENTINEL' is embedded in $BINARY" >&2
    LEAK_FOUND=1
fi

# --- Check real token (if set in env at verification time) ---
if [ -n "${SEMGREP_APP_TOKEN:-}" ]; then
    if strings "$BINARY" | grep -qF "$SEMGREP_APP_TOKEN"; then
        echo "TOKEN LEAK: SEMGREP_APP_TOKEN value is embedded in $BINARY" >&2
        LEAK_FOUND=1
    fi
fi

# --- Result ---
if [ "$LEAK_FOUND" -eq 1 ]; then
    echo "FAIL: token leak detected in binary (see above)" >&2
    exit 1
fi

echo "OK: no token embedded in $BINARY"
exit 0
