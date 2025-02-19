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

## Capture format

Each line contains a source, a monotonically increasing sequence, a millisecond offset from playback start, and arbitrary JSON data:

```json
{"source":"edge-pk-01","seq":1,"offset_ms":0,"data":{"rtt_ms":12.4}}
```

The replayer replaces the capture offset with a fresh `sent_at` timestamp on the wire. That separates deliberate playback timing from measured network/processing latency.

## Engineering choices

- Newline-delimited JSON keeps captures inspectable and language-neutral.
- Scanner input is capped at 1 MiB per event to bound memory use.
- Only the latest latency measurements are retained; counters remain cumulative.
- TCP provides ordered delivery per connection, while sequence tracking still detects source-side gaps, reconnect duplication, and intentional loss injection.

For production use, add TLS/mTLS and export the snapshot as Prometheus metrics. The core replay semantics and sequence analysis remain the same.
