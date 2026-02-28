package packet

import (
	"strings"
	"testing"
)

// Official Teltonika examples from https://wiki.teltonika-gps.com/view/Codec
const (
	hex8  = "000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF"
	hex8E = "000000000000004A8E010000016B412CEE000100000000000000000000000000000001050210010000010000000001000000000000000100010000000000000100000100010001010101010001001501004C00000000000000000000000000000001009B"
)

// ── Happy path: Codec 8 ───────────────────────────────────────────────────────

func TestParseCodec8Basic(t *testing.T) {
	pkt, err := Parse(hex8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pkt.CodecID != 0x08 {
		t.Errorf("codec id = 0x%02X, want 0x08", pkt.CodecID)
	}
	if pkt.CodecName != "Codec 8" {
		t.Errorf("codec name = %q, want Codec 8", pkt.CodecName)
	}
	if pkt.RecordCount != 1 {
		t.Errorf("record count = %d, want 1", pkt.RecordCount)
	}
	if len(pkt.Records) != 1 {
		t.Fatalf("records len = %d, want 1", len(pkt.Records))
	}
}

func TestParseCodec8CRCValid(t *testing.T) {
	pkt, _ := Parse(hex8)
	if !pkt.CRCValid {
		t.Errorf("CRC should be valid; error: %s", pkt.ParseError)
	}
}

func TestParseCodec8GPS(t *testing.T) {
	pkt, _ := Parse(hex8)
	g := pkt.Records[0].GPS
	// The official example has all-zero GPS coordinates
	if g.Longitude != 0 || g.Latitude != 0 {
		t.Errorf("expected zero GPS coords, got lon=%.7f lat=%.7f", g.Longitude, g.Latitude)
	}
}

func TestParseCodec8Timestamp(t *testing.T) {
	pkt, _ := Parse(hex8)
	ts := pkt.Records[0].Timestamp
	if ts.IsZero() {
		t.Error("timestamp should not be zero")
	}
	// Teltonika example timestamp: 0x0000016B40D8EA30 ms = approx 2019
	if ts.Year() < 2019 || ts.Year() > 2030 {
		t.Errorf("timestamp year %d looks wrong", ts.Year())
	}
}

func TestParseCodec8IOProperties(t *testing.T) {
	pkt, _ := Parse(hex8)
	if len(pkt.Records[0].IO.Properties) == 0 {
		t.Error("expected at least one IO property")
	}
}

// ── Happy path: Codec 8E ──────────────────────────────────────────────────────

func TestParseCodec8E(t *testing.T) {
	pkt, err := Parse(hex8E)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if pkt.CodecID != 0x8E {
		t.Errorf("codec id = 0x%02X, want 0x8E", pkt.CodecID)
	}
	if pkt.CodecName != "Codec 8E" {
		t.Errorf("codec name = %q", pkt.CodecName)
	}
	if pkt.RecordCount != 1 {
		t.Errorf("record count = %d, want 1", pkt.RecordCount)
	}
}

func TestParseCodec8ECRCValid(t *testing.T) {
	pkt, _ := Parse(hex8E)
	if !pkt.CRCValid {
		t.Errorf("CRC should be valid; error: %s", pkt.ParseError)
	}
}

// ── Input normalisation ───────────────────────────────────────────────────────

func TestParseUppercaseHex(t *testing.T) {
	if _, err := Parse(strings.ToUpper(hex8)); err != nil {
		t.Errorf("uppercase hex failed: %v", err)
	}
}

func TestParseLeadingTrailingWhitespace(t *testing.T) {
	if _, err := Parse("  " + hex8 + "\n"); err != nil {
		t.Errorf("whitespace-padded hex failed: %v", err)
	}
}

// ── Error paths ───────────────────────────────────────────────────────────────

func TestParseInvalidHex(t *testing.T) {
	if _, err := Parse("ZZZZZZ"); err == nil {
		t.Error("expected error for non-hex input")
	}
}

func TestParseOddLengthHex(t *testing.T) {
	if _, err := Parse("0"); err == nil {
		t.Error("expected error for odd-length hex")
	}
}

func TestParseTooShortForPreamble(t *testing.T) {
	if _, err := Parse("00000000"); err == nil {
		t.Error("expected error: packet too short for preamble + length")
	}
}

func TestParseBadPreamble(t *testing.T) {
	if _, err := Parse("DEADBEEF00000000"); err == nil {
		t.Error("expected error for bad preamble")
	}
}

func TestParseDataFieldLengthOverflow(t *testing.T) {
	// Preamble OK, data field length = 0xFFFFFFFF (far exceeds packet size)
	if _, err := Parse("00000000FFFFFFFF"); err == nil {
		t.Error("expected error for data field length overflow")
	}
}

func TestParseUnsupportedCodec(t *testing.T) {
	// Preamble(4) + length=1(4) + codec=0x07(1) = 9 bytes
	if _, err := Parse("000000000000000107"); err == nil {
		t.Error("expected error for unsupported codec 0x07")
	}
}

func TestParseCRCMismatch(t *testing.T) {
	// Flip the last 4 bytes (CRC field) of the valid Codec 8 example
	corrupted := hex8[:len(hex8)-8] + "DEADBEEF"
	pkt, err := Parse(corrupted)
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	if pkt.CRCValid {
		t.Error("CRC should be invalid for corrupted packet")
	}
	if pkt.ParseError == "" {
		t.Error("ParseError should be non-empty for CRC mismatch")
	}
}

func TestParseRecordCountMismatch(t *testing.T) {
	// Craft a minimal packet where NumData1 != NumData2.
	// The simplest way is to corrupt the footer count byte in the hex8 example.
	// hex8 structure: ...NumData1=01...NumData2=01...CRC
	// NumData2 is at byte offset 54 (0-indexed) in the decoded binary.
	// Hex index = 54*2 = 108, value "01" → change to "02"
	idx := strings.Index(hex8[108:], "01")
	if idx < 0 {
		t.Skip("could not locate NumData2 position")
	}
	pos := 108 + idx
	corrupted := hex8[:pos] + "02" + hex8[pos+2:]
	if _, err := Parse(corrupted); err == nil {
		t.Error("expected error for NumData1 != NumData2")
	}
}

// ── Benchmarks ────────────────────────────────────────────────────────────────

func BenchmarkParseCodec8(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Parse(hex8)
	}
}

func BenchmarkParseCodec8E(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = Parse(hex8E)
	}
}
