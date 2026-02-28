// Package codec implements I/O element decoding for Teltonika Codec 8 and 8E.
package codec

import (
	"encoding/hex"
	"fmt"

	"github.com/teltonika-parser/internal/ioparams"
	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/reader"
)

// ioSizes are the four fixed-width groups present in both Codec 8 and Codec 8E.
var ioSizes = [4]int{1, 2, 4, 8}

// ParseIOCodec8 decodes the I/O element block from a Codec 8 packet.
// All counts and IDs are encoded as single bytes (uint8).
func ParseIOCodec8(r *reader.Reader) (models.IOElement, error) {
	evID, err := r.ReadByte()
	if err != nil {
		return models.IOElement{}, fmt.Errorf("event IO id: %w", err)
	}

	total, err := r.ReadByte()
	if err != nil {
		return models.IOElement{}, fmt.Errorf("total IO count: %w", err)
	}

	props := make([]models.IOProperty, 0, total)

	for _, size := range ioSizes {
		count, err := r.ReadByte()
		if err != nil {
			return models.IOElement{}, fmt.Errorf("io count (size=%d): %w", size, err)
		}
		for i := 0; i < int(count); i++ {
			id, err := r.ReadByte()
			if err != nil {
				return models.IOElement{}, fmt.Errorf("io id (size=%d, i=%d): %w", size, i, err)
			}
			val, err := readFixed(r, size)
			if err != nil {
				return models.IOElement{}, fmt.Errorf("io value (id=%d): %w", id, err)
			}
			props = append(props, models.IOProperty{
				ID:    uint16(id),
				Name:  ioparams.Name(uint16(id)),
				Value: val,
			})
		}
	}

	return models.IOElement{
		EventIOID:   uint16(evID),
		EventIOName: ioparams.Name(uint16(evID)),
		TotalCount:  uint16(total),
		Properties:  props,
	}, nil
}

// ParseIOCodec8E decodes the I/O element block from a Codec 8E packet.
// Differences from Codec 8:
//   - Counts and IDs are uint16 (2 bytes)
//   - A variable-length (NX) group follows the four fixed-width groups
func ParseIOCodec8E(r *reader.Reader) (models.IOElement, error) {
	evID, err := r.ReadUint16()
	if err != nil {
		return models.IOElement{}, fmt.Errorf("event IO id: %w", err)
	}

	total, err := r.ReadUint16()
	if err != nil {
		return models.IOElement{}, fmt.Errorf("total IO count: %w", err)
	}

	props := make([]models.IOProperty, 0, total)

	// Fixed-size groups (same as Codec 8, but 2-byte width for counts/IDs)
	for _, size := range ioSizes {
		count, err := r.ReadUint16()
		if err != nil {
			return models.IOElement{}, fmt.Errorf("io count (size=%d): %w", size, err)
		}
		for i := 0; i < int(count); i++ {
			id, err := r.ReadUint16()
			if err != nil {
				return models.IOElement{}, fmt.Errorf("io id (size=%d, i=%d): %w", size, i, err)
			}
			val, err := readFixed(r, size)
			if err != nil {
				return models.IOElement{}, fmt.Errorf("io value (id=%d): %w", id, err)
			}
			props = append(props, models.IOProperty{
				ID:    id,
				Name:  ioparams.Name(id),
				Value: val,
			})
		}
	}

	// Variable-length (NX) group — Codec 8E only
	nxCount, err := r.ReadUint16()
	if err != nil {
		return models.IOElement{}, fmt.Errorf("nx count: %w", err)
	}
	for i := 0; i < int(nxCount); i++ {
		id, err := r.ReadUint16()
		if err != nil {
			return models.IOElement{}, fmt.Errorf("nx id (i=%d): %w", i, err)
		}
		length, err := r.ReadUint16()
		if err != nil {
			return models.IOElement{}, fmt.Errorf("nx length (id=%d): %w", id, err)
		}
		raw, err := r.ReadSlice(int(length))
		if err != nil {
			return models.IOElement{}, fmt.Errorf("nx value (id=%d): %w", id, err)
		}
		props = append(props, models.IOProperty{
			ID:    id,
			Name:  ioparams.Name(id),
			Value: hex.EncodeToString(raw),
		})
	}

	return models.IOElement{
		EventIOID:   evID,
		EventIOName: ioparams.Name(evID),
		TotalCount:  total,
		Properties:  props,
	}, nil
}

// readFixed reads exactly size bytes and returns the smallest uint type,
// so JSON marshalling picks the most compact numeric representation.
func readFixed(r *reader.Reader, size int) (interface{}, error) {
	switch size {
	case 1:
		return r.ReadByte()
	case 2:
		return r.ReadUint16()
	case 4:
		return r.ReadUint32()
	case 8:
		return r.ReadUint64()
	default:
		return nil, fmt.Errorf("unsupported IO value size: %d", size)
	}
}
