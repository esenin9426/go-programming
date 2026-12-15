package hitcounter

import (
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

func TestHitCounterLeetCode(t *testing.T) {
	c := Constructor()
	c.Hit(1)
	c.Hit(2)
	c.Hit(3)
	if got := c.GetHits(4); got != 3 {
		t.Fatalf("GetHits(4) = %d, want 3", got)
	}
	c.Hit(300)
	if got := c.GetHits(300); got != 4 {
		t.Fatalf("GetHits(300) = %d, want 4", got)
	}
	if got := c.GetHits(301); got != 3 {
		t.Fatalf("GetHits(301) = %d, want 3", got)
	}
	c.Hit(601) // та же ячейка, что у 1 и 301: старое значение сбрасывается
	if got := c.GetHits(601); got != 1 {
		t.Fatalf("GetHits(601) = %d, want 1", got)
	}
}

// Тест «живёт» 6 минут фальшивого времени, а выполняется мгновенно.
func TestWindowFakeTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		w := NewWindow(5 * time.Minute)
		w.Hit()
		time.Sleep(time.Minute)
		w.Hit()
		w.Hit()
		if got := w.Count(); got != 3 {
			t.Fatalf("через минуту: %d, want 3", got)
		}
		time.Sleep(4 * time.Minute) // первое событие ровно 5 минут назад — выпадает
		if got := w.Count(); got != 2 {
			t.Fatalf("через 5 минут: %d, want 2", got)
		}
		time.Sleep(time.Minute)
		if got := w.Count(); got != 0 {
			t.Fatalf("через 6 минут: %d, want 0", got)
		}
	})
}

func TestWindowConcurrent(t *testing.T) {
	w := NewWindow(time.Hour)
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			for range 20 {
				w.Hit()
				w.Count()
			}
		})
	}
	wg.Wait()
	if got := w.Count(); got != 1000 {
		t.Fatalf("Count = %d, want 1000", got)
	}
}
