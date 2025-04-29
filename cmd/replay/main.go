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

