package workerpool

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestMapOrderAndLimit(t *testing.T) {
	var running, peak atomic.Int32
	jobs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	got, err := Map(context.Background(), 3, jobs, func(_ context.Context, x int) (int, error) {
		cur := running.Add(1)
		for {
			p := peak.Load()
			if cur <= p || peak.CompareAndSwap(p, cur) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		running.Add(-1)
		return x * x, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, []int{1, 4, 9, 16, 25, 36, 49, 64, 81, 100}) {
		t.Fatalf("got %v", got)
	}
	if peak.Load() > 3 {
		t.Fatalf("peak concurrency %d > 3", peak.Load())
	}
}

func TestMapStopsOnError(t *testing.T) {
	boom := errors.New("boom")
	var calls atomic.Int32
	_, err := Map(context.Background(), 2, make([]int, 1000), func(ctx context.Context, _ int) (int, error) {
		if calls.Add(1) == 3 {
			return 0, boom
		}
		return 0, nil
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	if calls.Load() > 10 {
		t.Fatalf("too many calls after error: %d", calls.Load())
	}
}
