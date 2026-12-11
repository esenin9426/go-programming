package counter

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestConcurrentInc(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	for g := range 50 {
		wg.Go(func() {
			for i := range 1000 {
				c.Inc(fmt.Sprint("k", i%3))
				if i%100 == 0 {
					c.Top(2)
					c.Get("k0")
				}
			}
			_ = g
		})
	}
	wg.Wait()
	total := c.Get("k0") + c.Get("k1") + c.Get("k2")
	if total != 50_000 {
		t.Fatalf("сумма %d, want 50000: инкременты теряются", total)
	}
}

func TestTop(t *testing.T) {
	c := New()
	for _, k := range []string{"b", "a", "c", "a", "b", "a", "d", "c"} {
		c.Inc(k)
	}
	want := []Entry{{"a", 3}, {"b", 2}, {"c", 2}}
	if got := c.Top(3); !reflect.DeepEqual(got, want) {
		t.Fatalf("Top(3) = %v, want %v", got, want)
	}
	if got := c.Top(10); len(got) != 4 {
		t.Fatalf("Top(10) = %v", got)
	}
}
