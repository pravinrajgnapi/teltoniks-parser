package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/teltonika-parser/internal/models"
)

// writerTo creates a Writer that writes to buf instead of stdout.
func writerTo(buf *bytes.Buffer) *Writer {
	enc := json.NewEncoder(buf)
	enc.SetEscapeHTML(false)
	return &Writer{enc: enc}
}

func makePacket(codecName string, crcValid bool) *models.ParsedPacket {
	return &models.ParsedPacket{
		CodecID:     0x08,
		CodecName:   codecName,
		RecordCount: 1,
		CRCValid:    crcValid,
		Records: []models.AVLRecord{
			{
				Timestamp: time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
				Priority:  0,
				GPS: models.GPSElement{
					Longitude: 25.2816130,
					Latitude:  54.6871947,
					Speed:     55,
				},
				IO: models.IOElement{
					EventIOID:   239,
					EventIOName: "Ignition",
					Properties: []models.IOProperty{
						{ID: 239, Name: "Ignition", Value: uint8(1)},
					},
				},
			},
		},
	}
}

// ── Write ─────────────────────────────────────────────────────────────────────

func TestWriteProducesValidJSON(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	w.Write(models.ParseResult{ID: 1, Packet: makePacket("Codec 8", true)})

	var out map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v\nraw: %s", err, buf.String())
	}
}

func TestWriteEndsWithNewline(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	w.Write(models.ParseResult{ID: 1, Packet: makePacket("Codec 8", true)})
	if !strings.HasSuffix(buf.String(), "\n") {
		t.Error("NDJSON line must end with newline")
	}
}

func TestWriteContainsIMEI(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	w.Write(models.ParseResult{ID: 1, IMEI: "353976010139865", Packet: makePacket("Codec 8", true)})
	if !strings.Contains(buf.String(), "353976010139865") {
		t.Errorf("IMEI missing from output: %s", buf.String())
	}
}

func TestWriteOmitsEmptyIMEI(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	w.Write(models.ParseResult{ID: 1, Packet: makePacket("Codec 8", true)})
	// omitempty means "imei" key must not appear when empty
	if strings.Contains(buf.String(), `"imei"`) {
		t.Errorf("empty IMEI should be omitted, got: %s", buf.String())
	}
}

func TestWriteContainsError(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	w.Write(models.ParseResult{ID: 1, Error: "bad packet"})
	if !strings.Contains(buf.String(), "bad packet") {
		t.Errorf("error message missing: %s", buf.String())
	}
}

func TestWriteMultipleResultsOnePerLine(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	for i := 0; i < 5; i++ {
		w.Write(models.ParseResult{ID: i, Packet: makePacket("Codec 8", true)})
	}
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 5 {
		t.Errorf("expected 5 lines, got %d", len(lines))
	}
	for i, line := range lines {
		var out map[string]interface{}
		if err := json.Unmarshal([]byte(line), &out); err != nil {
			t.Errorf("line %d is not valid JSON: %v", i, err)
		}
	}
}

func TestWriteConcurrentSafe(t *testing.T) {
	var buf bytes.Buffer
	w := writerTo(&buf)
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			w.Write(models.ParseResult{ID: id, Packet: makePacket("Codec 8", true)})
		}(i)
	}
	wg.Wait()

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	if len(lines) != 50 {
		t.Errorf("expected 50 lines, got %d (concurrent writes may have interleaved)", len(lines))
	}
}
