# Teltonika Codec 8 / 8E Parser

A high-throughput Go parser for binary GPS and telemetry data from Teltonika GPS tracking devices. Decodes **Codec 8** and **Codec 8E** packets, resolves I/O parameter IDs to human-readable names, verifies CRC integrity, and processes data concurrently using a goroutine worker pool — designed to handle 10,000+ vehicle streams in production.

---

## Table of Contents

- [Features](#features)
- [Supported Codecs](#supported-codecs)
- [Project Structure](#project-structure)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Usage](#usage)
- [Running Tests](#running-tests)
- [Docker](#docker)
- [Architecture](#architecture)
- [I/O Parameter Coverage](#io-parameter-coverage)
- [Output Formats](#output-formats)
- [Performance Optimisations](#performance-optimisations)

---

## Features

- Decodes Codec 8 and Codec 8E binary packets from hex strings
- Parses GPS data — longitude, latitude, altitude, angle, satellites, speed
- Resolves 80+ I/O parameter IDs to human-readable names (ignition, movement, battery, CAN/FMS bus, tachograph, BLE sensors, and more)
- Verifies CRC-16/IBM checksum on every packet
- Concurrent parsing via a configurable goroutine worker pool
- Multiple input modes — command-line argument, file, or interactive stdin
- Output as human-readable text or JSON
- Built for scale: pooled allocations, precomputed CRC table, buffered output

---

## Supported Codecs

| Codec    | ID     | IO ID Width | Variable-length IO |
|----------|--------|-------------|-------------------|
| Codec 8  | `0x08` | 1 byte      | No                |
| Codec 8E | `0x8E` | 2 bytes     | Yes (NX group)    |

Reference: [Teltonika Codec Documentation](https://wiki.teltonika-gps.com/view/Codec)

---

## Project Structure

```
teltonika-parser/
├── go.mod
├── Dockerfile
├── cmd/
│   └── parser/
│       └── main.go              # CLI entrypoint — flags, feed loop, collector
└── internal/
    ├── models/
    │   └── models.go            # Shared types: AVLRecord, ParsedPacket, ParseJob, etc.
    ├── crc/
    │   ├── crc.go               # CRC-16/IBM with precomputed lookup table
    │   └── crc_test.go
    ├── ioparams/
    │   ├── ioparams.go          # IO parameter ID → human-readable name registry
    │   └── ioparams_test.go
    ├── reader/
    │   ├── reader.go            # Pooled binary cursor (sync.Pool, zero-copy slices)
    │   └── reader_test.go
    ├── gps/
    │   ├── gps.go               # GPS element decoder (15-byte block)
    │   └── gps_test.go
    ├── codec/
    │   ├── codec.go             # Codec 8 and Codec 8E IO element parsers
    │   └── codec_test.go
    ├── packet/
    │   ├── packet.go            # Top-level packet parser (preamble, records, CRC)
    │   └── packet_test.go
    ├── worker/
    │   ├── worker.go            # Goroutine worker pool
    │   └── worker_test.go
    └── output/
        ├── output.go            # Pretty-print and JSON rendering
        └── output_test.go
```

---

## Prerequisites

- [Go 1.21+](https://go.dev/dl/)
- Docker (optional, for containerised deployment)

---

## Installation

**1. Create the project folder structure:**

```bash
mkdir -p teltonika-parser/cmd/parser
mkdir -p teltonika-parser/internal/{models,crc,ioparams,reader,gps,codec,packet,worker,output}
```

**2. Place each source file into its matching directory, then:**

```bash
cd teltonika-parser
go mod tidy
```

**3. Build the binary:**

```bash
go build -o parser ./cmd/parser
```

---

## Usage

### Parse a single packet (command-line argument)

```bash
./parser 000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF
```

### Parse multiple packets from a file

Create a file with one hex packet per line (lines starting with `#` are ignored):

```bash
# packets.hex
# Codec 8 example
000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF

# Codec 8E example
000000000000004A8E010000016B412CEE000100000000000000000000000000000001050210010000010000000001000000000000000100010000000000000100000100010001010101010001001501004C00000000000000000000000000000001009B
```

```bash
./parser -file packets.hex
```

### Interactive stdin mode

```bash
./parser
# Enter hex packets one per line, then press Ctrl+D to finish
```

### JSON output

```bash
./parser -json -file packets.hex

# Pipe into jq for pretty inspection
./parser -json 000000000000003608... | jq .

# Save to file
./parser -json -file packets.hex > results.json
```

### Control the number of worker goroutines

```bash
# Default is 2 × number of CPU cores
./parser -workers 32 -file packets.hex
```

### All flags

| Flag        | Default       | Description                              |
|-------------|---------------|------------------------------------------|
| `-workers`  | `2 × NumCPU`  | Number of concurrent parser goroutines   |
| `-json`     | `false`       | Emit results as JSON instead of text     |
| `-file`     | _(none)_      | Path to file containing hex packets      |

---

## Running Tests

```bash
# Run all tests
go test ./...

# Verbose — see each individual test name
go test -v ./...

# With race detector (validates concurrent worker pool behaviour)
go test -race ./...

# Run benchmarks with memory allocation stats
go test -bench=. -benchmem ./...

# Test a single package
go test -v ./internal/packet/
go test -v ./internal/worker/
go test -v ./internal/crc/
```

### Test coverage by package

| Package    | What is tested |
|------------|---------------|
| `crc`      | Known CRC vector, empty input, single byte, all-zeros, table init, idempotence |
| `ioparams` | Known IDs across all categories, unknown fallback format, boundary IDs (0, 65535) |
| `reader`   | Every read method, every EOF path, zero-length slice, pool reuse, error messages |
| `gps`      | Valid decode, negative coordinates, zero coords, truncation at every field |
| `codec`    | Codec 8 and 8E property parsing, event ID resolution, unknown ID fallback, NX group, truncation paths |
| `packet`   | Codec 8 and 8E full parse, CRC valid/invalid, uppercase hex, whitespace, bad preamble, overflow, unsupported codec, record count mismatch |
| `worker`   | Result count, ID preservation, error propagation, mixed valid/invalid, empty batch, single worker, concurrent submit |
| `output`   | Error rendering, CRC status, codec name, timestamp, GPS coords, IO names, priority labels, priority clamping |

---

## Docker

### Build the image

```bash
docker build -t teltonika-parser .
```

### Parse a single packet

```bash
docker run teltonika-parser 000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF
```

### Parse from a file

```bash
docker run -v $(pwd)/packets.hex:/data/packets.hex teltonika-parser -file /data/packets.hex
```

### JSON output

```bash
docker run teltonika-parser -json 000000000000003608... | jq .
```

---

## Architecture

```
       CLI args / file / stdin
               │
               ▼
         ┌──────────┐
         │   Feed   │  (main goroutine — reads input, assigns job IDs)
         └──────────┘
               │  jobs channel  (buffered, provides back-pressure)
    ┌──────────┼────────────────┐
    ▼          ▼                ▼
 Worker     Worker    ...    Worker     (N goroutines, default = 2 × CPU)
    │          │                │       each calls packet.Parse()
    └──────────┼────────────────┘
               │  results channel
               ▼
        ┌────────────┐
        │ Collector  │  (printer or JSON accumulator)
        └────────────┘
```

Each worker independently parses a complete packet with no shared mutable state. The buffered job and results channels act as a natural throttle so the feeder cannot outrun the workers. This makes the pool safe to connect directly to a TCP listener for production deployments:

```go
ln, _ := net.Listen("tcp", ":5027")
for {
    conn, _ := ln.Accept()
    go func(c net.Conn) {
        defer c.Close()
        // read hex line from connection
        pool.Submit(models.ParseJob{ID: nextID(), HexData: line})
    }(conn)
}
```

---

## I/O Parameter Coverage

Human-readable names are defined for 80+ standard Teltonika FMC130 parameters:

| Category | Examples |
|---|---|
| Digital / Analog I/O | Digital Input 1–4, Analog Input 1–2, Digital Output 1–2 |
| GNSS | Active GNSS, Active Satellites, GNSS PDOP, GNSS HDOP, GNSS Status |
| Motion | Ignition, Movement, Axis X/Y/Z, Trip Odometer, Green Driving |
| Power | Battery Voltage (mV), Battery Current (mA), Battery Level (%) |
| Network | GSM Signal, GSM Cell ID, GSM Area Code, Active GSM Operator, ICCID |
| Engine / CAN | Engine Speed (RPM), Coolant Temperature, Fuel Level, Engine Load, Total Mileage |
| FMS Bus | Vehicle Speed, Accelerator Pedal Position, Engine Torque, AdBlue Level |
| Tachograph | Driver Card, Driver State, Overspeed, Brake, Cruise Control, Clutch |
| Sensors | Dallas Temperature 1–4, iButton ID, BLE Temperature 1–2, BLE Humidity 1–2 |

Unknown parameter IDs are safely rendered as `IO_ID_<n>` and never cause a parse failure.

---

## Output Formats

### Human-readable (default)

```
Teltonika Codec 8/8E Parser
────────────────────────────────────────
Workers : 8

════════════════════════════════════════════════════════════════════════
  Job #1 │ Codec 8 │ Records: 1 │ CRC: ✓ Valid

  ┌─ Record 1/1 ───────────────────────────────────────
  │  Timestamp  : 2019-06-10 10:04:46.128 UTC
  │  Priority   : 1 (High)
  │
  │  GPS
  │    Longitude  : +25.2816130°
  │    Latitude   : +54.6871947°
  │    Altitude   : 0 m
  │    Angle      : 0°
  │    Satellites : 7
  │    Speed      : 55 km/h
  │
  │  I/O  (event: Ignition [ID:239], total: 5 params)
  │    Ignition                                          : 1
  │    Movement                                          : 1
  │    Battery Voltage (mV)                              : 12412
  │    GSM Signal                                        : 4
  │    Engine Speed (RPM)                                : 780
  └────────────────────────────────────────────────────
```

### JSON (`-json` flag)

```json
[
  {
    "ID": 1,
    "Packet": {
      "codec_id": 8,
      "codec_name": "Codec 8",
      "record_count": 1,
      "crc_valid": true,
      "records": [
        {
          "timestamp": "2019-06-10T10:04:46.128Z",
          "priority": 1,
          "gps": {
            "longitude": 25.281613,
            "latitude": 54.6871947,
            "altitude_m": 0,
            "angle_deg": 0,
            "satellites": 7,
            "speed_kmh": 55
          },
          "io_elements": {
            "event_io_id": 239,
            "event_io_name": "Ignition",
            "total_io_count": 5,
            "properties": [
              { "id": 239, "name": "Ignition", "value": 1 }
            ]
          }
        }
      ]
    }
  }
]
```

---

## Performance Optimisations

| Optimisation | Detail |
|---|---|
| CRC lookup table | Precomputed 256-entry table eliminates the inner 8-bit loop, ~8× faster than bit-by-bit |
| `sync.Pool` reader | Reader structs are recycled across goroutines — one fewer heap allocation per packet |
| Slice for IO properties | `[]IOProperty` instead of `map[string]interface{}` — cache-friendly, preserves order, no hash overhead |
| Pre-sized slices | `make([]IOProperty, 0, total)` avoids re-allocation during IO property collection |
| Buffered stdout | 256 KB write buffer — thousands of records flush in a single syscall |
| Zero-copy hex slices | CRC slice is a sub-slice of the original decode buffer, no copy |
