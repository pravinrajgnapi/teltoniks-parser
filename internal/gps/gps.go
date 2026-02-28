// Package gps decodes the 15-byte GPS element embedded in each AVL record.
package gps

import (
	"fmt"

	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/reader"
)

// Parse decodes a GPSElement from r.
// Wire layout (big-endian):
//
//	Longitude int32  (4) — degrees × 1e7
//	Latitude  int32  (4) — degrees × 1e7
//	Altitude  uint16 (2) — metres
//	Angle     uint16 (2) — degrees (0–360)
//	Satellites uint8 (1)
//	Speed     uint16 (2) — km/h
func Parse(r *reader.Reader) (models.GPSElement, error) {
	lon, err := r.ReadInt32()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("longitude: %w", err)
	}
	lat, err := r.ReadInt32()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("latitude: %w", err)
	}
	alt, err := r.ReadUint16()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("altitude: %w", err)
	}
	angle, err := r.ReadUint16()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("angle: %w", err)
	}
	sats, err := r.ReadByte()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("satellites: %w", err)
	}
	speed, err := r.ReadUint16()
	if err != nil {
		return models.GPSElement{}, fmt.Errorf("speed: %w", err)
	}

	return models.GPSElement{
		Longitude:  float64(lon) / 10_000_000.0,
		Latitude:   float64(lat) / 10_000_000.0,
		Altitude:   alt,
		Angle:      angle,
		Satellites: sats,
		Speed:      speed,
	}, nil
}
