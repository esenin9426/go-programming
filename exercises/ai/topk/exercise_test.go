package topk

import (
	"math"
	"testing"
)

func TestCosine(t *testing.T) {
	for _, tc := range []struct {
		a, b []float32
		want float64
	}{
		{[]float32{1, 0}, []float32{1, 0}, 1},
		{[]float32{1, 0}, []float32{0, 1}, 0},
		{[]float32{1, 0}, []float32{-1, 0}, -1},
		{[]float32{3, 4}, []float32{6, 8}, 1},
		{[]float32{1, 1}, []float32{1, 0}, math.Sqrt2 / 2},
		{[]float32{0, 0}, []float32{1, 0}, 0},
	} {
		if got := Cosine(tc.a, tc.b); math.Abs(got-tc.want) > 1e-6 {
			t.Errorf("Cosine(%v, %v) = %v, want %v", tc.a, tc.b, got, tc.want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("разная длина должна паниковать")
		}
	}()
	Cosine([]float32{1}, []float32{1, 2})
}

func TestTopK(t *testing.T) {
	docs := []Doc{
		{"far", []float32{-1, 0}},
		{"exact", []float32{2, 0}},
		{"tie1", []float32{1, 1}},
		{"tie2", []float32{1, 1}},
		{"zero", []float32{0, 0}},
	}
	got := TopK([]float32{1, 0}, docs, 3)
	want := []string{"exact", "tie1", "tie2"}
	if len(got) != len(want) {
		t.Fatalf("TopK = %v", got)
	}
	for i, h := range got {
		if h.ID != want[i] {
			t.Fatalf("TopK = %v, want порядок %v", got, want)
		}
	}
	if docs[0].ID != "far" {
		t.Fatal("TopK изменил исходный срез")
	}
	if all := TopK([]float32{1, 0}, docs, 10); len(all) != 5 || all[4].ID != "far" {
		t.Fatalf("k > len: %v", all)
	}
}
