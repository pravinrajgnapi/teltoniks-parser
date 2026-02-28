// Package reader provides a pooled, stateful binary cursor over a byte slice.
package reader

import (
	"encoding/binary"
	"fmt"
	"sync"
)

// Reader is a forward-only cursor over a byte slice.
// Instances are recycled via a sync.Pool to eliminate hot-path allocations
// when parsing 10,000+ vehicle streams concurrently.
type Reader struct {
	data   []byte
	Offset int // exported for packet-level CRC slice calculation
}

var pool = sync.Pool{
	New: func() interface{} { return &Reader{} },
}

// Acquire borrows a Reader from the pool and resets it to the given data.
func Acquire(data []byte) *Reader {
	r := pool.Get().(*Reader)
	r.data = data
	r.Offset = 0
	return r
}

// Release clears the data reference and returns the Reader to the pool.
func (r *Reader) Release() {
	r.data = nil
	pool.Put(r)
}

// Remaining returns the number of unread bytes.
func (r *Reader) Remaining() int { return len(r.data) - r.Offset }

// ReadByte reads and returns a single byte.
func (r *Reader) ReadByte() (byte, error) {
	if r.Remaining() < 1 {
		return 0, fmt.Errorf("EOF at offset %d: need 1 byte", r.Offset)
	}
	b := r.data[r.Offset]
	r.Offset++
	return b, nil
}

// ReadUint16 reads a big-endian uint16.
func (r *Reader) ReadUint16() (uint16, error) {
	if r.Remaining() < 2 {
		return 0, fmt.Errorf("EOF at offset %d: need 2 bytes", r.Offset)
	}
	v := binary.BigEndian.Uint16(r.data[r.Offset:])
	r.Offset += 2
	return v, nil
}

// ReadUint32 reads a big-endian uint32.
func (r *Reader) ReadUint32() (uint32, error) {
	if r.Remaining() < 4 {
		return 0, fmt.Errorf("EOF at offset %d: need 4 bytes", r.Offset)
	}
	v := binary.BigEndian.Uint32(r.data[r.Offset:])
	r.Offset += 4
	return v, nil
}

// ReadInt32 reads a big-endian int32 (used for signed GPS coordinates).
func (r *Reader) ReadInt32() (int32, error) {
	v, err := r.ReadUint32()
	return int32(v), err
}

// ReadUint64 reads a big-endian uint64.
func (r *Reader) ReadUint64() (uint64, error) {
	if r.Remaining() < 8 {
		return 0, fmt.Errorf("EOF at offset %d: need 8 bytes", r.Offset)
	}
	v := binary.BigEndian.Uint64(r.data[r.Offset:])
	r.Offset += 8
	return v, nil
}

// ReadSlice returns a zero-copy sub-slice of length n.
// The slice is only valid until Release is called.
func (r *Reader) ReadSlice(n int) ([]byte, error) {
	if r.Remaining() < n {
		return nil, fmt.Errorf("EOF at offset %d: need %d bytes", r.Offset, n)
	}
	b := r.data[r.Offset : r.Offset+n]
	r.Offset += n
	return b, nil
}
