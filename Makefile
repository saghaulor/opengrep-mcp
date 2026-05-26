.PHONY: build test test-short install clean verify-static verify-token deps all

BINARY_NAME=opengrep-mcp
BINARY_PATH=bin/$(BINARY_NAME)
INSTALL_PATH=$(HOME)/code/security_reviewer/.claude/hooks/bin/$(BINARY_NAME)

build:
	@mkdir -p bin
	CGO_ENABLED=0 go build -o $(BINARY_PATH) ./cmd/$(BINARY_NAME)
	@echo "✓ Built static binary: $(BINARY_PATH)"

test:
	go test ./... -v

test-short:
	go test ./... -short -v

install: build
	@mkdir -p $(dir $(INSTALL_PATH))
	cp $(BINARY_PATH) $(INSTALL_PATH)
	@echo "✓ Installed to $(INSTALL_PATH)"

clean:
	rm -rf bin/
	@echo "✓ Cleaned build artifacts"

verify-static: build
	@if file $(BINARY_PATH) | grep -q "statically linked"; then \
		echo "✓ Binary is statically linked"; \
	else \
		echo "✗ Binary is NOT statically linked"; file $(BINARY_PATH); exit 1; \
	fi

verify-token: build
	bash scripts/verify-no-token.sh

deps:
	@echo "Dependencies:"
	@go list -deps ./cmd/$(BINARY_NAME) | grep "github.com"

all: test build verify-static
