"""
Enhanced main module.
"""
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/AsimAltaf-eg/telemetry-replay-lab/internal/telemetry"
)

func main() {
	tcpAddr := flag.String("tcp", ":9000", "TCP ingestion address")
	httpAddr := flag.String("http", ":8080", "HTTP metrics address")
	flag.Parse()
	listener, err := net.Listen("tcp", *tcpAddr)
	if err != nil {
		slog.Error("listen", "error", err)
		os.Exit(1)
	}
	defer listener.Close()
	tracker := telemetry.NewTracker(2048)
	var rejected atomic.Uint64
	go accept(listener, tracker, &rejected)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, map[string]string{"status": "ok"}) })
	mux.HandleFunc("GET /metrics", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{"sources": tracker.Snapshot(), "rejected_lines": rejected.Load()})
	})
	slog.Info("telemetry receiver ready", "tcp", *tcpAddr, "http", *httpAddr)
	server := &http.Server{Addr: *httpAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		slog.Error("http server", "error", err)
		os.Exit(1)
	}
}

func accept(listener net.Listener, tracker *telemetry.Tracker, rejected *atomic.Uint64) {
	for {
		conn, err := listener.Accept()
		if err != nil {
			slog.Error("accept", "error", err)
			return
		}
		go handle(conn, tracker, rejected)
	}
}

func handle(conn net.Conn, tracker *telemetry.Tracker, rejected *atomic.Uint64) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	scanner := bufio.NewScanner(conn)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1<<20)
	for scanner.Scan() {
		var event telemetry.Event
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil || event.Source == "" || event.Seq == 0 || event.SentAt.IsZero() {
			rejected.Add(1)
			continue
		}
		tracker.Observe(event, time.Now().UTC())
	}
	if err := scanner.Err(); err != nil {
		slog.Warn("connection ended", "remote", remote, "error", err)
	}
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}
