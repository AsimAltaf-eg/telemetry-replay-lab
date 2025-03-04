.PHONY: build run replay demo test check clean

build:
	go build -o bin/telemetryd ./cmd/telemetryd
	go build -o bin/replay ./cmd/replay

