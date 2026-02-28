// Package output handles human-readable and JSON rendering of parse results.
package output

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/teltonika-parser/internal/models"
)

const divider = "════════════════════════════════════════════════════════════════════════"

var priorityLabels = [3]string{"Low", "High", "Panic"}

// Printer writes parse results to w using a 256 KB buffer for high-throughput output.
type Printer struct {
	w *bufio.Writer
}

// NewPrinter returns a Printer backed by os.Stdout with a 256 KB buffer.
func NewPrinter() *Printer {
	return &Printer{w: bufio.NewWriterSize(os.Stdout, 256*1024)}
}

// NewPrinterTo returns a Printer writing to any io.Writer (useful for testing).
func NewPrinterTo(dst io.Writer) *Printer {
	return &Printer{w: bufio.NewWriterSize(dst, 4096)}
}

// Print renders a single ParseResult in human-readable form.
func (p *Printer) Print(r models.ParseResult) {
	fmt.Fprintf(p.w, "\n%s\n", divider)

	if r.Error != nil {
		fmt.Fprintf(p.w, "  ✗ Job #%d — Parse Error: %v\n", r.ID, r.Error)
		return
	}

	pkt := r.Packet
	crcStatus := "✓ Valid"
	if !pkt.CRCValid {
		crcStatus = "✗ Invalid — " + pkt.ParseError
	}
	fmt.Fprintf(p.w, "  Job #%d │ %s │ Records: %d │ CRC: %s\n",
		r.ID, pkt.CodecName, pkt.RecordCount, crcStatus)

	for i, rec := range pkt.Records {
		label := priorityLabels[clamp(int(rec.Priority), 0, 2)]
		fmt.Fprintf(p.w, "\n  ┌─ Record %d/%d ───────────────────────────────────────\n", i+1, len(pkt.Records))
		fmt.Fprintf(p.w, "  │  Timestamp  : %s\n", rec.Timestamp.Format("2006-01-02 15:04:05.000 UTC"))
		fmt.Fprintf(p.w, "  │  Priority   : %d (%s)\n", rec.Priority, label)
		fmt.Fprintf(p.w, "  │\n")
		fmt.Fprintf(p.w, "  │  GPS\n")
		fmt.Fprintf(p.w, "  │    Longitude  : %+.7f°\n", rec.GPS.Longitude)
		fmt.Fprintf(p.w, "  │    Latitude   : %+.7f°\n", rec.GPS.Latitude)
		fmt.Fprintf(p.w, "  │    Altitude   : %d m\n", rec.GPS.Altitude)
		fmt.Fprintf(p.w, "  │    Angle      : %d°\n", rec.GPS.Angle)
		fmt.Fprintf(p.w, "  │    Satellites : %d\n", rec.GPS.Satellites)
		fmt.Fprintf(p.w, "  │    Speed      : %d km/h\n", rec.GPS.Speed)
		fmt.Fprintf(p.w, "  │\n")
		fmt.Fprintf(p.w, "  │  I/O  (event: %s [ID:%d], total: %d params)\n",
			rec.IO.EventIOName, rec.IO.EventIOID, rec.IO.TotalCount)
		for _, prop := range rec.IO.Properties {
			fmt.Fprintf(p.w, "  │    %-45s : %v\n", prop.Name, prop.Value)
		}
		fmt.Fprintf(p.w, "  └────────────────────────────────────────────────────\n")
	}
}

// Flush flushes the internal buffer to the underlying writer.
func (p *Printer) Flush() { _ = p.w.Flush() }

// PrintJSON marshals all results to stdout as a pretty-printed JSON array.
func PrintJSON(results []models.ParseResult) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(results)
}

// Header prints the startup banner.
func Header(workers int) {
	fmt.Printf("Teltonika Codec 8/8E Parser\n")
	fmt.Printf("%s\n", strings.Repeat("─", 40))
	fmt.Printf("Workers : %d\n\n", workers)
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
