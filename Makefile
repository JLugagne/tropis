GO ?= go
BIN ?= bin/tropis
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS ?= -X github.com/JLugagne/tropis/cmd/tropis.Version=$(VERSION)

.PHONY: build test test-short vet lint arch-lint fmt

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o $(BIN) .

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
