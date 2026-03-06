// Package worker provides a fixed-size goroutine pool for parsing Teltonika packets.
package worker

import (
	"bytes"
	"encoding/hex"
	"sync"

	"github.com/teltonika-parser/internal/imei"
	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/packet"
)

// Pool manages a bounded set of goroutines that consume ParseJobs and emit ParseResults.
type Pool struct {
	jobs    chan models.ParseJob
	results chan models.ParseResult
	wg      sync.WaitGroup
	once    sync.Once
}

// New creates a Pool with the given number of workers and channel buffer depth.
func New(workers, bufferSize int) *Pool {
	p := &Pool{
		jobs:    make(chan models.ParseJob, bufferSize),
		results: make(chan models.ParseResult, bufferSize),
	}
	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.work()
	}
	return p
}

func (p *Pool) work() {
	defer p.wg.Done()
	for job := range p.jobs {
		// Try to decode as an IMEI login packet first.
		data, hexErr := hex.DecodeString(job.HexData)
		if hexErr == nil && len(data) > 2 {
			// Length field is 2 bytes big-endian.
			length := int(data[0])<<8 | int(data[1])
			if length > 0 && length < 100 && len(data) == length+2 {
				imeiStr, imeiErr := imei.Read(bytes.NewReader(data))
				if imeiErr == nil {
					p.results <- models.ParseResult{ID: job.ID, IMEI: imeiStr}
					continue
				}
			}
		}

		pkt, err := packet.Parse(job.HexData)
		r := models.ParseResult{ID: job.ID, Packet: pkt}
		if err != nil {
			r.Error = err.Error()
		}
		p.results <- r
	}
}

// Submit enqueues a job. Blocks if the job buffer is full (back-pressure).
func (p *Pool) Submit(job models.ParseJob) { p.jobs <- job }

// Close signals no more jobs. Results are closed after all workers exit.
// The caller should continue draining Results until the channel is closed.
func (p *Pool) Close() {
	p.once.Do(func() {
		close(p.jobs)
		go func() {
			p.wg.Wait()
			close(p.results)
		}()
	})
}

// Results returns the read-only channel of completed results.
func (p *Pool) Results() <-chan models.ParseResult { return p.results }
