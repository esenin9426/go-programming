package parallelmap

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestOrderAndLimit(t *testing.T) {
	in := make([]int, 50)
	for i := range in {
		in[i] = i
	}
	var cur, peak atomic.Int32
	out, err := Map(context.Background(), in, 4, func(ctx context.Context, x int) (int, error) {
		n := cur.Add(1)
		for {
			p := peak.Load()
			if n <= p || peak.CompareAndSwap(p, n) {
				break
			}
		}
		time.Sleep(time.Millisecond)
		cur.Add(-1)
		return x * x, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for i, v := range out {
		if v != i*i {
			t.Fatalf("out[%d] = %d, want %d: порядок нарушен", i, v, i*i)
		}
	}
	if p := peak.Load(); p > 4 {
		t.Fatalf("одновременно работало %d вызовов, лимит 4", p)
	}
	if p := peak.Load(); p < 2 {
		t.Fatalf("одновременно работал %d вызов — обработка не параллельная", p)
	}
}

func TestFirstErrorCancelsOthers(t *testing.T) {
	boom := errors.New("boom")
	var cancelled atomic.Int32
	before := runtime.NumGoroutine()
	in := make([]int, 100)
	for i := range in {
		in[i] = i
	}
	_, err := Map(context.Background(), in, 8, func(ctx context.Context, x int) (int, error) {
		if x == 0 {
			time.Sleep(20 * time.Millisecond) // пусть остальные успеют стартовать
			return 0, boom
		}
		select {
		case <-ctx.Done():
			cancelled.Add(1)
			return 0, ctx.Err()
		case <-time.After(2 * time.Second):
			return 0, nil
		}
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if cancelled.Load() == 0 {
		t.Fatal("после ошибки остальные вызовы должны получить отменённый контекст")
	}
	time.Sleep(50 * time.Millisecond)
	if n := runtime.NumGoroutine(); n > before+1 {
		t.Fatalf("утечка горутин: было %d, стало %d", before, n)
	}
}

func TestParentCancel(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Map(ctx, make([]int, 100), 2, func(ctx context.Context, x int) (int, error) {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-time.After(time.Second):
			return x, nil
		}
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want DeadlineExceeded", err)
	}
	if time.Since(start) > 500*time.Millisecond {
		t.Fatal("Map не остановилась после отмены контекста")
	}
}
