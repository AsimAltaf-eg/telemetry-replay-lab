"""
Enhanced demo module.
"""
#!/usr/bin/env sh
set -eu

go run ./cmd/replay -speed 10 -jitter-ms 2
curl -fsS http://127.0.0.1:8080/metrics
printf '\n'
