GO ?= go
BIN ?= bin/tropis

.PHONY: build test test-short vet lint arch-lint fmt

build:
	$(GO) build -o $(BIN) .

test:
	$(GO) test -race -count=1 ./...

test-short:
	$(GO) test -short ./...

vet:
	$(GO) vet ./...

arch-lint:
	go-arch-lint check

lint: vet arch-lint
	golangci-lint run ./...

fmt:
	gofmt -l .
