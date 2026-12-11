package jobgraph

import (
	"errors"
	"reflect"
	"testing"
)

func TestWaves(t *testing.T) {
	got, err := Waves(map[string][]string{
		"lint":   nil,
		"test":   nil,
		"vuln":   nil,
		"build":  {"lint", "test"},
		"e2e":    {"build"},
		"deploy": {"build", "e2e", "vuln"},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"lint", "test", "vuln"}, {"build"}, {"e2e"}, {"deploy"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestCycleAndUnknown(t *testing.T) {
	if _, err := Waves(map[string][]string{"a": {"b"}, "b": {"c"}, "c": {"a"}}); !errors.Is(err, ErrCycle) {
		t.Fatal(err)
	}
	if _, err := Waves(map[string][]string{"a": {"нет"}}); err == nil {
		t.Fatal("неизвестная зависимость должна быть ошибкой")
	}
}

func valid(n int, pre [][]int, order []int) bool {
	if len(order) != n {
		return false
	}
	pos := map[int]int{}
	for i, c := range order {
		pos[c] = i
	}
	for _, p := range pre {
		if pos[p[1]] > pos[p[0]] {
			return false
		}
	}
	return true
}

func TestFindOrder(t *testing.T) {
	pre := [][]int{{1, 0}, {2, 0}, {3, 1}, {3, 2}}
	if o := FindOrder(4, pre); !valid(4, pre, o) {
		t.Fatal(o)
	}
	if o := FindOrder(2, [][]int{{1, 0}, {0, 1}}); len(o) != 0 {
		t.Fatal("цикл — пустой ответ", o)
	}
	if o := FindOrder(1, nil); !reflect.DeepEqual(o, []int{0}) {
		t.Fatal(o)
	}
}
