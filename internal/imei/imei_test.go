package imei

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"
)

// buildLoginPacket constructs a Teltonika IMEI login packet.
func buildLoginPacket(imei string) []byte {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(len(imei)))
	buf.WriteString(imei)
	return buf.Bytes()
}

// ── Read ──────────────────────────────────────────────────────────────────────

func TestReadValidIMEI(t *testing.T) {
	imei := "353976010139865"
	r := bytes.NewReader(buildLoginPacket(imei))

	got, err := Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != imei {
		t.Errorf("got %q, want %q", got, imei)
	}
}

func TestReadShortIMEI(t *testing.T) {
	// Some older devices send shorter IMEIs
	imei := "123456789"
	r := bytes.NewReader(buildLoginPacket(imei))
	got, err := Read(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != imei {
		t.Errorf("got %q, want %q", got, imei)
	}
}

func TestReadZeroLength(t *testing.T) {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(0))
	if _, err := Read(buf); err == nil {
		t.Error("expected error for zero-length IMEI")
	}
}

func TestReadLengthExceedsMax(t *testing.T) {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(maxIMEILength+1))
	if _, err := Read(buf); err == nil {
		t.Error("expected error for length exceeding max")
	}
}

func TestReadTruncatedBody(t *testing.T) {
	// Length says 15 bytes but only 5 available
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(15))
	buf.WriteString("12345") // only 5 of 15 bytes
	if _, err := Read(buf); err == nil {
		t.Error("expected error for truncated IMEI body")
	}
}

func TestReadNonDigitIMEI(t *testing.T) {
	// IMEI with a letter in it
	r := bytes.NewReader(buildLoginPacket("35397601013986X"))
	if _, err := Read(r); err == nil {
		t.Error("expected error for non-digit IMEI")
	}
}

func TestReadEmptyStream(t *testing.T) {
	if _, err := Read(bytes.NewReader(nil)); err == nil {
		t.Error("expected error on empty stream")
	}
}

func TestReadOnlyOneLengthByte(t *testing.T) {
	if _, err := Read(bytes.NewReader([]byte{0x00})); err == nil {
		t.Error("expected error with only 1 byte (need 2 for length)")
	}
}

// ── ReadAndAck ────────────────────────────────────────────────────────────────

func TestReadAndAckSendsAccept(t *testing.T) {
	r := bytes.NewReader(buildLoginPacket("353976010139865"))
	w := new(bytes.Buffer)

	imei, err := ReadAndAck(r, w)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if imei != "353976010139865" {
		t.Errorf("got imei %q", imei)
	}
	if w.Len() != 1 || w.Bytes()[0] != 0x01 {
		t.Errorf("expected ack byte 0x01, got %v", w.Bytes())
	}
}

func TestReadAndAckSendsRejectOnError(t *testing.T) {
	// Bad IMEI — reject byte must be sent
	r := bytes.NewReader(buildLoginPacket("BADIMEI!!!!!!!"))
	w := new(bytes.Buffer)

	_, err := ReadAndAck(r, w)
	if err == nil {
		t.Error("expected error for invalid IMEI")
	}
	if w.Len() != 1 || w.Bytes()[0] != 0x00 {
		t.Errorf("expected reject byte 0x00, got %v", w.Bytes())
	}
}

// ── Error message content ─────────────────────────────────────────────────────

func TestReadErrorMentionsLength(t *testing.T) {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(200)) // > maxIMEILength
	_, err := Read(buf)
	if err == nil || !strings.Contains(err.Error(), "maximum") {
		t.Errorf("expected 'maximum' in error, got: %v", err)
	}
}
