package philosophers

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestNoDeadlockAndExclusiveForks(t *testing.T) {
	var d DiningPhilosophers
	var inUse [5]atomic.Int32
	var meals atomic.Int32
	noop := func() {}

	var wg sync.WaitGroup
	for p := range 5 {
		wg.Go(func() {
			for range 100 {
				l, r := p, (p+1)%5
				d.WantsToEat(p, noop, noop, func() {
					if inUse[l].Add(1) != 1 || inUse[r].Add(1) != 1 {
						t.Error("fork used by two philosophers")
					}
					meals.Add(1)
					inUse[l].Add(-1)
					inUse[r].Add(-1)
				}, noop, noop)
			}
		})
	}
	wg.Wait()
	if meals.Load() != 500 {
		t.Fatalf("meals = %d", meals.Load())
	}
}
