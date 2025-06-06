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

type Tracker struct {
	mu      sync.RWMutex
	sources map[string]*sourceState
	limit   int
}

func NewTracker(latencyWindow int) *Tracker {
	if latencyWindow < 1 {
		latencyWindow = 1024
	}
	return &Tracker{sources: make(map[string]*sourceState), limit: latencyWindow}
}

func (t *Tracker) Observe(event Event, receivedAt time.Time) {
	t.mu.Lock()
	defer t.mu.Unlock()
	state := t.sources[event.Source]
	if state == nil {
		state = &sourceState{seen: make(map[uint64]struct{})}
		t.sources[event.Source] = state
	}
	state.stats.Received++
	if _, exists := state.seen[event.Seq]; exists {
		state.stats.Duplicate++
	} else {
		if state.stats.LastSeq != 0 && event.Seq > state.stats.LastSeq+1 {
			state.stats.Gaps += event.Seq - state.stats.LastSeq - 1
		}
		state.seen[event.Seq] = struct{}{}
		if event.Seq > state.stats.LastSeq {
			state.stats.LastSeq = event.Seq
		}
	}
	latency := float64(receivedAt.Sub(event.SentAt).Microseconds()) / 1000
	if latency < 0 {
		latency = 0
	}
	if len(state.latencies) == t.limit {
		copy(state.latencies, state.latencies[1:])
		state.latencies[len(state.latencies)-1] = latency
	} else {
		state.latencies = append(state.latencies, latency)
	}
}

