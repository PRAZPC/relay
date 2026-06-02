.PHONY: fmt test race build run clean install

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

# Binary names
SERVER=relay-server
CLI=relay-cli
BENCH=relay-bench

# Main packages
SERVER_PKG=./cmd/relay-server
CLI_PKG=./cmd/relay-cli
BENCH_PKG=./cmd/relay-bench

# Output directory
BINDIR=bin

## Build tools: default is all tools

all-tools: fmt lint test vet

## Build and install the Go tools

install-server:
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)

install-cli:
	$(GOBUILD) -o $(BINDIR)/$(CLI) $(CLI_PKG)

install-bench:
	$(GOBUILD) -o $(BINDIR)/$(BENCH) $(BENCH_PKG)

install: install-server install-cli install-bench

## Run the server

run:
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)
	./$(BINDIR)/$(SERVER)

## Run tests

test:
	$(GOTEST) -v ./...

race:
	$(GOTEST) -race -v ./...

## Build binaries

build:
	@mkdir -p $(BINDIR)
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)
	$(GOBUILD) -o $(BINDIR)/$(CLI) $(CLI_PKG)
	$(GOBUILD) -o $(BINDIR)/$(BENCH) $(BENCH_PKG)

## Format source code

fmt:
	$(GOCMD)fmt -w ./cmd ./internal ./pkg

## Vet source code

vet:
	$(GOCMD) vet ./...

## Run linter

lint:
	golangci-lint run ./...

## Clean up

clean:
	$(GOCLEAN)
	rm -rf $(BINDIR)

## Get dependencies

deps:
	$(GOMOD) tidy
	$(GOMOD) download

## Download dependencies

download:
	$(GOMOD) download

## Run fuzzing tests

fuzz:
	$(GOTEST) -fuzz=FuzzParseFrame -fuzztime=120s ./internal/protocol

## Run all checks

check: fmt vet test race