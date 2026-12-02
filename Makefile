.PHONY: install web check test build dev dev-web clean

GO ?= go
BUN ?= bun
VERSION ?= 0.1.0

install:
	cd web && $(BUN) install --frozen-lockfile
	$(GO) mod download

web:
	cd web && $(BUN) --bun run build

check:
	cd web && $(BUN) --bun run check
	$(GO) vet ./...

test:
	$(GO) test -race ./...

build: web
	mkdir -p bin
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags="-s -w -X main.version=$(VERSION)" -o bin/porch ./cmd/porch

dev: web
	$(GO) run ./cmd/porch -config config.yaml

dev-web:
	cd web && $(BUN) --bun run dev

clean:
	rm -rf bin web/dist
