package ratelimit

import (
	"sync"
	"testing"
	"time"
)

func TestBucket(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(func() time.Time { return now })
	for i := range 60 {
		if ok, _ := l.Allow("k", 60); !ok {
			t.Fatalf("запрос %d отклонён: ведро полное", i+1)
		}
	}
	ok, wait := l.Allow("k", 60)
	if ok || wait != time.Second {
		t.Fatalf("61-й: %v, %v; want false, 1s", ok, wait)
	}
	now = now.Add(500 * time.Millisecond)
	if ok, wait := l.Allow("k", 60); ok || wait != 500*time.Millisecond {
		t.Fatalf("через 0,5 с: %v, %v", ok, wait)
	}
	now = now.Add(500 * time.Millisecond)
	if ok, _ := l.Allow("k", 60); !ok {
		t.Fatal("через 1 с жетон должен появиться")
	}
	now = now.Add(time.Hour) // ведро не копит больше rpm
	for range 60 {
		l.Allow("k", 60)
	}
	if ok, _ := l.Allow("k", 60); ok {
		t.Fatal("ведро накопило больше 60 жетонов")
	}
	if ok, _ := l.Allow("k", 0); ok {
		t.Fatal("rpm=0 — ключ без права на запросы")
	}
	now = now.Add(2 * time.Hour)
	if n := l.Sweep(time.Hour); n != 1 {
		t.Fatalf("Sweep = %d", n)
	}
}

func TestConcurrent(t *testing.T) {
	l := New(time.Now)
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowed := 0
	for range 50 {
		wg.Go(func() {
			for range 10 {
				if ok, _ := l.Allow("k", 100); ok {
					mu.Lock()
					allowed++
					mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	if allowed < 100 || allowed > 102 { // 100 в ведре + то, что успело накапать
		t.Fatalf("пропущено %d из 500 при лимите 100", allowed)
	}
}
