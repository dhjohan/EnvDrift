GO ?= go

.PHONY: all fmt vet test build clean

all: fmt vet test build

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

build:
	$(GO) build -o bin/envdrift ./cmd/envdrift

clean:
	rm -rf bin
