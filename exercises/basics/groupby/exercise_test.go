package groupby

import (
	"reflect"
	"strings"
	"testing"
)

type user struct {
	Name string
	Age  int
}

func TestGroupBy(t *testing.T) {
	words := []string{"go", "rust", "java", "c", "zig", "kotlin"}
	got := GroupBy(words, func(s string) int { return len(s) })
	want := map[int][]string{2: {"go"}, 4: {"rust", "java"}, 1: {"c"}, 3: {"zig"}, 6: {"kotlin"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	users := []user{{"Аня", 30}, {"Борис", 25}, {"Алексей", 41}}
	byLetter := GroupBy(users, func(u user) string { return strings.ToUpper(string([]rune(u.Name)[:1])) })
	if len(byLetter["А"]) != 2 || byLetter["А"][1].Name != "Алексей" {
		t.Fatalf("группировка по первой букве: %v", byLetter)
	}
}

func TestMaxBy(t *testing.T) {
	users := []user{{"Аня", 30}, {"Борис", 25}, {"Алексей", 41}}
	u, ok := MaxBy(users, func(a, b user) bool { return a.Age < b.Age })
	if !ok || u.Name != "Алексей" {
		t.Fatalf("MaxBy = %v, %v", u, ok)
	}
	if _, ok := MaxBy([]int(nil), func(a, b int) bool { return a < b }); ok {
		t.Fatal("для пустого среза ok должен быть false")
	}
}
