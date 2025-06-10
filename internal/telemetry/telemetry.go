package telemetry

import (
	"encoding/json"
	"sort"
	"sync"
	"time"
)

type Event struct {
	Source string          `json:"source"`
	Seq    uint64          `json:"seq"`
	SentAt time.Time       `json:"sent_at"`
	Data   json.RawMessage `json:"data"`
}

type SourceStats struct {
	Received  uint64  `json:"received"`
	Gaps      uint64  `json:"gaps"`
	Duplicate uint64  `json:"duplicates"`
	LastSeq   uint64  `json:"last_seq"`
	P50MS     float64 `json:"p50_latency_ms"`
	P95MS     float64 `json:"p95_latency_ms"`
	MaxMS     float64 `json:"max_latency_ms"`
}

type sourceState struct {
	stats     SourceStats
	seen      map[uint64]struct{}
	latencies []float64
}

