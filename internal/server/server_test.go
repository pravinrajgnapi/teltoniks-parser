package server

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"net"
	"testing"
	"time"
)

// ── Helpers ───────────────────────────────────────────────────────────────────

// buildIMEIPacket constructs a Teltonika IMEI login packet.
func buildIMEIPacket(imei string) []byte {
	buf := new(bytes.Buffer)
	_ = binary.Write(buf, binary.BigEndian, uint16(len(imei)))
	buf.WriteString(imei)
	return buf.Bytes()
}

// decodeHex is a test helper that panics on bad hex (test data is hard-coded).
func decodeHex(s string) []byte {
	b, err := hex.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return b
}

// Official Teltonika Codec 8 example packet (binary, not hex string).
var codec8Packet = decodeHex(
	"000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF",
)

// simulateDevice writes an IMEI handshake followed by one AVL packet to conn,
// reads and returns the server's responses (ack byte + record-count ack).
func simulateDevice(t *testing.T, conn net.Conn, imei string, pkt []byte) (ackByte byte, recordCount uint32) {
	t.Helper()

	// Send IMEI login
	conn.Write(buildIMEIPacket(imei))

	// Read acceptance byte
	ackBuf := make([]byte, 1)
	if _, err := conn.Read(ackBuf); err != nil {
		t.Fatalf("reading ack byte: %v", err)
	}
	ackByte = ackBuf[0]
	if ackByte != 0x01 {
		return ackByte, 0
	}

	// Send AVL packet
	conn.Write(pkt)

	// Read 4-byte record count ACK
	if err := binary.Read(conn, binary.BigEndian, &recordCount); err != nil {
		t.Fatalf("reading record count ack: %v", err)
	}
	return ackByte, recordCount
}

// ── readPacket ────────────────────────────────────────────────────────────────

func TestReadPacketValidCodec8(t *testing.T) {
	r := bytes.NewReader(codec8Packet)
	got, err := readPacket(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !bytes.Equal(got, codec8Packet) {
		t.Error("returned bytes differ from input")
	}
}

func TestReadPacketBadPreamble(t *testing.T) {
	bad := make([]byte, len(codec8Packet))
	copy(bad, codec8Packet)
	bad[0] = 0xFF // corrupt first preamble byte
	_, err := readPacket(bytes.NewReader(bad))
	if err == nil {
		t.Error("expected error for bad preamble")
	}
}

func TestReadPacketEmptyStream(t *testing.T) {
	if _, err := readPacket(bytes.NewReader(nil)); err == nil {
		t.Error("expected error on empty stream")
	}
}

func TestReadPacketTruncatedTail(t *testing.T) {
	// Full header but only half the tail bytes
	r := bytes.NewReader(codec8Packet[:12]) // header(8) + 4 bytes of data
	if _, err := readPacket(r); err == nil {
		t.Error("expected error for truncated tail")
	}
}

func TestReadPacketSuspiciousLength(t *testing.T) {
	buf := new(bytes.Buffer)
	buf.Write([]byte{0, 0, 0, 0})                           // preamble
	_ = binary.Write(buf, binary.BigEndian, uint32(2<<20))  // 2 MiB — over cap
	if _, err := readPacket(buf); err == nil {
		t.Error("expected error for oversized data field length")
	}
}

func TestReadPacketZeroLength(t *testing.T) {
	buf := new(bytes.Buffer)
	buf.Write([]byte{0, 0, 0, 0})
	_ = binary.Write(buf, binary.BigEndian, uint32(0))
	if _, err := readPacket(buf); err == nil {
		t.Error("expected error for zero data field length")
	}
}

// ── Full server integration (net.Pipe — no real sockets) ─────────────────────

func startTestServer(t *testing.T) (*Server, net.Conn) {
	t.Helper()
	srv := New("", 16)

	clientConn, serverConn := net.Pipe()

	go func() {
		srv.handleConn(serverConn)
	}()

	t.Cleanup(func() {
		clientConn.Close()
		serverConn.Close()
	})
	return srv, clientConn
}

func TestServerHandshakeAndParse(t *testing.T) {
	srv, client := startTestServer(t)

	const testIMEI = "353976010139865"
	ackByte, recordCount := simulateDevice(t, client, testIMEI, codec8Packet)

	if ackByte != 0x01 {
		t.Errorf("ack byte = 0x%02X, want 0x01", ackByte)
	}
	if recordCount != 1 {
		t.Errorf("record count ack = %d, want 1", recordCount)
	}

	// Drain result
	select {
	case result := <-srv.Results():
		if result.IMEI != testIMEI {
			t.Errorf("IMEI = %q, want %q", result.IMEI, testIMEI)
		}
		if result.Packet == nil {
			t.Error("Packet is nil")
		}
		if result.Error != "" {
			t.Errorf("unexpected error: %s", result.Error)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for result")
	}
}

func TestServerBadIMEISendsReject(t *testing.T) {
	_, client := startTestServer(t)

	// Send a non-digit IMEI
	badPkt := buildIMEIPacket("BADIMEINUMBER!!")
	client.Write(badPkt)

	ackBuf := make([]byte, 1)
	client.Read(ackBuf)
	if ackBuf[0] != 0x00 {
		t.Errorf("expected reject byte 0x00, got 0x%02X", ackBuf[0])
	}
}

func TestServerMultiplePackets(t *testing.T) {
	srv, client := startTestServer(t)

	client.Write(buildIMEIPacket("123456789012345"))
	ackBuf := make([]byte, 1)
	client.Read(ackBuf)

	// Send 3 packets
	for i := 0; i < 3; i++ {
		client.Write(codec8Packet)
		var rc uint32
		binary.Read(client, binary.BigEndian, &rc)
	}

	// Collect results
	received := 0
	deadline := time.After(2 * time.Second)
	for received < 3 {
		select {
		case r := <-srv.Results():
			if r.IMEI != "123456789012345" {
				t.Errorf("result %d: IMEI = %q", received, r.IMEI)
			}
			received++
		case <-deadline:
			t.Fatalf("timed out after receiving %d/3 results", received)
		}
	}
}

func TestServerIMEIAppearsInEveryResult(t *testing.T) {
	srv, client := startTestServer(t)
	const imei = "999888777666555"

	client.Write(buildIMEIPacket(imei))
	ackBuf := make([]byte, 1)
	client.Read(ackBuf)

	client.Write(codec8Packet)
	var rc uint32
	binary.Read(client, binary.BigEndian, &rc)

	select {
	case r := <-srv.Results():
		if r.IMEI != imei {
			t.Errorf("IMEI not propagated: got %q, want %q", r.IMEI, imei)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out")
	}
}
