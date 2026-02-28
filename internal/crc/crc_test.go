package crc

import "testing"

func TestCRC16IBMKnownVector(t *testing.T) {
	// Standard check value for CRC-16/IBM: "123456789" → 0xBB3D
	if got := CRC16IBM([]byte("123456789")); got != 0xBB3D {
		t.Errorf("got 0x%04X, want 0xBB3D", got)
	}
}

func TestCRC16IBMEmpty(t *testing.T) {
	// Empty input must yield the initial value: 0x0000
	if got := CRC16IBM(nil); got != 0x0000 {
		t.Errorf("got 0x%04X, want 0x0000", got)
	}
	if got := CRC16IBM([]byte{}); got != 0x0000 {
		t.Errorf("empty slice: got 0x%04X, want 0x0000", got)
	}
}

func TestCRC16IBMSingleByte(t *testing.T) {
	// CRC-16/IBM of {0x01} = 0xC0C1 (matches reference implementation)
	if got := CRC16IBM([]byte{0x01}); got != 0xC0C1 {
		t.Errorf("got 0x%04X, want 0xC0C1", got)
	}
}

func TestCRC16IBMAllZeros(t *testing.T) {
	// All-zero input must not return 0x0000 (confirms polynomial is applied)
	got := CRC16IBM(make([]byte, 4))
	if got == 0x0000 {
		t.Errorf("all-zeros CRC unexpectedly returned 0x0000")
	}
}

func TestCRC16IBMIdempotent(t *testing.T) {
	data := []byte("teltonika")
	first := CRC16IBM(data)
	second := CRC16IBM(data)
	if first != second {
		t.Errorf("non-deterministic: first=0x%04X second=0x%04X", first, second)
	}
}

func TestCRC16IBMTableInitialised(t *testing.T) {
	// Table[1] must equal the reflected polynomial 0xC0C1, proving init ran.
	if table[1] != 0xC0C1 {
		t.Errorf("table[1] = 0x%04X, want 0xC0C1 — init may not have run", table[1])
	}
}

func BenchmarkCRC16IBM(b *testing.B) {
	data := make([]byte, 1024)
	b.SetBytes(int64(len(data)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = CRC16IBM(data)
	}
}
