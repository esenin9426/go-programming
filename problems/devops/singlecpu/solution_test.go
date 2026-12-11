package singlecpu

import (
	"slices"
	"testing"
)

func TestGetOrder(t *testing.T) {
	if got := GetOrder([][]int{{1, 2}, {2, 4}, {3, 2}, {4, 1}}); !slices.Equal(got, []int{0, 2, 3, 1}) {
		t.Errorf("got %v", got)
	}
	if got := GetOrder([][]int{{7, 10}, {7, 12}, {7, 5}, {7, 4}, {7, 2}}); !slices.Equal(got, []int{4, 3, 2, 0, 1}) {
		t.Errorf("got %v", got)
	}
}
