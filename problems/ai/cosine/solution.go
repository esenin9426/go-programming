// Package cosine — векторный поиск «вручную»: косинусная близость и top-K.
//
// Связанная задача LeetCode: 973. K Closest Points to Origin — тот же приём
// с кучей фиксированного размера K: O(n log k) вместо сортировки O(n log n).
package cosine

import (
	"container/heap"
	"math"
	"slices"
)

// Similarity — косинус угла между векторами: dot(a,b) / (|a|·|b|).
func Similarity(a, b []float32) float64 {
	var dot, na, nb float64
	for i := range a {
		x, y := float64(a[i]), float64(b[i])
		dot += x * y
		na += x * x
		nb += y * y
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

// Hit — результат поиска.
type Hit struct {
	ID    int
	Score float64
}

// minHeap по Score: на вершине худший из лучших K.
type minHeap []Hit

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].Score < h[j].Score }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *minHeap) Push(x any)        { *h = append(*h, x.(Hit)) }
func (h *minHeap) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

// TopK возвращает k самых похожих на query векторов, по убыванию сходства.
func TopK(query []float32, docs [][]float32, k int) []Hit {
	h := make(minHeap, 0, k+1)
	for id, d := range docs {
		heap.Push(&h, Hit{id, Similarity(query, d)})
		if h.Len() > k {
			heap.Pop(&h) // выбрасываем худший
		}
	}
	out := []Hit(h)
	slices.SortFunc(out, func(a, b Hit) int {
		switch {
		case a.Score > b.Score:
			return -1
		case a.Score < b.Score:
			return 1
		}
		return a.ID - b.ID
	})
	return out
}

// KClosest — LeetCode 973 тем же приёмом (max-heap по расстоянию заменён
// на min-heap по «сходству» = -расстояние²).
func KClosest(points [][]int, k int) [][]int {
	h := make(minHeap, 0, k+1)
	for i, p := range points {
		heap.Push(&h, Hit{i, -float64(p[0]*p[0] + p[1]*p[1])})
		if h.Len() > k {
			heap.Pop(&h)
		}
	}
	out := make([][]int, 0, k)
	for _, hit := range h {
		out = append(out, points[hit.ID])
	}
	return out
}
