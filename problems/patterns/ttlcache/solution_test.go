package ttlcache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakeClock — часы, которые двигает тест.
type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	f.mu.Unlock()
}

func TestExpiry(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	c := New[string, int](WithTTL(10*time.Second), WithClock(clk))
	c.Set("a", 1)
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatal(v, ok)
	}
	clk.Advance(9 * time.Second)
	if _, ok := c.Get("a"); !ok {
		t.Fatal("рано истекло")
	}
	clk.Advance(time.Second)
	if _, ok := c.Get("a"); ok {
		t.Fatal("должно истечь ровно через TTL")
	}
}

func TestMaxEntries(t *testing.T) {
	clk := &fakeClock{now: time.Unix(0, 0)}
	c := New[int, string](WithTTL(time.Second), WithClock(clk), WithMaxEntries(2))
	c.Set(1, "a")
	c.Set(2, "b")
	c.Set(3, "c") // места нет, истёкших нет — не добавится
	if _, ok := c.Get(3); ok || c.Len() != 2 {
		t.Fatal("переполнение")
	}
	clk.Advance(2 * time.Second)
	c.Set(3, "c") // истёкшие удаляются
	if v, ok := c.Get(3); !ok || v != "c" || c.Len() != 1 {
		t.Fatal(v, ok, c.Len())
	}
}

func TestGetOrLoadSingleFlight(t *testing.T) {
	c := New[string, int]()
	var calls atomic.Int32
	release := make(chan struct{})
	load := func(k string) (int, error) {
		calls.Add(1)
		<-release
		return len(k), nil
	}
	var wg sync.WaitGroup
	results := make([]int, 20)
	for i := range results {
		wg.Go(func() {
			v, err := c.GetOrLoad("hello", load)
			if err != nil {
				t.Error(err)
			}
			results[i] = v
		})
	}
	time.Sleep(20 * time.Millisecond) // пусть все дойдут до ожидания
	close(release)
	wg.Wait()
	if n := calls.Load(); n != 1 {
		t.Fatalf("загрузчик вызван %d раз, ожидали 1", n)
	}
	for _, v := range results {
		if v != 5 {
			t.Fatal(results)
		}
	}
}

func TestGetOrLoadErrorNotCached(t *testing.T) {
	c := New[string, int]()
	boom := errors.New("boom")
	if _, err := c.GetOrLoad("k", func(string) (int, error) { return 0, boom }); !errors.Is(err, boom) {
		t.Fatal(err)
	}
	v, err := c.GetOrLoad("k", func(string) (int, error) { return 7, nil })
	if err != nil || v != 7 {
		t.Fatal("ошибка не должна кэшироваться", v, err)
	}
}
