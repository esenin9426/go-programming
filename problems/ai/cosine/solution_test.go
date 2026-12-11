package cosine

import (
	"math"
	"testing"
)

func TestSimilarity(t *testing.T) {
	if s := Similarity([]float32{1, 0}, []float32{2, 0}); math.Abs(s-1) > 1e-9 {
		t.Errorf("parallel: %v", s)
	}
	if s := Similarity([]float32{1, 0}, []float32{0, 3}); math.Abs(s) > 1e-9 {
		t.Errorf("orthogonal: %v", s)
	}
}

func TestTopK(t *testing.T) {
	docs := [][]float32{{1, 0}, {0, 1}, {0.9, 0.1}, {-1, 0}, {0.7, 0.7}}
	hits := TopK([]float32{1, 0}, docs, 3)
	want := []int{0, 2, 4}
	for i, h := range hits {
		if h.ID != want[i] {
			t.Fatalf("hits = %v", hits)
		}
	}
}

func TestKClosest(t *testing.T) {
	got := KClosest([][]int{{3, 3}, {5, -1}, {-2, 4}}, 2)
	seen := map[[2]int]bool{}
	for _, p := range got {
		seen[[2]int{p[0], p[1]}] = true
	}
	if len(got) != 2 || !seen[[2]int{3, 3}] || !seen[[2]int{-2, 4}] {
		t.Fatalf("got %v", got)
	}
}
