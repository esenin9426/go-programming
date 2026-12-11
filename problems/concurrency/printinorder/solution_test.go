package printinorder

import (
	"strings"
	"sync"
	"testing"
)

func TestOrder(t *testing.T) {
	for _, order := range [][]int{{1, 2, 3}, {3, 2, 1}, {2, 3, 1}, {1, 3, 2}} {
		f := New()
		var mu sync.Mutex
		var out strings.Builder
		p := func(s string) func() {
			return func() { mu.Lock(); out.WriteString(s); mu.Unlock() }
		}
		calls := map[int]func(){
			1: func() { f.First(p("first")) },
			2: func() { f.Second(p("second")) },
			3: func() { f.Third(p("third")) },
		}
		var wg sync.WaitGroup
		for _, n := range order {
			wg.Go(calls[n]) // WaitGroup.Go появился в Go 1.25
		}
		wg.Wait()
		if out.String() != "firstsecondthird" {
			t.Fatalf("order %v: got %q", order, out.String())
		}
	}
}
