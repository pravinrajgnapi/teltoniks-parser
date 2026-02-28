package reader

import (
	"strings"
	"testing"
)

// ── ReadByte ─────────────────────────────────────────────────────────────────

func TestReadByte(t *testing.T) {
	r := Acquire([]byte{0xAB, 0xCD})
	defer r.Release()

	b, err := r.ReadByte()
	if err != nil || b != 0xAB {
		t.Fatalf("got (%x, %v), want (0xAB, nil)", b, err)
	}
	b, err = r.ReadByte()
	if err != nil || b != 0xCD {
		t.Fatalf("got (%x, %v), want (0xCD, nil)", b, err)
	}
}

func TestReadByteEOF(t *testing.T) {
	r := Acquire([]byte{})
	defer r.Release()
	if _, err := r.ReadByte(); err == nil {
		t.Error("expected EOF error, got nil")
	}
}

func TestReadByteExhausted(t *testing.T) {
	r := Acquire([]byte{0x01})
	defer r.Release()
	_, _ = r.ReadByte()
	if _, err := r.ReadByte(); err == nil {
		t.Error("expected EOF after exhausting data")
	}
}

// ── ReadUint16 ────────────────────────────────────────────────────────────────

func TestReadUint16(t *testing.T) {
	r := Acquire([]byte{0x01, 0x02})
	defer r.Release()
	v, err := r.ReadUint16()
	if err != nil || v != 0x0102 {
		t.Fatalf("got (%x, %v), want (0x0102, nil)", v, err)
	}
}

func TestReadUint16EOFOneByte(t *testing.T) {
	r := Acquire([]byte{0x01})
	defer r.Release()
	if _, err := r.ReadUint16(); err == nil {
		t.Error("expected EOF with only 1 byte available")
	}
}

func TestReadUint16EOFEmpty(t *testing.T) {
	r := Acquire(nil)
	defer r.Release()
	if _, err := r.ReadUint16(); err == nil {
		t.Error("expected EOF on nil data")
	}
}

// ── ReadUint32 ────────────────────────────────────────────────────────────────

func TestReadUint32(t *testing.T) {
	r := Acquire([]byte{0xDE, 0xAD, 0xBE, 0xEF})
	defer r.Release()
	v, err := r.ReadUint32()
	if err != nil || v != 0xDEADBEEF {
		t.Fatalf("got (%x, %v), want (0xDEADBEEF, nil)", v, err)
	}
}

func TestReadUint32EOF(t *testing.T) {
	r := Acquire([]byte{0x00, 0x00, 0x00}) // 3 bytes, need 4
	defer r.Release()
	if _, err := r.ReadUint32(); err == nil {
		t.Error("expected EOF with 3 bytes")
	}
}

// ── ReadInt32 ─────────────────────────────────────────────────────────────────

func TestReadInt32Negative(t *testing.T) {
	// -1 in big-endian two's complement = 0xFFFFFFFF
	r := Acquire([]byte{0xFF, 0xFF, 0xFF, 0xFF})
	defer r.Release()
	v, err := r.ReadInt32()
	if err != nil || v != -1 {
		t.Fatalf("got (%d, %v), want (-1, nil)", v, err)
	}
}

func TestReadInt32Positive(t *testing.T) {
	r := Acquire([]byte{0x00, 0x98, 0x96, 0x80}) // 10_000_000
	defer r.Release()
	v, err := r.ReadInt32()
	if err != nil || v != 10_000_000 {
		t.Fatalf("got (%d, %v), want (10000000, nil)", v, err)
	}
}

// ── ReadUint64 ────────────────────────────────────────────────────────────────

func TestReadUint64(t *testing.T) {
	r := Acquire([]byte{0x00, 0x00, 0x01, 0x6B, 0x40, 0xD8, 0xEA, 0x30})
	defer r.Release()
	v, err := r.ReadUint64()
	if err != nil || v != 0x00000016B40D8EA30 {
		t.Fatalf("got (%x, %v)", v, err)
	}
}

func TestReadUint64EOF(t *testing.T) {
	r := Acquire(make([]byte, 7)) // need 8
	defer r.Release()
	if _, err := r.ReadUint64(); err == nil {
		t.Error("expected EOF with 7 bytes")
	}
}

// ── ReadSlice ────────────────────────────────────────────────────────────────

func TestReadSliceExact(t *testing.T) {
	data := []byte{0x01, 0x02, 0x03, 0x04, 0x05}
	r := Acquire(data)
	defer r.Release()

	s, err := r.ReadSlice(3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(s) != 3 || s[0] != 0x01 || s[2] != 0x03 {
		t.Errorf("got %v, want [1 2 3]", s)
	}
	if r.Remaining() != 2 {
		t.Errorf("remaining = %d, want 2", r.Remaining())
	}
}

func TestReadSliceZeroLength(t *testing.T) {
	r := Acquire([]byte{0xFF})
	defer r.Release()
	s, err := r.ReadSlice(0)
	if err != nil || len(s) != 0 {
		t.Fatalf("zero-length slice: got (%v, %v)", s, err)
	}
}

func TestReadSliceEOF(t *testing.T) {
	r := Acquire([]byte{0x01, 0x02})
	defer r.Release()
	if _, err := r.ReadSlice(3); err == nil {
		t.Error("expected EOF requesting 3 bytes from 2-byte buffer")
	}
}

// ── Remaining ────────────────────────────────────────────────────────────────

func TestRemaining(t *testing.T) {
	r := Acquire([]byte{1, 2, 3})
	defer r.Release()
	if r.Remaining() != 3 {
		t.Errorf("initial remaining = %d, want 3", r.Remaining())
	}
	_, _ = r.ReadByte()
	if r.Remaining() != 2 {
		t.Errorf("after 1 read remaining = %d, want 2", r.Remaining())
	}
}

// ── Pool reuse ────────────────────────────────────────────────────────────────

func TestPoolReuse(t *testing.T) {
	r := Acquire([]byte{0xAA, 0xBB})
	_, _ = r.ReadByte()
	r.Release()

	// Re-acquire; offset must be reset to 0
	r2 := Acquire([]byte{0x11})
	defer r2.Release()
	if r2.Offset != 0 {
		t.Errorf("offset after reuse = %d, want 0", r2.Offset)
	}
	b, _ := r2.ReadByte()
	if b != 0x11 {
		t.Errorf("got 0x%02X, want 0x11", b)
	}
}

// ── Error message content ─────────────────────────────────────────────────────

func TestErrorMessageContainsOffset(t *testing.T) {
	r := Acquire([]byte{0x01})
	defer r.Release()
	_, _ = r.ReadByte() // advance to offset 1
	_, err := r.ReadByte()
	if err == nil || !strings.Contains(err.Error(), "1") {
		t.Errorf("error %v should mention offset 1", err)
	}
}
