// Package ioparams maps Teltonika I/O parameter IDs to human-readable names.
// Reference: https://wiki.teltonika-gps.com/view/FMC130_Teltonika_Data_Sending_Parameters_ID
package ioparams

import "fmt"

// names is the authoritative ID → description registry.
var names = map[uint16]string{
	// ── Digital / Analog I/O ─────────────────────────────────────────────
	1:   "Digital Input 1",
	2:   "Digital Input 2",
	3:   "Digital Input 3",
	4:   "Digital Input 4",
	5:   "Analog Input 1 (mV)",
	6:   "Analog Input 2 (mV)",
	9:   "Analog Input 1 (V)",
	10:  "Analog Input 2 (V)",
	179: "Digital Output 1",
	180: "Digital Output 2",

	// ── SIM / Network ────────────────────────────────────────────────────
	11:    "ICCID1",
	14:    "ICCID2",
	21:    "GSM Signal",
	80:    "Data Mode",
	200:   "Sleep Mode",
	205:   "GSM Cell ID",
	206:   "GSM Area Code",
	241:   "Active GSM Operator",
	11001: "Operator Code",
	11002: "Operator Name",

	// ── GNSS ─────────────────────────────────────────────────────────────
	24:  "Speed (km/h)",
	69:  "GNSS Status",
	181: "GNSS Sleep",
	182: "Cell Sleep",
	247: "Active GNSS",
	248: "Active Satellites",
	249: "GNSS PDOP",
	250: "GNSS HDOP",

	// ── Motion / Events ───────────────────────────────────────────────────
	17:  "Axis X (mG)",
	18:  "Axis Y (mG)",
	19:  "Axis Z (mG)",
	239: "Ignition",
	240: "Movement",
	199: "Trip Odometer (m)",
	253: "Green Driving Type",
	254: "Green Driving Value",

	// ── Power / Battery ───────────────────────────────────────────────────
	67:  "Battery Voltage (mV)",
	68:  "Battery Current (mA)",
	113: "Battery Level (%)",

	// ── BLE Sensors ───────────────────────────────────────────────────────
	25:  "BLE UR Tag 1",
	26:  "BLE UR Tag 2",
	300: "BLE Temperature 1 (°C)",
	301: "BLE Humidity 1 (%)",
	302: "BLE Temperature 2 (°C)",
	303: "BLE Humidity 2 (%)",

	// ── Dallas / 1-Wire Temperature ───────────────────────────────────────
	72: "Dallas Temperature 1 (°C)",
	73: "Dallas Temperature 2 (°C)",
	74: "Dallas Temperature 3 (°C)",
	75: "Dallas Temperature 4 (°C)",
	78: "iButton ID",

	// ── CAN / FMS Bus ─────────────────────────────────────────────────────
	141: "Vehicle Speed (km/h)",
	142: "Accelerator Pedal Position (%)",
	143: "Total Engine Hours (h)",
	144: "Engine Torque Mode",
	145: "Actual Engine Torque (%)",
	146: "Reference Engine Torque (Nm)",
	147: "Barometric Pressure (Pa)",
	148: "Engine Load (%)",
	149: "Coolant Temperature (°C)",
	150: "Fuel Level (%)",
	151: "Fuel Consumed (L)",
	152: "Fuel Rate (mL/h)",
	153: "AdBlue Level (%)",
	154: "AdBlue Consumed (L)",
	155: "Engine Speed (RPM)",
	156: "Total Mileage (m)",

	// ── Tachograph ────────────────────────────────────────────────────────
	157: "Tachograph Speed (km/h)",
	158: "Tachograph Wheelspeed (km/h)",
	159: "Tachograph Driver1 Card",
	160: "Tachograph Driver2 Card",
	161: "Tachograph Driver1 State",
	162: "Tachograph Driver2 State",
	163: "Tachograph Event/Fault Data",
	164: "Tachograph Vehicle Motion",
	165: "Tachograph Overspeed",
	166: "Tachograph Brake",
	167: "Tachograph Cruise Control",
	168: "Tachograph ACC",
	169: "Tachograph Clutch",
	170: "Tachograph Power",
	171: "Tachograph Distance",
	172: "Tachograph Driver1 Time",
	173: "Tachograph Driver2 Time",
}

// Name returns the human-readable label for the given I/O parameter ID.
// Unknown IDs fall back to the sentinel form "IO_ID_<n>".
func Name(id uint16) string {
	if n, ok := names[id]; ok {
		return n
	}
	return fmt.Sprintf("IO_ID_%d", id)
}
