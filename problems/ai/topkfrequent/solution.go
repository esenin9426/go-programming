// Package topkfrequent — LeetCode 347. Top K Frequent Elements.
//
// В AI-контексте: самые частые токены/слова в корпусе. Решение — bucket sort
// по частоте за O(n): частота не может превышать len(nums).
package topkfrequent

func TopKFrequent[T comparable](items []T, k int) []T {
	freq := make(map[T]int)
	for _, x := range items {
		freq[x]++
	}
	buckets := make([][]T, len(items)+1)
	for x, f := range freq {
		buckets[f] = append(buckets[f], x)
	}
	res := make([]T, 0, k)
	for f := len(buckets) - 1; f > 0 && len(res) < k; f-- {
		for _, x := range buckets[f] {
			if len(res) == k {
				break
			}
			res = append(res, x)
		}
	}
	return res
}
