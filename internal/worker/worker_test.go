package worker

import (
	"sync/atomic"
	"testing"

	"github.com/teltonika-parser/internal/models"
)

const (
	validHex = "000000000000003608010000016B40D8EA30010000000000000000000000000000000105021503010101425E0F01F10000601A014E0000000000000000010000C7CF"
	badHex   = "ZZZZ"
)

func collect(p *Pool) []models.ParseResult {
	p.Close()
	var out []models.ParseResult
	for r := range p.Results() {
		out = append(out, r)
	}
	return out
}

// ── Basic correctness ────────────────────────────────────────────────────────

func TestPoolReceivesAllResults(t *testing.T) {
	p := New(4, 16)
	const n = 10
	for i := 0; i < n; i++ {
		p.Submit(models.ParseJob{ID: i, HexData: validHex})
	}
	results := collect(p)
	if len(results) != n {
		t.Errorf("got %d results, want %d", len(results), n)
	}
}

func TestPoolNoErrors(t *testing.T) {
	p := New(2, 8)
	for i := 0; i < 5; i++ {
		p.Submit(models.ParseJob{ID: i, HexData: validHex})
	}
	for _, r := range collect(p) {
		if r.Error != nil {
			t.Errorf("job %d: unexpected error: %v", r.ID, r.Error)
		}
		if r.Packet == nil {
			t.Errorf("job %d: packet is nil", r.ID)
		}
	}
}

func TestPoolPreservesJobID(t *testing.T) {
	p := New(2, 4)
	p.Submit(models.ParseJob{ID: 42, HexData: validHex})
	p.Submit(models.ParseJob{ID: 99, HexData: validHex})
	ids := map[int]bool{}
	for _, r := range collect(p) {
		ids[r.ID] = true
	}
	if !ids[42] || !ids[99] {
		t.Errorf("ID map = %v, want {42:true, 99:true}", ids)
	}
}

// ── Error propagation ────────────────────────────────────────────────────────

func TestPoolPropagatesParseError(t *testing.T) {
	p := New(2, 4)
	p.Submit(models.ParseJob{ID: 1, HexData: badHex})
	results := collect(p)
	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Error == nil {
		t.Error("expected non-nil error for bad hex input")
	}
}

func TestPoolMixedValidAndInvalid(t *testing.T) {
	p := New(4, 8)
	p.Submit(models.ParseJob{ID: 1, HexData: validHex})
	p.Submit(models.ParseJob{ID: 2, HexData: badHex})
	p.Submit(models.ParseJob{ID: 3, HexData: validHex})

	var ok, errored int
	for _, r := range collect(p) {
		if r.Error != nil {
			errored++
		} else {
			ok++
		}
	}
	if ok != 2 || errored != 1 {
		t.Errorf("ok=%d errored=%d, want ok=2 errored=1", ok, errored)
	}
}

// ── Edge cases ────────────────────────────────────────────────────────────────

func TestPoolEmptyBatch(t *testing.T) {
	p := New(4, 8)
	results := collect(p)
	if len(results) != 0 {
		t.Errorf("expected 0 results for empty batch, got %d", len(results))
	}
}

func TestPoolSingleWorker(t *testing.T) {
	p := New(1, 4)
	for i := 0; i < 5; i++ {
		p.Submit(models.ParseJob{ID: i, HexData: validHex})
	}
	if len(collect(p)) != 5 {
		t.Error("single worker did not process all 5 jobs")
	}
}

// ── Concurrency / race detector ───────────────────────────────────────────────

func TestPoolConcurrentSubmit(t *testing.T) {
	const jobs = 200
	p := New(8, 32)

	// Submit from multiple goroutines simultaneously
	var submitted atomic.Int64
	done := make(chan struct{})
	for g := 0; g < 10; g++ {
		go func() {
			for i := 0; i < 20; i++ {
				p.Submit(models.ParseJob{ID: int(submitted.Add(1)), HexData: validHex})
			}
			done <- struct{}{}
		}()
	}
	for i := 0; i < 10; i++ {
		<-done
	}

	if len(collect(p)) != jobs {
		t.Errorf("expected %d results, got less", jobs)
	}
}

// ── Benchmarks ────────────────────────────────────────────────────────────────

func BenchmarkPool4Workers(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New(4, 32)
		for j := 0; j < 20; j++ {
			p.Submit(models.ParseJob{ID: j, HexData: validHex})
		}
		for range collect(p) {
		}
	}
}

func BenchmarkPool16Workers(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		p := New(16, 64)
		for j := 0; j < 100; j++ {
			p.Submit(models.ParseJob{ID: j, HexData: validHex})
		}
		for range collect(p) {
		}
	}
}
