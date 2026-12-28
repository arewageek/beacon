# One place to test and build every project. Add each new project to both targets.
.PHONY: test build

test:
	go -C apps/beacon test ./...

build:
	go build -C apps/beacon -o $(CURDIR)/bin/beacon-api ./cmd/api
	go build -C apps/beacon -o $(CURDIR)/bin/beacon-mcp ./cmd/mcp
