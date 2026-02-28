// Package crc provides CRC-16/IBM computation as used by Teltonika Codec 8/8E.
package crc

// table is a precomputed CRC-16/IBM (Bisync) lookup table.
// Initialised once at package load time, it avoids the inner 8-bit loop on
// every byte — yielding ~8× throughput vs the naive bit-by-bit approach.
var table [256]uint16

func init() {
	const poly uint16 = 0xA001 // reflected 0x8005
	for i := 0; i < 256; i++ {
		crc := uint16(i)
		for j := 0; j < 8; j++ {
			if crc&1 != 0 {
				crc = (crc >> 1) ^ poly
			} else {
				crc >>= 1
			}
		}
		table[i] = crc
	}
}

// CRC16IBM computes the CRC-16/IBM checksum of data.
// Polynomial: 0xA001 (reflected 0x8005), initial value: 0x0000.
func CRC16IBM(data []byte) uint16 {
	var crc uint16
	for _, b := range data {
		crc = table[byte(crc)^b] ^ (crc >> 8)
	}
	return crc
}
