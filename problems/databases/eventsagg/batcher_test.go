package eventsagg

import (
	"context"
	"sync"
	"testing"
	"time"
)

type memSink struct {
	mu      sync.Mutex
	batches [][]int
}

func (m *memSink) Write(_ context.Context, b []int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.batches = append(m.batches, b)
	return nil
}

func TestFlushBySize(t *testing.T) {
	sink := &memSink{}
	b := NewBatcher[int](sink, 100, time.Hour, nil)
	var wg sync.WaitGroup
	for g := range 10 {
		wg.Go(func() {
			for i := range 100 {
				b.Add(context.Background(), g*100+i)
			}
		})
	}
	wg.Wait()
	b.Close()

	total := 0
	for _, batch := range sink.batches {
		if len(batch) > 100 {
			t.Fatalf("batch too big: %d", len(batch))
		}
		total += len(batch)
	}
	if total != 1000 {
		t.Fatalf("total = %d", total)
	}
}

func TestFlushByTime(t *testing.T) {
	sink := &memSink{}
	b := NewBatcher[int](sink, 1000, 10*time.Millisecond, nil)
	defer b.Close()
	b.Add(context.Background(), 1)
	time.Sleep(50 * time.Millisecond)
	sink.mu.Lock()
	n := len(sink.batches)
	sink.mu.Unlock()
	if n != 1 {
		t.Fatalf("expected flush by timer, batches = %d", n)
	}
}
