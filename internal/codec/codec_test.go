package codec

import (
	"encoding/binary"
	"strings"
	"testing"

	"github.com/teltonika-parser/internal/reader"
)

// ── Codec 8 helpers ──────────────────────────────────────────────────────────

// buildCodec8IO constructs a minimal Codec 8 IO block:
//   - eventID (1 byte)
//   - totalCount (1 byte)
//   - 4 size groups: each a 1-byte count + (id + value) pairs
func buildCodec8IO(eventID uint8, props8 [][2]uint8) []byte {
	// eventID + totalCount + N1 + N1 pairs + N2 + N4 + N8
	total := uint8(len(props8))
	buf := []byte{eventID, total, uint8(len(props8))}
	for _, p := range props8 {
		buf = append(buf, p[0], p[1]) // id, value
	}
	buf = append(buf, 0, 0, 0) // N2, N4, N8
	return buf
}

// ── Codec 8 — correctness ────────────────────────────────────────────────────

func TestCodec8ParseEventID(t *testing.T) {
	data := buildCodec8IO(239, nil) // eventID=239 (Ignition), no properties
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if io.EventIOID != 239 {
		t.Errorf("event IO id = %d, want 239", io.EventIOID)
	}
	if io.EventIOName != "Ignition" {
		t.Errorf("event IO name = %q, want Ignition", io.EventIOName)
	}
}

func TestCodec8ParseProperties(t *testing.T) {
	// 2 size-1 properties: id=239 (Ignition)=1, id=240 (Movement)=0
	props := [][2]uint8{{239, 1}, {240, 0}}
	data := buildCodec8IO(0, props)
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(io.Properties) != 2 {
		t.Fatalf("property count = %d, want 2", len(io.Properties))
	}
	if io.Properties[0].ID != 239 || io.Properties[0].Value.(uint8) != 1 {
		t.Errorf("prop[0] = {%d, %v}, want {239, 1}", io.Properties[0].ID, io.Properties[0].Value)
	}
	if io.Properties[1].ID != 240 || io.Properties[1].Value.(uint8) != 0 {
		t.Errorf("prop[1] = {%d, %v}, want {240, 0}", io.Properties[1].ID, io.Properties[1].Value)
	}
}

func TestCodec8ZeroProperties(t *testing.T) {
	data := []byte{0x00, 0x00, 0x00, 0x00, 0x00, 0x00} // eventID=0, total=0, 4 groups each count=0
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(io.Properties) != 0 {
		t.Errorf("expected 0 properties, got %d", len(io.Properties))
	}
}

func TestCodec8UnknownIDFallback(t *testing.T) {
	props := [][2]uint8{{0xFF, 0x01}} // id=255, unknown
	data := buildCodec8IO(0, props)
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(io.Properties[0].Name, "IO_ID_") {
		t.Errorf("expected fallback name, got %q", io.Properties[0].Name)
	}
}

// ── Codec 8 — truncation ──────────────────────────────────────────────────────

func TestCodec8TruncatedAtEventID(t *testing.T) {
	r := reader.Acquire([]byte{})
	defer r.Release()
	if _, err := ParseIOCodec8(r); err == nil {
		t.Error("expected error on empty input")
	}
}

func TestCodec8TruncatedAtTotal(t *testing.T) {
	r := reader.Acquire([]byte{0x01}) // only eventID
	defer r.Release()
	if _, err := ParseIOCodec8(r); err == nil {
		t.Error("expected error missing total")
	}
}

func TestCodec8TruncatedAtGroupCount(t *testing.T) {
	r := reader.Acquire([]byte{0x00, 0x01}) // eventID + total but no group counts
	defer r.Release()
	if _, err := ParseIOCodec8(r); err == nil {
		t.Error("expected error missing group count")
	}
}

func TestCodec8TruncatedValue(t *testing.T) {
	// eventID=0, total=1, size-1 count=1, id=239, then no value byte
	r := reader.Acquire([]byte{0x00, 0x01, 0x01, 239})
	defer r.Release()
	if _, err := ParseIOCodec8(r); err == nil {
		t.Error("expected error for truncated 1-byte value")
	}
}

// ── Codec 8E — correctness ───────────────────────────────────────────────────

// buildCodec8EIO builds a minimal Codec 8E IO block with one size-2 property
// and one NX variable-length property.
func buildCodec8EIO(eventID uint16, nxID uint16, nxData []byte) []byte {
	buf := make([]byte, 0, 64)
	put16 := func(v uint16) { buf = binary.BigEndian.AppendUint16(buf, v) }

	put16(eventID)             // event IO id
	put16(1)                   // total count (1 NX prop)
	put16(0)                   // N1 count (size-1 group)
	put16(0)                   // N2 count (size-2 group)
	put16(0)                   // N4 count (size-4 group)
	put16(0)                   // N8 count (size-8 group)
	put16(1)                   // NX count = 1
	put16(nxID)                // NX id
	put16(uint16(len(nxData))) // NX length
	buf = append(buf, nxData...)
	return buf
}

func TestCodec8EParsesNXGroup(t *testing.T) {
	payload := []byte{0xDE, 0xAD, 0xBE, 0xEF}
	data := buildCodec8EIO(0x00EF, 11, payload) // eventID=0xEF, nxID=11 (ICCID1)
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8E(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(io.Properties) != 1 {
		t.Fatalf("property count = %d, want 1", len(io.Properties))
	}
	prop := io.Properties[0]
	if prop.ID != 11 {
		t.Errorf("nx id = %d, want 11", prop.ID)
	}
	if prop.Value != "deadbeef" {
		t.Errorf("nx value = %q, want deadbeef", prop.Value)
	}
}

func TestCodec8EParsesNXZeroLength(t *testing.T) {
	data := buildCodec8EIO(0, 999, []byte{})
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8E(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if io.Properties[0].Value != "" {
		t.Errorf("expected empty hex string, got %q", io.Properties[0].Value)
	}
}

func TestCodec8EEventIDName(t *testing.T) {
	data := buildCodec8EIO(239, 0, []byte{}) // event ID = Ignition
	r := reader.Acquire(data)
	defer r.Release()

	io, err := ParseIOCodec8E(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if io.EventIOName != "Ignition" {
		t.Errorf("event name = %q, want Ignition", io.EventIOName)
	}
}

// ── Codec 8E — truncation ────────────────────────────────────────────────────

func TestCodec8ETruncatedAtEventID(t *testing.T) {
	r := reader.Acquire([]byte{0x00}) // only 1 byte, need 2
	defer r.Release()
	if _, err := ParseIOCodec8E(r); err == nil {
		t.Error("expected error for truncated event ID")
	}
}

func TestCodec8ETruncatedNXPayload(t *testing.T) {
	buf := make([]byte, 0, 20)
	put16 := func(v uint16) { buf = binary.BigEndian.AppendUint16(buf, v) }
	put16(0)                      // event ID
	put16(1)                      // total
	put16(0)                      // N1
	put16(0)                      // N2
	put16(0)                      // N4
	put16(0)                      // N8
	put16(1)                      // NX count = 1
	put16(9)                      // NX id
	put16(4)                      // NX length = 4
	buf = append(buf, 0xAA, 0xBB) // only 2 of the 4 promised bytes

	r := reader.Acquire(buf)
	defer r.Release()
	if _, err := ParseIOCodec8E(r); err == nil {
		t.Error("expected error for truncated NX payload")
	}
}
