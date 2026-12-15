//go:build solution

package histquantile

import (
	"math"
	"sort"
)

type Bucket struct {
	Le    float64
	Count float64
}

func Quantile(q float64, buckets []Bucket) float64 {
	switch {
	case math.IsNaN(q):
		return math.NaN()
	case q < 0:
		return math.Inf(-1)
	case q > 1:
		return math.Inf(1)
	}
	n := len(buckets)
	if n < 2 || !math.IsInf(buckets[n-1].Le, 1) {
		return math.NaN()
	}
	total := buckets[n-1].Count
	if total == 0 {
		return math.NaN()
	}
	rank := q * total
	b := sort.Search(n-1, func(i int) bool { return buckets[i].Count >= rank })
	if b == n-1 {
		return buckets[n-2].Le
	}
	if b == 0 && buckets[0].Le <= 0 {
		return buckets[0].Le
	}
	start, prev := 0.0, 0.0
	if b > 0 {
		start, prev = buckets[b-1].Le, buckets[b-1].Count
	}
	end := buckets[b].Le
	inBucket := buckets[b].Count - prev
	if inBucket == 0 {
		return end
	}
	return start + (end-start)*((rank-prev)/inBucket)
}
