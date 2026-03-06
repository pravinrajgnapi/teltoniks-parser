// Package output handles JSON rendering of parse results.
// All output is newline-delimited JSON (NDJSON) — one JSON object per line.
// This format is stream-friendly: consumers can begin processing the first
// result before the last one arrives, and tools like jq, grep, and log
// aggregators handle it natively.
package output

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/teltonika-parser/internal/models"
)

// Writer serialises ParseResults as newline-delimited JSON to stdout.
// It is safe for concurrent use from multiple goroutines (e.g. one per
// device connection in TCP server mode).
type Writer struct {
	enc *json.Encoder
	mu  sync.Mutex
}

// NewWriter returns a Writer that writes NDJSON to stdout.
func NewWriter() *Writer {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false) // keeps coordinates readable: +25.2816° not \u002b25.2816
	return &Writer{enc: enc}
}

// Write serialises r as a single JSON line.  Safe to call from multiple goroutines.
func (w *Writer) Write(r models.ParseResult) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.enc.Encode(r); err != nil {
		log.Printf("[output] encode error: %v", err)
	}
}

// Header prints the startup banner to stderr so it does not pollute the JSON
// stdout stream that downstream tools may be consuming.
func Header(mode string, workers int) {
	fmt.Fprintf(os.Stderr, "Teltonika Codec 8/8E Parser\n")
	fmt.Fprintf(os.Stderr, "%s\n", strings.Repeat("─", 40))
	fmt.Fprintf(os.Stderr, "Mode    : %s\n", mode)
	if workers > 0 {
		fmt.Fprintf(os.Stderr, "Workers : %d\n", workers)
	}
	fmt.Fprintf(os.Stderr, "\n")
}
