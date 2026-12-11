//go:build solution

package topk

import (
	"cmp"
	"math"
	"slices"
)

type Doc struct {
	ID     string
	Vector []float32
}

type Hit struct {
	ID    string
	Score float64
}

func Cosine(a, b []float32) float64 {
	if len(a) != len(b) {
		panic("topk: векторы разной длины")
	}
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

func TopK(query []float32, docs []Doc, k int) []Hit {
	hits := make([]Hit, len(docs))
	for i, d := range docs {
		hits[i] = Hit{ID: d.ID, Score: Cosine(query, d.Vector)}
	}
	// Стабильная сортировка сохраняет исходный порядок при равных оценках.
	slices.SortStableFunc(hits, func(x, y Hit) int { return cmp.Compare(y.Score, x.Score) })
	return hits[:min(max(k, 0), len(hits))]
}
