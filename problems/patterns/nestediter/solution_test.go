package nestediter

import (
	"slices"
	"testing"
)

func TestAll(t *testing.T) {
	// [[1,1],2,[1,1]] и [1,[4,[6]]] — примеры с LeetCode
	a := []Elem[int]{L(V(1), V(1)), V(2), L(V(1), V(1))}
	if got := slices.Collect(All(a)); !slices.Equal(got, []int{1, 1, 2, 1, 1}) {
		t.Fatal(got)
	}
	b := []Elem[int]{V(1), L(V(4), L(V(6)))}
	if got := slices.Collect(All(b)); !slices.Equal(got, []int{1, 4, 6}) {
		t.Fatal(got)
	}
	if got := slices.Collect(All([]Elem[int]{L[int](), L(L[int]())})); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestBreakStopsWalk(t *testing.T) {
	visited := 0
	for v := range All([]Elem[string]{V("a"), L(V("b"), V("c")), V("d")}) {
		visited++
		if v == "b" {
			break // yield вернёт false — обход должен прекратиться без паники
		}
	}
	if visited != 2 {
		t.Fatal(visited)
	}
}

func TestIterator(t *testing.T) {
	it := NewIterator([]Elem[int]{V(1), L(V(4), L(V(6)))})
	defer it.Close()
	var got []int
	for it.HasNext() {
		got = append(got, it.Next())
	}
	if !slices.Equal(got, []int{1, 4, 6}) {
		t.Fatal(got)
	}
}
