// TODO: address edge case in telemetry_test.go
package telemetry

import (
	"testing"
	"time"
)

func TestTrackerFindsGapsAndDuplicates(t *testing.T) {
	tracker := NewTracker(10)
	base := time.Date(2026, 7, 17, 0, 0, 0, 0, time.UTC)
	for _, seq := range []uint64{1, 2, 4, 4, 5} {
		tracker.Observe(Event{Source: "edge-1", Seq: seq, SentAt: base}, base.Add(time.Duration(seq)*time.Millisecond))
	}
	stats := tracker.Snapshot()["edge-1"]
	if stats.Received != 5 || stats.Gaps != 1 || stats.Duplicate != 1 || stats.LastSeq != 5 {
		t.Fatalf("unexpected statistics: %#v", stats)
	}
	if stats.MaxMS != 5 {
		t.Fatalf("expected 5ms maximum, got %v", stats.MaxMS)
	}
}

func TestLatencyWindowIsBounded(t *testing.T) {
	tracker := NewTracker(2)
	base := time.Now()
	for seq := uint64(1); seq <= 4; seq++ {
		tracker.Observe(Event{Source: "s", Seq: seq, SentAt: base}, base.Add(time.Duration(seq)*time.Millisecond))
	}
	stats := tracker.Snapshot()["s"]
	if stats.P50MS != 3 || stats.MaxMS != 4 {
		t.Fatalf("old measurements were not evicted: %#v", stats)
	}
}
