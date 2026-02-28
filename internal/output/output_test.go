package output

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/teltonika-parser/internal/models"
)

func makeResult(id int, valid bool, err error) models.ParseResult {
	if err != nil {
		return models.ParseResult{ID: id, Error: err}
	}
	crcErr := ""
	if !valid {
		crcErr = "CRC mismatch: calculated=0x1234 packet=0x5678"
	}
	return models.ParseResult{
		ID: id,
		Packet: &models.ParsedPacket{
			CodecID:     0x08,
			CodecName:   "Codec 8",
			RecordCount: 1,
			CRCValid:    valid,
			ParseError:  crcErr,
			Records: []models.AVLRecord{
				{
					Timestamp: time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC),
					Priority:  0,
					GPS: models.GPSElement{
						Longitude:  25.2816130,
						Latitude:   54.6871947,
						Altitude:   100,
						Angle:      90,
						Satellites: 8,
						Speed:      60,
					},
					IO: models.IOElement{
						EventIOID:   239,
						EventIOName: "Ignition",
						TotalCount:  2,
						Properties: []models.IOProperty{
							{ID: 239, Name: "Ignition", Value: uint8(1)},
							{ID: 240, Name: "Movement", Value: uint8(1)},
						},
					},
				},
			},
		},
	}
}

func render(r models.ParseResult) string {
	var sb strings.Builder
	p := NewPrinterTo(&sb)
	p.Print(r)
	p.Flush()
	return sb.String()
}

func TestPrintError(t *testing.T) {
	r := makeResult(1, true, errors.New("bad packet"))
	out := render(r)
	if !strings.Contains(out, "Parse Error") {
		t.Errorf("expected 'Parse Error' in output, got:\n%s", out)
	}
	if !strings.Contains(out, "bad packet") {
		t.Errorf("expected error message in output, got:\n%s", out)
	}
}

func TestPrintJobID(t *testing.T) {
	out := render(makeResult(42, true, nil))
	if !strings.Contains(out, "Job #42") {
		t.Errorf("expected 'Job #42', got:\n%s", out)
	}
}

func TestPrintCRCValid(t *testing.T) {
	out := render(makeResult(1, true, nil))
	if !strings.Contains(out, "✓ Valid") {
		t.Errorf("expected CRC valid indicator, got:\n%s", out)
	}
}

func TestPrintCRCInvalid(t *testing.T) {
	out := render(makeResult(1, false, nil))
	if !strings.Contains(out, "✗ Invalid") {
		t.Errorf("expected CRC invalid indicator, got:\n%s", out)
	}
}

func TestPrintCodecName(t *testing.T) {
	out := render(makeResult(1, true, nil))
	if !strings.Contains(out, "Codec 8") {
		t.Errorf("expected codec name, got:\n%s", out)
	}
}

func TestPrintTimestamp(t *testing.T) {
	out := render(makeResult(1, true, nil))
	if !strings.Contains(out, "2024-01-15") {
		t.Errorf("expected timestamp, got:\n%s", out)
	}
}

func TestPrintGPSCoords(t *testing.T) {
	out := render(makeResult(1, true, nil))
	if !strings.Contains(out, "25.2816130") {
		t.Errorf("expected longitude, got:\n%s", out)
	}
	if !strings.Contains(out, "54.6871947") {
		t.Errorf("expected latitude, got:\n%s", out)
	}
}

func TestPrintIOPropertyNames(t *testing.T) {
	out := render(makeResult(1, true, nil))
	if !strings.Contains(out, "Ignition") {
		t.Errorf("expected IO property name, got:\n%s", out)
	}
	if !strings.Contains(out, "Movement") {
		t.Errorf("expected IO property name, got:\n%s", out)
	}
}

func TestPrintPriorityLabels(t *testing.T) {
	for _, tc := range []struct{ p uint8; label string }{{0, "Low"}, {1, "High"}, {2, "Panic"}} {
		r := makeResult(1, true, nil)
		r.Packet.Records[0].Priority = tc.p
		out := render(r)
		if !strings.Contains(out, tc.label) {
			t.Errorf("priority=%d: expected label %q in output", tc.p, tc.label)
		}
	}
}

func TestPrintPriorityClamp(t *testing.T) {
	// Priority > 2 must clamp to "Panic" and not panic
	r := makeResult(1, true, nil)
	r.Packet.Records[0].Priority = 255
	out := render(r)
	if !strings.Contains(out, "Panic") {
		t.Errorf("clamped priority 255 should show 'Panic', got:\n%s", out)
	}
}

func TestClamp(t *testing.T) {
	if clamp(-1, 0, 2) != 0 {
		t.Error("clamp(-1,0,2) should be 0")
	}
	if clamp(3, 0, 2) != 2 {
		t.Error("clamp(3,0,2) should be 2")
	}
	if clamp(1, 0, 2) != 1 {
		t.Error("clamp(1,0,2) should be 1")
	}
}
