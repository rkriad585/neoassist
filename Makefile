PROJECT    := neoassist
BIN_DIR    := bin
CMD_DIR    := ./cmd/neoassist
PUBLISHER  := rkriad585
EMAIL      := rkriad585@gmail.com

VERSION    := $(shell cat .version 2>/dev/null | tr -d '[:space:]' || echo "0.0.0")
COMMIT     := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
LDFLAGS    := -s -w
LDFLAGS    += -X 'main.Version=$(VERSION)'
LDFLAGS    += -X 'main.Commit=$(COMMIT)'
LDFLAGS    += -X 'main.PublisherName=$(PUBLISHER)'
LDFLAGS    += -X 'main.PublisherEmail=$(EMAIL)'

GO         := go
GOFLAGS    := -trimpath
GOOS       := $(shell go env GOOS)
GOARCH     := $(shell go env GOARCH)
EXT        :=
ifneq ($(filter windows,$(GOOS)),)
EXT        := .exe
endif
OUTPUT     := $(BIN_DIR)/$(PROJECT)-$(GOOS)-$(GOARCH)$(EXT)

.PHONY: all build run clean test lint format install release

all: build

build:
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -ldflags "$(LDFLAGS)" -o "$(OUTPUT)" $(CMD_DIR)
	@echo "Built: $(OUTPUT)"

run: build
	@./$(OUTPUT)

clean:
	rm -rf $(BIN_DIR)
	rm -f neoassist
	rm -f neoassist.exe
	rm -f *.test
	rm -f *.out

test:
	$(GO) test ./... -count=1

lint:
	golangci-lint run ./... 2>/dev/null || \
	go vet ./...

format:
	gofmt -w cmd internal providers

install: build
	@mkdir -p ~/.local/bin
	cp "$(OUTPUT)" ~/.local/bin/$(PROJECT)$(EXT)
	@echo "Installed: ~/.local/bin/$(PROJECT)$(EXT)"

release:
	@echo "=== Building all platforms ==="
	@./build.sh

docker:
	docker build \
		--build-arg VERSION=$(VERSION) \
		--build-arg COMMIT=$(COMMIT) \
		-t $(PROJECT):latest .

docker-run: docker
	docker run --rm -v neoassist-data:/data $(PROJECT):latest

.PHONY: help
help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  build        Build binary for host OS/arch"
	@echo "  run          Build and run"
	@echo "  clean        Remove build artifacts"
	@echo "  test         Run all tests"
	@echo "  lint         Run golangci-lint or go vet"
	@echo "  format       Format Go source"
	@echo "  install      Copy binary to ~/.local/bin"
	@echo "  release      Build all 6 platform binaries"
	@echo "  docker       Build Docker image"
	@echo "  docker-run   Build and run Docker container"
