package binarysearch

import "testing"

func TestSearch(t *testing.T) {
	if got := Search([]int{-1, 0, 3, 5, 9, 12}, 9); got != 4 {
		t.Errorf("got %d, want 4", got)
	}
	if got := Search([]int{-1, 0, 3, 5, 9, 12}, 2); got != -1 {
		t.Errorf("got %d, want -1", got)
	}
	if got := Search([]string{"ant", "bee", "cat"}, "cat"); got != 2 {
		t.Errorf("got %d, want 2", got)
	}
}
