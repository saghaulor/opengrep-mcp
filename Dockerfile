FROM alpine:3.19

# Install Docker CLI (needed for orchestration) and CA certificates
RUN apk add --no-cache \
    docker-cli \
    ca-certificates

# Copy static binary from build
COPY bin/opengrep-mcp /usr/local/bin/opengrep-mcp

# Expose MCP server port
EXPOSE 8000

# Run server
CMD ["opengrep-mcp"]
