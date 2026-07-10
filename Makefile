.PHONY: build test lint install clean

BIN_EXT := $(if $(filter windows,$(shell go env GOOS)),.exe,)

build:
	go build -o bin/wellsky-pp-cli$(BIN_EXT) ./cmd/wellsky-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/wellsky-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/wellsky-pp-mcp$(BIN_EXT) ./cmd/wellsky-pp-mcp

install-mcp:
	go install ./cmd/wellsky-pp-mcp

build-all: build build-mcp
