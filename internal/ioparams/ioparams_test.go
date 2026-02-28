package ioparams

import (
	"strings"
	"testing"
)

var knownIDs = map[uint16]string{
	// Representative sample across all categories
	1:     "Digital Input 1",
	4:     "Digital Input 4",
	21:    "GSM Signal",
	67:    "Battery Voltage (mV)",
	113:   "Battery Level (%)",
	141:   "Vehicle Speed (km/h)",
	155:   "Engine Speed (RPM)",
	157:   "Tachograph Speed (km/h)",
	173:   "Tachograph Driver2 Time",
	239:   "Ignition",
	240:   "Movement",
	247:   "Active GNSS",
	300:   "BLE Temperature 1 (°C)",
	303:   "BLE Humidity 2 (%)",
	11001: "Operator Code",
	11002: "Operator Name",
}

func TestNameKnownIDs(t *testing.T) {
	for id, want := range knownIDs {
		if got := Name(id); got != want {
			t.Errorf("Name(%d) = %q, want %q", id, got, want)
		}
	}
}

func TestNameUnknownFallback(t *testing.T) {
	cases := []uint16{0, 7, 8, 9000, 65535}
	for _, id := range cases {
		got := Name(id)
		want := "IO_ID_"
		if !strings.HasPrefix(got, want) {
			t.Errorf("Name(%d) = %q: expected prefix %q", id, got, want)
		}
	}
}

func TestNameUnknownFormat(t *testing.T) {
	// Exact sentinel value
	if got := Name(9999); got != "IO_ID_9999" {
		t.Errorf("got %q, want IO_ID_9999", got)
	}
	if got := Name(0); got != "IO_ID_0" {
		t.Errorf("got %q, want IO_ID_0", got)
	}
	if got := Name(65535); got != "IO_ID_65535" {
		t.Errorf("got %q, want IO_ID_65535", got)
	}
}

func TestNameIsDeterministic(t *testing.T) {
	for id := range knownIDs {
		a, b := Name(id), Name(id)
		if a != b {
			t.Errorf("Name(%d) non-deterministic: %q vs %q", id, a, b)
		}
	}
}
