package balancer

import (
	"errors"
	"sync"
	"testing"
)

func TestRoundRobinSkipsDead(t *testing.T) {
	rr := New("a", "b", "c")
	var got []string
	for range 6 {
		b, _ := rr.Next()
		got = append(got, b.Addr)
	}
	if want := "abcabc"; join(got) != want {
		t.Fatalf("got %s, want %s", join(got), want)
	}

	rr.Backends()[1].SetAlive(false) // b упал
	got = got[:0]
	for range 4 {
		b, _ := rr.Next()
		got = append(got, b.Addr)
	}
	for _, a := range got {
		if a == "b" {
			t.Fatalf("упавший бэкенд выбран: %v", got)
		}
	}

	for _, b := range rr.Backends() {
		b.SetAlive(false)
	}
	if _, err := rr.Next(); !errors.Is(err, ErrNoBackends) {
		t.Fatalf("ждали ErrNoBackends, получили %v", err)
	}
	if _, err := New().Next(); !errors.Is(err, ErrNoBackends) {
		t.Fatal("пустой балансировщик должен вернуть ErrNoBackends")
	}
}

func TestConcurrentFairness(t *testing.T) {
	rr := New("a", "b", "c", "d")
	var mu sync.Mutex
	count := map[string]int{}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for range 1000 {
				b, err := rr.Next()
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				count[b.Addr]++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	for addr, n := range count {
		if n != 2000 { // 8000 запросов на 4 бэкенда — ровно поровну
			t.Errorf("%s: %d запросов, ждали 2000", addr, n)
		}
	}
}

func join(s []string) string {
	out := ""
	for _, x := range s {
		out += x
	}
	return out
}
