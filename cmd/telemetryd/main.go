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

