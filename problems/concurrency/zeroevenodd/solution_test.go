package zeroevenodd

import (
	"strconv"
	"strings"
	"sync"
	"testing"
)

func TestZeroEvenOdd(t *testing.T) {
	for n, want := range map[int]string{1: "01", 2: "0102", 5: "0102030405"} {
		z := New(n)
		var out strings.Builder
		p := func(x int) { out.WriteString(strconv.Itoa(x)) }
		var wg sync.WaitGroup
		wg.Go(func() { z.Even(p) })
		wg.Go(func() { z.Odd(p) })
		wg.Go(func() { z.Zero(p) })
		wg.Wait()
		if out.String() != want {
			t.Errorf("n=%d: got %q, want %q", n, out.String(), want)
		}
	}
}
