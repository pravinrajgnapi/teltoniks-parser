// Package server provides a TCP server that accepts connections from Teltonika
// GPS devices, performs the IMEI login handshake, and parses incoming AVL data
// packets in real time.
//
// # Connection lifecycle
//
//  1. Device connects.
//  2. Server reads the IMEI login packet and sends acceptance byte 0x01.
//  3. Device sends AVL data packets (Codec 8 or 8E binary).
//  4. Server parses each packet, sends back the record count as a 4-byte
//     big-endian ACK, and emits a ParseResult on the Results channel.
//  5. On disconnect or error the connection goroutine exits cleanly.
//
// # Scaling
//
// Each accepted connection runs in its own goroutine.  All parsed results
// are sent to a single, buffered Results channel which the caller drains —
// typically a JSON encoder writing to stdout.
package server

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"net"

	"github.com/teltonika-parser/internal/imei"
	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/packet"
)

// Server listens for Teltonika device connections on a TCP address.
type Server struct {
	addr    string
	results chan models.ParseResult
	ln      net.Listener
}

// New creates a Server that will listen on addr (e.g. ":5027").
// bufSize controls the Results channel buffer depth.
func New(addr string, bufSize int) *Server {
	return &Server{
		addr:    addr,
		results: make(chan models.ParseResult, bufSize),
	}
}

// Start begins accepting connections. It blocks until Stop is called or a
// fatal listen error occurs.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", s.addr, err)
	}
	s.ln = ln
	log.Printf("[server] listening on %s", s.addr)

	for {
		conn, err := ln.Accept()
		if err != nil {
			// ln.Close() causes Accept to return a net.ErrClosed-wrapped error.
			select {
			case <-s.done():
				return nil // clean shutdown
			default:
				return fmt.Errorf("accept: %w", err)
			}
		}
		go s.handleConn(conn)
	}
}

// Stop closes the listener so Start returns.
func (s *Server) Stop() {
	if s.ln != nil {
		_ = s.ln.Close()
	}
	close(s.results)
}

// Results returns the channel on which parsed results are delivered.
// The caller should range over this channel in a separate goroutine.
func (s *Server) Results() <-chan models.ParseResult { return s.results }

// done returns a channel that is closed when the listener is closed.
// Used to distinguish a clean shutdown from a real Accept error.
func (s *Server) done() chan struct{} {
	ch := make(chan struct{})
	go func() {
		// If the listener is nil or already closed, close immediately.
		if s.ln == nil {
			close(ch)
		}
	}()
	return ch
}

// ── Per-connection handler ────────────────────────────────────────────────────

func (s *Server) handleConn(conn net.Conn) {
	defer conn.Close()
	remote := conn.RemoteAddr().String()
	log.Printf("[server] connected: %s", remote)

	// Step 1: IMEI login handshake.
	deviceIMEI, err := imei.ReadAndAck(conn, conn)
	if err != nil {
		log.Printf("[server] %s IMEI handshake failed: %v", remote, err)
		return
	}
	log.Printf("[server] %s authenticated IMEI=%s", remote, deviceIMEI)

	// Step 2: Read AVL data packets in a loop until the device disconnects.
	for {
		data, err := readPacket(conn)
		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				log.Printf("[server] %s IMEI=%s disconnected", remote, deviceIMEI)
			} else {
				log.Printf("[server] %s IMEI=%s read error: %v", remote, deviceIMEI, err)
			}
			return
		}

		// Step 3: Parse the binary packet.
		pkt, parseErr := packet.ParseBytes(data)

		// Step 4: Send ACK — the number of records received (4 bytes big-endian).
		// We send this even on parse error (count = 0) so the device does not stall.
		recordCount := uint32(0)
		if pkt != nil {
			recordCount = uint32(pkt.RecordCount)
		}
		if err := binary.Write(conn, binary.BigEndian, recordCount); err != nil {
			log.Printf("[server] %s IMEI=%s ack write failed: %v", remote, deviceIMEI, err)
			return
		}

		// Step 5: Emit result.
		result := models.ParseResult{IMEI: deviceIMEI, Packet: pkt}
		if parseErr != nil {
			result.Error = parseErr.Error()
		}
		s.results <- result
	}
}

// ── Packet framing ────────────────────────────────────────────────────────────

// readPacket reads exactly one complete Teltonika AVL data packet from conn.
//
// Because TCP is a stream protocol, we cannot assume that a single Read() call
// returns exactly one packet.  We use io.ReadFull to guarantee exact reads.
//
// Frame layout:
//
//	Preamble         [4]byte  — 0x00 0x00 0x00 0x00
//	DataFieldLength  uint32   — N bytes that follow (codec ID → NumData2)
//	<N bytes of data>
//	CRC              uint32
//
// Total = 4 + 4 + N + 4 = N + 12 bytes
func readPacket(r io.Reader) ([]byte, error) {
	// Read the 8-byte header: preamble(4) + length(4)
	header := make([]byte, 8)
	if _, err := io.ReadFull(r, header); err != nil {
		return nil, err
	}

	// Validate preamble
	if header[0] != 0 || header[1] != 0 || header[2] != 0 || header[3] != 0 {
		return nil, fmt.Errorf(
			"bad preamble 0x%02X%02X%02X%02X (expected 0x00000000)",
			header[0], header[1], header[2], header[3],
		)
	}

	// Extract data field length
	dataLen := binary.BigEndian.Uint32(header[4:8])
	if dataLen == 0 || dataLen > 1<<20 { // sanity cap: 1 MiB
		return nil, fmt.Errorf("suspicious data field length: %d", dataLen)
	}

	// Read remaining bytes: data field + 4-byte CRC
	tail := make([]byte, dataLen+4)
	if _, err := io.ReadFull(r, tail); err != nil {
		return nil, fmt.Errorf("reading data + CRC: %w", err)
	}

	// Return full packet: header + tail
	return append(header, tail...), nil
}
