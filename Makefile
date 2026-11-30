GO ?= go

.PHONY: all fmt vet test build oracle oracle-check clean

all: fmt vet test build

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

build:
	$(GO) build -o bin/envdrift ./cmd/envdrift

oracle:
	python oracle/run_all.py --setup --write

oracle-check:
	python oracle/run_all.py --check

clean:
	rm -rf bin
