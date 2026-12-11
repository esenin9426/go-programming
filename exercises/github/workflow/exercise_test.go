package workflow

import (
	"reflect"
	"testing"
)

func TestExpand(t *testing.T) {
	m := Matrix{Axes: []Axis{
		{Name: "os", Values: []string{"ubuntu", "macos"}},
		{Name: "go", Values: []string{"1.26", "1.27"}},
	}}
	want := []map[string]string{
		{"os": "ubuntu", "go": "1.26"}, {"os": "ubuntu", "go": "1.27"},
		{"os": "macos", "go": "1.26"}, {"os": "macos", "go": "1.27"},
	}
	if got := Expand(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("Expand = %v, want %v", got, want)
	}
}

func TestExcludeInclude(t *testing.T) {
	m := Matrix{
		Axes: []Axis{
			{Name: "os", Values: []string{"ubuntu", "macos", "windows"}},
			{Name: "go", Values: []string{"1.26", "1.27"}},
		},
		Exclude: []map[string]string{{"os": "macos"}, {"os": "windows", "go": "1.26"}},
		Include: []map[string]string{{"os": "ubuntu", "go": "tip", "experimental": "true"}},
	}
	want := []map[string]string{
		{"os": "ubuntu", "go": "1.26"}, {"os": "ubuntu", "go": "1.27"},
		{"os": "windows", "go": "1.27"},
		{"os": "ubuntu", "go": "tip", "experimental": "true"},
	}
	if got := Expand(m); !reflect.DeepEqual(got, want) {
		t.Fatalf("Expand = %v, want %v", got, want)
	}
}

func TestEmptyAndIndependent(t *testing.T) {
	if got := Expand(Matrix{}); len(got) != 0 {
		t.Fatalf("пустая матрица: %v", got)
	}
	inc := map[string]string{"os": "linux"}
	got := Expand(Matrix{Axes: []Axis{{Name: "a", Values: []string{"1", "2"}}}, Include: []map[string]string{inc}})
	got[0]["a"] = "изменено"
	if got[1]["a"] != "2" {
		t.Fatal("сочетания делят одну map")
	}
	got[2]["os"] = "изменено"
	if inc["os"] != "linux" {
		t.Fatal("Include нужно копировать, а не возвращать исходную map")
	}
}
