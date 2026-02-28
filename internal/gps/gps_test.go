package gps

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"

	"github.com/teltonika-parser/internal/reader"
)

// buildGPSBytes creates a 15-byte GPS payload with the supplied values.
func buildGPSBytes(lon, lat int32, alt, angle uint16, sats uint8, speed uint16) []byte {
	buf := make([]byte, 15)
	binary.BigEndian.PutUint32(buf[0:], uint32(lon))
	binary.BigEndian.PutUint32(buf[4:], uint32(lat))
	binary.BigEndian.PutUint16(buf[8:], alt)
	binary.BigEndian.PutUint16(buf[10:], angle)
	buf[12] = sats
	binary.BigEndian.PutUint16(buf[13:], speed)
	return buf
}

func TestParseValidGPS(t *testing.T) {
	// lon=25.2816130°, lat=54.6871947°, alt=0, angle=180, sats=7, speed=55
	rawLon := int32(25_281_613)
	rawLat := int32(54_687_194)
	data := buildGPSBytes(rawLon, rawLat, 0, 180, 7, 55)

	r := reader.Acquire(data)
	defer r.Release()

	g, err := Parse(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	wantLon := float64(rawLon) / 1e7
	wantLat := float64(rawLat) / 1e7
	if math.Abs(g.Longitude-wantLon) > 1e-9 {
		t.Errorf("lon=%.9f, want %.9f", g.Longitude, wantLon)
	}
	if math.Abs(g.Latitude-wantLat) > 1e-9 {
		t.Errorf("lat=%.9f, want %.9f", g.Latitude, wantLat)
	}
	if g.Altitude != 0 {
		t.Errorf("altitude=%d, want 0", g.Altitude)
	}
	if g.Angle != 180 {
		t.Errorf("angle=%d, want 180", g.Angle)
	}
	if g.Satellites != 7 {
		t.Errorf("sats=%d, want 7", g.Satellites)
	}
	if g.Speed != 55 {
		t.Errorf("speed=%d, want 55", g.Speed)
	}
}

func TestParseNegativeCoordinates(t *testing.T) {
	// Negative longitude (west of meridian)
	rawLon := int32(-73_935_242) // ~-7.3935242° (scaled)
	data := buildGPSBytes(rawLon, int32(40_712_776), 10, 0, 0, 0)
	r := reader.Acquire(data)
	defer r.Release()

	g, err := Parse(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Longitude >= 0 {
		t.Errorf("expected negative longitude, got %f", g.Longitude)
	}
}

func TestParseZeroGPS(t *testing.T) {
	data := buildGPSBytes(0, 0, 0, 0, 0, 0)
	r := reader.Acquire(data)
	defer r.Release()

	g, err := Parse(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if g.Longitude != 0 || g.Latitude != 0 {
		t.Errorf("expected zero GPS, got lon=%f lat=%f", g.Longitude, g.Latitude)
	}
}

// Truncation tests — one fewer byte at each field boundary

func TestTruncatedAtLongitude(t *testing.T) {
	r := reader.Acquire([]byte{0x01, 0x02, 0x03}) // only 3 bytes
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated longitude")
	}
}

func TestTruncatedAtLatitude(t *testing.T) {
	r := reader.Acquire(make([]byte, 7)) // 4+3, latitude needs 4
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated latitude")
	}
}

func TestTruncatedAtAltitude(t *testing.T) {
	r := reader.Acquire(make([]byte, 9)) // 4+4+1, altitude needs 2
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated altitude")
	}
}

func TestTruncatedAtAngle(t *testing.T) {
	r := reader.Acquire(make([]byte, 11)) // 4+4+2+1, angle needs 2
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated angle")
	}
}

func TestTruncatedAtSatellites(t *testing.T) {
	r := reader.Acquire(make([]byte, 12)) // 4+4+2+2, sats needs 1
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated satellites")
	}
}

func TestTruncatedAtSpeed(t *testing.T) {
	r := reader.Acquire(make([]byte, 13)) // 4+4+2+2+1, speed needs 2
	defer r.Release()
	if _, err := Parse(r); err == nil {
		t.Error("expected error for truncated speed")
	}
}

func TestErrorMessageFieldName(t *testing.T) {
	r := reader.Acquire(make([]byte, 7))
	defer r.Release()
	_, err := Parse(r)
	if err == nil || !strings.Contains(err.Error(), "latitude") {
		t.Errorf("expected 'latitude' in error, got: %v", err)
	}
}
