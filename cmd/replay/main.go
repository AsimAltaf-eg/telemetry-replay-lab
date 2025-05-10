"""
Enhanced main module.
"""
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"net"
	"os"
	"time"

	"github.com/AsimAltaf-eg/telemetry-replay-lab/internal/telemetry"
)

type record struct {
	Source   string          `json:"source"`
	Seq      uint64          `json:"seq"`
	OffsetMS int64           `json:"offset_ms"`
	Data     json.RawMessage `json:"data"`
}

func main() {
	addr := flag.String("addr", "127.0.0.1:9000", "receiver address")
	path := flag.String("file", "sample/telemetry.jsonl", "capture file")
	speed := flag.Float64("speed", 1, "playback speed multiplier")
	jitter := flag.Int("jitter-ms", 0, "maximum random delay per record")
	drop := flag.Float64("drop", 0, "simulated drop probability from 0 to 1")
	flag.Parse()
	if *speed <= 0 || *drop < 0 || *drop > 1 {
		fmt.Fprintln(os.Stderr, "speed must be positive and drop must be between 0 and 1")
		os.Exit(2)
	}
	records, err := load(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	conn, err := net.DialTimeout("tcp", *addr, 3*time.Second)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer conn.Close()
	start := time.Now()
	enc := json.NewEncoder(conn)
	for _, item := range records {
		target := time.Duration(float64(item.OffsetMS) * float64(time.Millisecond) / *speed)
		if wait := target - time.Since(start); wait > 0 {
			time.Sleep(wait)
		}
		if *jitter > 0 {
			time.Sleep(time.Duration(rand.IntN(*jitter+1)) * time.Millisecond)
		}
		if rand.Float64() < *drop {
			continue
		}
		event := telemetry.Event{Source: item.Source, Seq: item.Seq, SentAt: time.Now().UTC(), Data: item.Data}
		if err := enc.Encode(event); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	fmt.Printf("replayed %d records to %s\n", len(records), *addr)
}

func load(path string) ([]record, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var out []record
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		var item record
		if err := json.Unmarshal(scanner.Bytes(), &item); err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		if item.Source == "" || item.Seq == 0 {
			return nil, fmt.Errorf("line %d: source and positive seq are required", line)
		}
		out = append(out, item)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("capture is empty")
	}
	return out, nil
}
