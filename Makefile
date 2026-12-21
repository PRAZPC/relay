.PHONY: fmt test race build run clean install

GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod

SERVER=relay-server
CLI=relay-cli
BENCH=relay-bench
MIGRATE=relay-migrate

SERVER_PKG=./cmd/relay-server
CLI_PKG=./cmd/relay-cli
BENCH_PKG=./cmd/relay-bench
MIGRATE_PKG=./cmd/relay-migrate

BINDIR=bin

all-tools: fmt lint test vet

install-server:
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)

install-cli:
	$(GOBUILD) -o $(BINDIR)/$(CLI) $(CLI_PKG)

install-bench:
	$(GOBUILD) -o $(BINDIR)/$(BENCH) $(BENCH_PKG)

install-migrate:
	$(GOBUILD) -o $(BINDIR)/$(MIGRATE) $(MIGRATE_PKG)

install: install-server install-cli install-bench install-migrate

run:
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)
	./$(BINDIR)/$(SERVER)

test:
	$(GOTEST) -v ./...

race:
	$(GOTEST) -race -v ./...

build:
	@mkdir -p $(BINDIR)
	$(GOBUILD) -o $(BINDIR)/$(SERVER) $(SERVER_PKG)
	$(GOBUILD) -o $(BINDIR)/$(CLI) $(CLI_PKG)
	$(GOBUILD) -o $(BINDIR)/$(BENCH) $(BENCH_PKG)
	$(GOBUILD) -o $(BINDIR)/$(MIGRATE) $(MIGRATE_PKG)

fmt:
	$(GOCMD)fmt -w ./cmd ./internal ./pkg

vet:
	$(GOCMD) vet ./...

lint:
	golangci-lint run ./...

clean:
	$(GOCLEAN)
	rm -rf $(BINDIR)

deps:
	$(GOMOD) tidy
	$(GOMOD) download

download:
	$(GOMOD) download

fuzz:
	$(GOTEST) -fuzz=FuzzParseFrame -fuzztime=120s ./internal/protocol

check: fmt vet test race
