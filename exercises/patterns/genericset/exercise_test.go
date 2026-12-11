package genericset

import (
	"slices"
	"testing"
)

func TestSet(t *testing.T) {
	var zero Set[string]
	zero.Add("go") // нулевое значение готово к работе
	if !zero.Has("go") || zero.Len() != 1 {
		t.Fatal("нулевое значение Set должно работать")
	}
	a := Of(1, 2, 3, 3)
	b := Of(3, 4)
	if a.Len() != 3 {
		t.Fatalf("Len = %d, повторы должны схлопываться", a.Len())
	}
	if got := slices.Sorted(a.Union(b).All()); !slices.Equal(got, []int{1, 2, 3, 4}) {
		t.Fatalf("Union = %v", got)
	}
	if got := slices.Sorted(a.Intersect(b).All()); !slices.Equal(got, []int{3}) {
		t.Fatalf("Intersect = %v", got)
	}
	if a.Len() != 3 || b.Len() != 2 {
		t.Fatal("Union и Intersect не должны менять исходные множества")
	}
}

func TestAllStops(t *testing.T) {
	n := 0
	for range Of("a", "b", "c", "d").All() {
		n++
		if n == 2 {
			break
		}
	}
	if n != 2 {
		t.Fatal(n)
	}
}
