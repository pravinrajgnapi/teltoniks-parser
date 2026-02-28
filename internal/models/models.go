// Package models defines all shared data types for the Teltonika parser.
// It has zero internal dependencies, so every other package can import it
// without creating import cycles.
package models

import "time"

// GPSElement holds decoded GPS data from a single AVL record.
// Longitude and Latitude are stored in decimal degrees (divided by 1e7).
type GPSElement struct {
	Longitude  float64 `json:"longitude"`
	Latitude   float64 `json:"latitude"`
	Altitude   uint16  `json:"altitude_m"`
	Angle      uint16  `json:"angle_deg"`
	Satellites uint8   `json:"satellites"`
	Speed      uint16  `json:"speed_kmh"`
}

// IOProperty is a single resolved I/O parameter with its human-readable name.
type IOProperty struct {
	ID    uint16      `json:"id"`
	Name  string      `json:"name"`
	Value interface{} `json:"value"`
}

// IOElement holds all I/O parameters decoded from one AVL record.
type IOElement struct {
	EventIOID   uint16       `json:"event_io_id"`
	EventIOName string       `json:"event_io_name"`
	TotalCount  uint16       `json:"total_io_count"`
	Properties  []IOProperty `json:"properties"`
}

// AVLRecord is a single position + telemetry snapshot sent by a Teltonika device.
type AVLRecord struct {
	Timestamp time.Time  `json:"timestamp"`
	Priority  uint8      `json:"priority"`
	GPS       GPSElement `json:"gps"`
	IO        IOElement  `json:"io_elements"`
}

// ParsedPacket is the top-level result of decoding a Teltonika binary packet.
type ParsedPacket struct {
	CodecID     uint8       `json:"codec_id"`
	CodecName   string      `json:"codec_name"`
	RecordCount uint8       `json:"record_count"`
	CRCValid    bool        `json:"crc_valid"`
	Records     []AVLRecord `json:"records"`
	ParseError  string      `json:"parse_error,omitempty"`
}

// ParseJob is a unit of work dispatched to a worker goroutine.
type ParseJob struct {
	ID      int
	HexData string
}

// ParseResult is the output from a worker goroutine after parsing one job.
type ParseResult struct {
	ID     int
	Packet *ParsedPacket
	Error  error
}
