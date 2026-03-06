package packet

import (
	"encoding/binary"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/teltonika-parser/internal/crc"
)

// Stable packet fixtures used across parse tests.
const (
	hex8 = "000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF"
)

var hex8E = buildCodec8EPacketHex()

func buildCodec8EPacketHex() string {
	dataField := make([]byte, 0, 64)
	put16 := func(v uint16) { dataField = binary.BigEndian.AppendUint16(dataField, v) }
	put32 := func(v uint32) { dataField = binary.BigEndian.AppendUint32(dataField, v) }
	put64 := func(v uint64) { dataField = binary.BigEndian.AppendUint64(dataField, v) }

	dataField = append(dataField, CodecID8E, 0x01) // codec + NumData1
	put64(0x0000016B412CEE00)                      // timestamp ms
	dataField = append(dataField, 0x01)            // priority

	// GPS block: lon, lat, alt, angle, sats, speed
	put32(0)
	put32(0)
	put16(0)
	put16(0)
	dataField = append(dataField, 5) // satellites
	put16(16)                        // speed

	// IO block (Codec 8E): one NX property id=11 value=deadbeef
	put16(0x00EF) // event IO id
	put16(1)      // total
	put16(0)      // N1
	put16(0)      // N2
	put16(0)      // N4
	put16(0)      // N8
	put16(1)      // NX
	put16(11)     // NX id
	put16(4)      // NX length
	dataField = append(dataField, 0xDE, 0xAD, 0xBE, 0xEF)

	dataField = append(dataField, 0x01) // NumData2

	packet := make([]byte, 0, len(dataField)+12)
	packet = append(packet, 0, 0, 0, 0) // preamble
	packet = binary.BigEndian.AppendUint32(packet, uint32(len(dataField)))
	packet = append(packet, dataField...)
	packet = binary.BigEndian.AppendUint32(packet, uint32(crc.CRC16IBM(dataField)))
	return hex.EncodeToString(packet)
}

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
	pkt, err := Parse(hex8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !pkt.CRCValid {
		t.Errorf("CRC should be valid; error: %s", pkt.ParseError)
	}
}

func TestParseCodec8GPS(t *testing.T) {
	pkt, err := Parse(hex8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	g := pkt.Records[0].GPS
	// The official example has all-zero GPS coordinates
	if g.Longitude != 0 || g.Latitude != 0 {
		t.Errorf("expected zero GPS coords, got lon=%.7f lat=%.7f", g.Longitude, g.Latitude)
	}
}

func TestParseCodec8Timestamp(t *testing.T) {
	pkt, err := Parse(hex8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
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
	pkt, err := Parse(hex8)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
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
	pkt, err := Parse(hex8E)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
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

func TestParseDataFieldLengthMismatch(t *testing.T) {
	// Append one extra byte to an otherwise valid packet.
	if _, err := Parse(hex8 + "00"); err == nil {
		t.Error("expected error for length/header mismatch")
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
