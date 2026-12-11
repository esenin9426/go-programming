package boundedqueue

import (
	"sync"
	"testing"
)

func TestQueue(t *testing.T) {
	q := New(2)
	const n = 1000
	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range n {
			q.Enqueue(i)
			if q.Size() > 2 {
				t.Error("capacity exceeded")
			}
		}
	})
	sum := 0
	for range n {
		sum += q.Dequeue()
	}
	wg.Wait()
	if sum != n*(n-1)/2 {
		t.Fatalf("sum = %d", sum)
	}
}
