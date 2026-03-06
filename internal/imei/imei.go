// Package imei handles the Teltonika device login handshake.
//
// When a Teltonika device first connects over TCP it sends a login packet
// containing its IMEI before sending any AVL data.  The server must respond
// with a single acceptance byte (0x01) before the device will send data.
//
// Login packet layout:
//
//	[2 bytes big-endian: IMEI length (usually 15)]
//	[N bytes: IMEI digits as ASCII, e.g. "353976010139865"]
//
// Server response:
//
//	0x01  — accepted  (device proceeds to send AVL packets)
//	0x00  — rejected  (device disconnects)
package imei

import (
	"encoding/binary"
	"fmt"
	"io"
	"regexp"
)

// maxIMEILength guards against malformed length fields that could cause
// excessive memory allocation before reading from the network.
const maxIMEILength = 64

// imeiPattern validates that the IMEI contains only digits.
var imeiPattern = regexp.MustCompile(`^\d+$`)

// ReadAndAck reads the IMEI login packet from r, validates the IMEI, and
// writes the acceptance byte (0x01) back to w.
//
// r and w are typically the same net.Conn — separated here so the function
// is easy to unit-test with bytes.Buffer / strings.Reader.
func ReadAndAck(r io.Reader, w io.Writer) (string, error) {
	imei, err := Read(r)
	if err != nil {
		// Send rejection byte so the device knows to disconnect cleanly.
		_, _ = w.Write([]byte{0x00})
		return "", err
	}
	if _, err := w.Write([]byte{0x01}); err != nil {
		return "", fmt.Errorf("sending IMEI ack: %w", err)
	}
	return imei, nil
}

// Read reads and validates the IMEI login packet from r.
// It does NOT send an acknowledgement — use ReadAndAck for normal operation.
func Read(r io.Reader) (string, error) {
	// Step 1: Read the 2-byte length field.
	var length uint16
	if err := binary.Read(r, binary.BigEndian, &length); err != nil {
		return "", fmt.Errorf("reading IMEI length: %w", err)
	}
	if length == 0 {
		return "", fmt.Errorf("IMEI length is 0")
	}
	if length > maxIMEILength {
		return "", fmt.Errorf("IMEI length %d exceeds maximum %d", length, maxIMEILength)
	}

	// Step 2: Read exactly length bytes.
	buf := make([]byte, length)
	if _, err := io.ReadFull(r, buf); err != nil {
		return "", fmt.Errorf("reading IMEI bytes: %w", err)
	}

	// Step 3: Validate — IMEI must be all digits.
	imei := string(buf)
	if !imeiPattern.MatchString(imei) {
		return "", fmt.Errorf("invalid IMEI %q: must contain only digits", imei)
	}

	return imei, nil
}
