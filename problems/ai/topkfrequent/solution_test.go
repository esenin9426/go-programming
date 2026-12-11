package topkfrequent

import (
	"slices"
	"strings"
	"testing"
)

func TestTopK(t *testing.T) {
	got := TopKFrequent([]int{1, 1, 1, 2, 2, 3}, 2)
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2}) {
		t.Fatalf("got %v", got)
	}
	words := strings.Fields("go go go rust go python rust")
	if got := TopKFrequent(words, 1); !slices.Equal(got, []string{"go"}) {
		t.Fatalf("got %v", got)
	}
}
