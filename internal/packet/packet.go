// Package packet decodes complete Teltonika Codec 8 / Codec 8E binary packets.
package packet

import (
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/teltonika-parser/internal/codec"
	"github.com/teltonika-parser/internal/crc"
	"github.com/teltonika-parser/internal/gps"
	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/reader"
)

const (
	CodecID8  byte = 0x08
	CodecID8E byte = 0x8E
)

// Parse decodes a Codec 8 / 8E packet from a hex string (terminal / file mode).
// It is a thin wrapper around ParseBytes that handles the hex decoding step.
func Parse(rawHex string) (*models.ParsedPacket, error) {
	rawHex = strings.TrimSpace(rawHex)
	data, err := hex.DecodeString(rawHex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex: %w", err)
	}
	return ParseBytes(data)
}

// ParseBytes decodes a Codec 8 / 8E packet from a raw byte slice.
// Used by the TCP server which receives binary data directly from the device.
//
// Packet layout:
//
//	Preamble         uint32  (4) — must be 0x00000000
//	DataFieldLength  uint32  (4) — byte count from CodecID to NumData2 (inclusive)
//	CodecID          uint8   (1)
//	NumData1         uint8   (1)
//	AVL records      variable
//	NumData2         uint8   (1) — must equal NumData1
//	CRC-16/IBM       uint32  (4) — computed over the data field
func ParseBytes(data []byte) (*models.ParsedPacket, error) {
	r := reader.Acquire(data)
	defer r.Release()

	if err := parsePreamble(r); err != nil {
		return nil, err
	}

	crcSlice, err := parseDataFieldLength(r, data)
	if err != nil {
		return nil, err
	}

	codecID, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("codec id: %w", err)
	}
	if codecID != CodecID8 && codecID != CodecID8E {
		return nil, fmt.Errorf("unsupported codec 0x%02X (want 0x08 or 0x8E)", codecID)
	}

	numData1, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("NumData1: %w", err)
	}

	records, err := parseRecords(r, codecID, numData1)
	if err != nil {
		return nil, err
	}

	numData2, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("NumData2: %w", err)
	}
	if numData2 != numData1 {
		return nil, fmt.Errorf("record count mismatch: NumData1=%d NumData2=%d", numData1, numData2)
	}

	pkt := &models.ParsedPacket{
		CodecID:     codecID,
		CodecName:   codecIDName(codecID),
		RecordCount: numData1,
		Records:     records,
	}
	checkCRC(r, crcSlice, pkt)
	return pkt, nil
}

// ── internal helpers ─────────────────────────────────────────────────────────

func parsePreamble(r *reader.Reader) error {
	p, err := r.ReadUint32()
	if err != nil {
		return fmt.Errorf("preamble: %w", err)
	}
	if p != 0x00000000 {
		return fmt.Errorf("bad preamble 0x%08X (expected 0x00000000)", p)
	}
	return nil
}

func parseDataFieldLength(r *reader.Reader, fullData []byte) ([]byte, error) {
	length, err := r.ReadUint32()
	if err != nil {
		return nil, fmt.Errorf("data field length: %w", err)
	}
	end := r.Offset + int(length)
	if end > len(fullData) {
		return nil, fmt.Errorf("data field length %d exceeds packet size %d", length, len(fullData))
	}
	expectedPacketSize := end + 4 // data field end + 4-byte CRC field
	if expectedPacketSize != len(fullData) {
		return nil, fmt.Errorf(
			"packet size mismatch: data field length %d implies %d bytes total, got %d",
			length, expectedPacketSize, len(fullData),
		)
	}
	return fullData[r.Offset:end], nil
}

func parseRecords(r *reader.Reader, codecID byte, count uint8) ([]models.AVLRecord, error) {
	records := make([]models.AVLRecord, 0, count)
	for i := 0; i < int(count); i++ {
		rec, err := parseOneRecord(r, codecID)
		if err != nil {
			return nil, fmt.Errorf("record %d/%d: %w", i+1, count, err)
		}
		records = append(records, rec)
	}
	return records, nil
}

func parseOneRecord(r *reader.Reader, codecID byte) (models.AVLRecord, error) {
	tsMs, err := r.ReadUint64()
	if err != nil {
		return models.AVLRecord{}, fmt.Errorf("timestamp: %w", err)
	}

	priority, err := r.ReadByte()
	if err != nil {
		return models.AVLRecord{}, fmt.Errorf("priority: %w", err)
	}

	g, err := gps.Parse(r)
	if err != nil {
		return models.AVLRecord{}, fmt.Errorf("GPS: %w", err)
	}

	var io models.IOElement
	if codecID == CodecID8 {
		io, err = codec.ParseIOCodec8(r)
	} else {
		io, err = codec.ParseIOCodec8E(r)
	}
	if err != nil {
		return models.AVLRecord{}, fmt.Errorf("IO: %w", err)
	}

	return models.AVLRecord{
		Timestamp: time.Unix(0, int64(tsMs)*int64(time.Millisecond)).UTC(),
		Priority:  priority,
		GPS:       g,
		IO:        io,
	}, nil
}

func checkCRC(r *reader.Reader, crcSlice []byte, pkt *models.ParsedPacket) {
	crcField, err := r.ReadUint32()
	if err != nil {
		pkt.ParseError = fmt.Sprintf("CRC field: %v", err)
		return
	}
	calc := uint32(crc.CRC16IBM(crcSlice))
	pkt.CRCValid = calc == crcField
	if !pkt.CRCValid {
		pkt.ParseError = fmt.Sprintf("CRC mismatch: calculated=0x%04X packet=0x%04X", calc, crcField)
	}
}

func codecIDName(id byte) string {
	switch id {
	case CodecID8:
		return "Codec 8"
	case CodecID8E:
		return "Codec 8E"
	default:
		return fmt.Sprintf("Unknown (0x%02X)", id)
	}
}
