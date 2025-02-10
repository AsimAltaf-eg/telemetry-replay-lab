# Telemetry Replay Lab

A deterministic TCP telemetry receiver and capture replayer for reproducing timing-sensitive incidents. It can replay JSONL captures faster or slower than real time, inject jitter and packet loss, then report sequence gaps, duplicates, and latency percentiles per source.

This is useful when a production problem only appears under a particular event order. A small capture becomes a repeatable local experiment instead of a guess.

## Architecture

```text
JSONL capture -> replay CLI -> newline-delimited TCP -> receiver -> metrics API
                         jitter/drop injection       sequence + latency tracker
```

The receiver accepts concurrent TCP clients on port 9000. Its HTTP endpoint on port 8080 exposes a bounded-window summary; malformed or oversized lines are rejected without terminating other connections.

## Run

Requirements: Go 1.24+, `make`, and `curl`.

Terminal 1:

```sh
make check
make run
```

Terminal 2:

```sh
make demo
go run ./cmd/replay -speed 4 -jitter-ms 20 -drop 0.05
```

Inspect metrics directly:

```sh
curl -s http://127.0.0.1:8080/metrics
```

