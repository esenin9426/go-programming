package reverselist

import (
	"slices"
	"testing"
)

func TestReverseList(t *testing.T) {
	for _, in := range [][]int{{1, 2, 3, 4, 5}, {1, 2}, nil} {
		want := slices.Clone(in)
		slices.Reverse(want)
		if got := ToSlice(ReverseList(FromSlice(in))); !slices.Equal(got, want) {
			t.Errorf("reverse(%v) = %v, want %v", in, got, want)
		}
	}
}
