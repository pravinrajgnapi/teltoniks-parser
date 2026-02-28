// Package worker provides a fixed-size goroutine pool for parsing Teltonika packets.
package worker

import (
	"sync"

	"github.com/teltonika-parser/internal/models"
	"github.com/teltonika-parser/internal/packet"
)

// Pool manages a bounded set of goroutines that consume ParseJobs and emit ParseResults.
// A buffered channel provides back-pressure so the feeder goroutine cannot allocate
// unbounded memory ahead of the workers.
type Pool struct {
	jobs    chan models.ParseJob
	results chan models.ParseResult
	wg      sync.WaitGroup
}

// New creates a Pool with the given number of workers and channel buffer depth.
// A bufferSize of workers*4 balances memory vs. throughput.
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
		pkt, err := packet.Parse(job.HexData)
		p.results <- models.ParseResult{ID: job.ID, Packet: pkt, Error: err}
	}
}

// Submit enqueues a job. Blocks if the job buffer is full (back-pressure).
func (p *Pool) Submit(job models.ParseJob) { p.jobs <- job }

// Close signals no more jobs, waits for all workers to finish, then closes
// the results channel so the collector can drain it with range.
func (p *Pool) Close() {
	close(p.jobs)
	p.wg.Wait()
	close(p.results)
}

// Results returns the read-only channel from which completed results can be consumed.
func (p *Pool) Results() <-chan models.ParseResult { return p.results }
