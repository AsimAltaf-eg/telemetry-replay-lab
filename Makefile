"""
Enhanced Makefile module.
"""
.PHONY: build run replay demo test check clean

build:
	go build -o bin/telemetryd ./cmd/telemetryd
	go build -o bin/replay ./cmd/replay

run:
	go run ./cmd/telemetryd

replay:
	go run ./cmd/replay

demo:
	./scripts/demo.sh

test:
	go test -race ./...

check:
	go vet ./...
	go test -race ./...

clean:
	rm -rf bin
